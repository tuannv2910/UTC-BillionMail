# Sequence các tính năng mới (Phần 4)

Tài liệu mô tả luồng xử lý của 5 tính năng lớn, dùng để vẽ sequence diagram.
Mỗi mục gồm: danh sách thành phần tham gia, các bước bằng lời, và một khối Mermaid (dán vào https://mermaid.live hoặc trình xem Markdown có hỗ trợ Mermaid để ra hình ngay).

Ký hiệu chung:

| Tên trong sơ đồ | Thành phần thật trong code |
|---|---|
| Browser / FE | Frontend Vue (`core/frontend/src`) |
| SafePath | Hook `HookBeforeServe` trong `internal/cmd/cmd.go` |
| IPWL | Middleware `IPWhitelist` (`internal/controller/middleware/ip_whitelist.go`) |
| JWT | `JWTAuthMiddleware` (`internal/service/rbac/jwt.go`) |
| RBAC | `PermissionCheck` (`internal/service/middlewares/rbac.go`) + `rbac.Allows` (`internal/service/rbac/access.go`) |
| Ctrl | Controller của module (`internal/controller/<module>`) |
| Svc | Service của module (`internal/service/<module>`) |
| DB | PostgreSQL |
| Redis | Redis (đếm rate limit, blacklist token) |
| Cache | Cache in-memory `public.GetCache/SetCache` |
| Timer | `gtimer` trong `internal/service/timers/timers.go` |
| Postfix / Dovecot | Container mail server |

---

## 0. Luồng chung của một request admin

Mọi API admin (`/api/...`) đều đi qua chuỗi này. Các mục sau chỉ vẽ phần từ Ctrl trở đi.

1. Browser gửi request kèm `Authorization: Bearer <JWT>`.
2. **SafePath**: nếu session chưa qua safe path thì trả 404. Ngoại lệ: các route công khai (`/portal`, `/api/portal/*`, tracking `/pmta/*`...), API token và API key.
3. **IPWL**: nếu bật IP whitelist mà IP không nằm trong danh sách thì trả 403 (portal được miễn).
4. **JWT**: kiểm tra token (chữ ký, hạn, blacklist khi logout, và mốc thu hồi phiên `BM_ACCOUNT_SESSIONS_REVOKED:<id>` trong Redis: token cấp trước mốc này bị từ chối), đưa `accountId` và `roles` vào context.
5. **RBAC**: `AccessForAccount` lấy trạng thái tài khoản và role (cache vài giây).
   - Tài khoản bị khoá (`status != 1`) thì trả 401 "Account is disabled".
   - `Allows(roles, method, path)` sai thì trả 403.
6. **Ctrl → Svc → DB**, trả JSON `{success, code, msg, data}`.

```mermaid
sequenceDiagram
    autonumber
    participant B as Browser
    participant SP as SafePath
    participant IP as IPWL
    participant J as JWT
    participant R as RBAC
    participant C as Ctrl
    participant DB as DB
    B->>SP: HTTP /api/... + Bearer JWT
    alt chưa qua safe path và không phải route công khai
        SP-->>B: 404
    end
    SP->>IP: tiếp tục
    alt bật whitelist và IP không hợp lệ
        IP-->>B: 403 IP not allowed
    end
    IP->>J: tiếp tục
    J->>J: ParseToken (chữ ký, hạn, blacklist)
    J->>J: iat < mốc thu hồi phiên của account? (Redis)
    alt token sai, hết hạn hoặc đã bị thu hồi
        J-->>B: 401
    end
    J->>R: ctx accountId, roles
    R->>DB: AccessForAccount (status, roles) - có cache
    alt status != 1
        R-->>B: 401 Account is disabled
    else Allows = false
        R-->>B: 403 Insufficient permissions
    end
    R->>C: gọi handler
    C->>DB: đọc / ghi
    C-->>B: JSON {success, msg, data}
```

---

## 1. Người dùng và phân quyền

### 1.1 Đăng nhập và tải quyền trên frontend

1. Người dùng nhập tài khoản và mật khẩu, FE gọi `POST /api/login`.
2. Backend kiểm tra mật khẩu và trạng thái tài khoản (tài khoản bị khoá không đăng nhập được), rồi trả JWT.
3. FE lưu token. Khi chuyển trang, router guard (`router/index.ts`) gọi `accessStore.load(token)`, tức là `GET /api/users/me`.
4. `/users/me` trả `is_admin`, `read_only`, `modules`.
5. Router kiểm tra `accessStore.can(route.meta.key)`. Không có quyền thì chuyển sang menu đầu tiên mà tài khoản được dùng. Sidebar cũng ẩn các menu không có quyền.

```mermaid
sequenceDiagram
    autonumber
    actor U as Người dùng
    participant FE as Frontend
    participant API as Backend (/api/login, /api/users/me)
    participant DB as DB
    U->>FE: nhập username, password
    FE->>API: POST /api/login
    API->>DB: tìm account, kiểm tra mật khẩu
    alt sai mật khẩu hoặc account bị khoá
        API-->>FE: lỗi
        FE-->>U: thông báo lỗi
    else hợp lệ
        API-->>FE: token, refresh token
        FE->>FE: lưu token vào store
    end
    U->>FE: mở một trang
    FE->>API: GET /api/users/me
    API->>DB: roles và modules của account
    API-->>FE: is_admin, read_only, modules
    alt can(meta.key) = false
        FE->>FE: chuyển tới menu đầu tiên được phép
    else có quyền
        FE-->>U: hiển thị trang, sidebar chỉ có menu được phép
    end
```

### 1.2 Admin tạo hoặc sửa người dùng

1. Admin mở `/users` và điền form (username, email, mật khẩu, roles).
2. FE gọi `POST /api/users/...` (tạo, sửa, khoá, xoá, đặt lại mật khẩu).
3. Qua luồng chung. Module `users` chỉ admin dùng được.
4. Svc kiểm tra dữ liệu:
   - `ValidateUsername`: 3–32 ký tự, gồm chữ, số, `.`, `-`, `_`. Không được trùng username.
   - `ValidatePassword`: tối thiểu 8 ký tự. Mật khẩu lưu dạng bcrypt.
   - `validRoleIds`: phải chọn ít nhất 1 role tồn tại.
5. Các luật bảo vệ:
   - Không được tự khoá hoặc tự xoá chính mình (`ErrSelfAction`).
   - Không được tự bỏ role admin của chính mình.
   - Khi khoá, xoá hoặc bỏ role admin của người khác: `RemainsAdmin` đảm bảo vẫn còn ít nhất 1 admin đang hoạt động (`ErrLastAdmin`).
6. Ghi `account`, thay toàn bộ `account_role` (`bindRoles`: xoá cũ, thêm mới), rồi xoá cache quyền (`invalidateAccess`) để thay đổi có hiệu lực ngay.
   - **Đặt lại mật khẩu** (`ResetUserPassword`): băm bcrypt, UPDATE `account.password`, rồi `RevokeAccountSessions` ghi mốc thời gian vào Redis `BM_ACCOUNT_SESSIONS_REVOKED:<id>` (TTL = hạn refresh token). Mọi JWT của user đó cấp trước mốc này bị từ chối, nên user bị đăng xuất ở mọi nơi.
   - **Xoá user** (`DeleteUser`): xoá `account_role`, `account`, xoá cache quyền, xoá toàn bộ API key của user (`deleteAccountApiKeys`, xoá cả cache key) và thu hồi mọi phiên.
   - **Sửa role** (`UpdateRole`, xem D59): sau khi UPDATE `role`, xoá cache quyền của mọi user đang giữ role (`invalidateRoleHolders`) nên quyền mới áp dụng ngay.
7. Ghi Operation Log (`Settings-Users`). Nếu có lỗi thì trả lỗi và không ghi log.

```mermaid
sequenceDiagram
    autonumber
    actor A as Admin
    participant FE as Frontend /users
    participant C as UsersCtrl
    participant S as rbac service
    participant DB as DB
    participant CA as Cache
    participant RD as Redis
    A->>FE: tạo / sửa / khoá / xoá / đặt lại mật khẩu user
    FE->>C: POST /api/users/... (qua JWT + RBAC, chỉ admin)
    C->>S: CreateUser / UpdateUser / DeleteUser
    S->>S: validate username, password, role ids
    alt tự khoá / tự xoá / tự bỏ role admin của mình
        S-->>C: ErrSelfAction
        C-->>FE: lỗi
    end
    opt khoá, xoá hoặc bỏ quyền admin
        S->>DB: activeAdminIds
        S->>S: RemainsAdmin
        alt không còn admin nào
            S-->>C: lỗi "phải còn ít nhất 1 admin"
            C-->>FE: lỗi
        end
    end
    S->>DB: ghi account, account_role
    S->>CA: invalidateAccess(accountId)
    opt đặt lại mật khẩu hoặc xoá user
        S->>RD: SETEX BM_ACCOUNT_SESSIONS_REVOKED:id = now
    end
    opt xoá user
        S->>DB: DELETE api_keys WHERE account_id
        S->>CA: xoá cache API key
    end
    C->>DB: ghi operation log
    C-->>FE: thành công
    Note over S,RD: request tiếp theo của user bị khoá bị RBAC trả 401, JWT cấp trước mốc thu hồi bị JWT trả 401
```

### 1.3 Người dùng tự đổi mật khẩu

1. Người dùng chọn `Header → menu tài khoản → Đổi mật khẩu`. Hộp thoại `ChangePassword.vue` mở ra, các ô được xoá trắng mỗi lần mở.
2. Nhập mật khẩu hiện tại, mật khẩu mới và xác nhận. FE kiểm tra ô xác nhận khớp với mật khẩu mới; không khớp thì báo "Passwords do not match" và không gọi API.
3. FE gọi `POST /api/users/change_password {old_password, new_password}`.
4. Qua JWT. RBAC luôn cho phép đường dẫn này (`alwaysAllowedPaths`), kể cả role chỉ xem; chỉ tài khoản bị khoá mới bị chặn (401).
5. Ctrl lấy `accountId` từ token (`CurrentAccountId`), gọi Svc `ChangeOwnPassword`:
   - Đọc hash mật khẩu trong `account`; không có tài khoản thì báo "Account not found".
   - So sánh `old_password` bằng bcrypt; sai thì báo "Current password is incorrect".
   - `ResetUserPassword`: kiểm tra mật khẩu mới tối thiểu 8 ký tự, băm bcrypt, UPDATE `account.password`.
   - `RevokeAccountSessions`: ghi mốc thời gian hiện tại vào Redis `BM_ACCOUNT_SESSIONS_REVOKED:<id>`. Mọi JWT (access và refresh) cấp trước mốc này bị từ chối, kể cả phiên đang dùng.
6. Thành công thì ghi Operation Log `Changed own password (account N)` và trả "Password changed successfully".
7. FE báo "Đã đổi mật khẩu. Vui lòng đăng nhập lại", xoá token (`resetLoginInfo`) và chuyển về `/login`.

> Đổi mật khẩu đăng xuất **mọi** phiên của tài khoản (kể cả trên máy khác). Riêng API token dài hạn ở trang Cài đặt không bị ảnh hưởng vì nó có nút "tạo lại" riêng. Nếu Redis lỗi thì bỏ qua bước kiểm tra (fail open) giống blacklist logout.

```mermaid
sequenceDiagram
    autonumber
    actor U as Người dùng
    participant FE as Header / ChangePassword.vue
    participant J as JWT
    participant R as RBAC
    participant C as UsersCtrl.ChangePassword
    participant S as rbac.ChangeOwnPassword
    participant DB as DB
    participant RD as Redis
    U->>FE: mở Đổi mật khẩu
    FE->>FE: xoá trắng form
    U->>FE: nhập mật khẩu cũ, mới, xác nhận
    FE->>FE: validate confirm == new_password
    alt không khớp
        FE-->>U: Passwords do not match
    else khớp
        FE->>J: POST /api/users/change_password + Bearer JWT
        J->>R: accountId
        R->>R: alwaysAllowedPaths (chỉ chặn tài khoản bị khoá)
        R->>C: tiếp tục
        C->>S: ChangeOwnPassword(accountId, old, new)
        S->>DB: SELECT password FROM account
        alt không tìm thấy
            S-->>C: Account not found
        else bcrypt(old) sai
            S-->>C: Current password is incorrect
        else mật khẩu mới dưới 8 ký tự
            S-->>C: Password must be at least 8 characters
        else hợp lệ
            S->>S: bcrypt(new)
            S->>DB: UPDATE account SET password, update_time
            S->>RD: SETEX BM_ACCOUNT_SESSIONS_REVOKED:id = now
            S-->>C: nil
            C->>DB: ghi operation log (Settings-Users)
        end
        C-->>FE: success / lỗi
        alt thành công
            FE->>FE: resetLoginInfo, chuyển /login
            FE-->>U: Đã đổi mật khẩu, vui lòng đăng nhập lại
        else lỗi
            FE-->>U: thông báo lỗi
        end
    end
```

---

## 2. Trang tự phục vụ cho chủ hộp thư (`/portal`)

### 2.1 Đăng nhập portal

1. Chủ hộp thư mở `/portal`. Trang này không cần SafePath và không bị IP whitelist chặn.
2. FE gọi `POST /api/portal/login` với email và password. Request đi bằng axios client riêng, không gửi JWT admin.
3. JWT/RBAC bỏ qua `/api/portal/*`.
4. Svc `Login`:
   - Đọc bộ đếm lỗi theo IP và theo địa chỉ (`PORTAL_LOGIN_FAIL_*`). Từ 5 lần trở lên thì trả "Too many failed attempts".
   - Đọc bảng `mailbox` và kiểm tra `active = 1` cùng mật khẩu (md5-crypt).
   - Sai thì tăng bộ đếm (TTL 15 phút). Đúng thì xoá bộ đếm và ký token JWT `subject = mailbox_portal`, hạn 12 giờ. Token mang claim `pv` = 16 ký tự hex đầu của SHA-256(secret + hash mật khẩu mailbox), dùng để thu hồi phiên khi đổi mật khẩu.
5. Ghi log `Mailbox Self-service`. FE lưu token vào `sessionStorage` và gửi kèm header `X-Portal-Token` ở các request sau.

```mermaid
sequenceDiagram
    autonumber
    actor M as Chủ hộp thư
    participant FE as Frontend /portal
    participant C as PortalCtrl
    participant S as mailbox_portal
    participant CA as Cache
    participant DB as DB
    M->>FE: nhập email, mật khẩu mailbox
    FE->>C: POST /api/portal/login (bỏ qua SafePath, IPWL, JWT, RBAC)
    C->>S: Login(email, password, clientIP)
    S->>CA: đọc số lần sai theo IP và theo email
    alt >= 5 lần sai
        S-->>C: ErrTooManyFails
        C-->>FE: lỗi, thử lại sau 15 phút
    else
        S->>DB: SELECT mailbox WHERE username = email
        alt không có, bị khoá hoặc sai mật khẩu
            S->>CA: tăng bộ đếm sai (TTL 15 phút)
            S-->>C: ErrInvalidLogin
            C-->>FE: lỗi
        else đúng
            S->>CA: xoá bộ đếm
            S->>S: IssueToken (JWT, subject mailbox_portal, 12h, pv = fingerprint mật khẩu)
            S-->>C: token
            C->>DB: ghi log đăng nhập portal
            C-->>FE: token, ttl
            FE->>FE: sessionStorage bm_portal_token
        end
    end
```

### 2.2 Gọi API portal có token (dùng cho mọi chức năng bên dưới)

Áp dụng cho `info`, `password`, `autoreply`, `forward` (GET và POST).

1. FE dùng axios client riêng (`api/modules/portal.ts`, base `/api/portal`). Interceptor request gắn header `X-Portal-Token` lấy từ `sessionStorage` (`bm_portal_token`).
2. Request đi qua SafePath, IP whitelist, JWT, RBAC mà không bị kiểm tra (các lớp này đều bỏ qua `/api/portal/`).
3. Ctrl gọi `mailbox()` để lấy request từ ctx và `Session(X-Portal-Token)`. Bước 1 là `ParseToken`:
   - Bỏ tiền tố `Bearer ` nếu có; header rỗng thì lỗi.
   - Kiểm tra chữ ký HMAC (dùng chung secret với JWT admin), hạn 12 giờ, `subject = mailbox_portal`, `email` và `pv` không rỗng.
   - Bước 2 là kiểm tra lại mailbox **ở mỗi request**: đọc bảng `mailbox`, yêu cầu `active = 1` và `PasswordFingerprint(hash hiện tại) == pv` (`SessionValid`).
   - Một trong các bước sai thì đặt `code = 401`, msg "Your session has expired, please sign in again".
4. Hợp lệ thì Ctrl gọi Svc với email lấy từ token (không lấy email từ body), nên mỗi người chỉ tác động được tới hộp thư của mình.
5. FE interceptor response:
   - `code = 0` và `success` thì trả `data`.
   - `code = 401` thì xoá token và ném `PortalAuthError`. View bắt lỗi này, đặt `signedIn = false` (quay về màn đăng nhập) và báo "phiên đã hết hạn".
   - Lỗi khác thì hiện thông báo `msg`.

> Vì kiểm tra lại mailbox ở mỗi request: admin khoá mailbox, admin đổi mật khẩu mailbox, hoặc chủ hộp thư tự đổi mật khẩu thì mọi token portal cũ hết hiệu lực **ngay lập tức** (không phải chờ 12 giờ). Không cần Redis cho việc này.

```mermaid
sequenceDiagram
    autonumber
    participant V as View /portal
    participant AX as portal axios client
    participant MW as SafePath / IPWL / JWT / RBAC
    participant C as PortalCtrl.mailbox()
    participant S as mailbox_portal.Session
    participant DB as DB (mailbox)
    participant SV as Service (info, autoreply...)
    V->>AX: gọi API (vd portalGetAutoReply)
    AX->>AX: gắn X-Portal-Token từ sessionStorage
    AX->>MW: GET/POST /api/portal/...
    MW->>C: bỏ qua kiểm tra (/api/portal/)
    C->>S: Session(header)
    S->>S: ParseToken (chữ ký, hạn, subject, email, pv)
    S->>DB: SELECT mailbox WHERE username = email
    S->>S: SessionValid: active = 1 và fingerprint(password) == pv
    alt token sai / hết hạn / mailbox bị khoá / mật khẩu đã đổi
        S-->>C: ErrInvalidToken
        C-->>AX: code 401, msg phiên hết hạn
        AX->>AX: xoá token, ném PortalAuthError
        AX-->>V: PortalAuthError
        V->>V: signedIn = false, hiện màn đăng nhập
        V-->>V: cảnh báo "phiên đã hết hạn"
    else hợp lệ
        S-->>C: email
        C->>SV: xử lý với email trong token
        SV-->>C: dữ liệu / lỗi
        C-->>AX: code 0 + data, hoặc msg lỗi
        alt thành công
            AX-->>V: data
        else lỗi nghiệp vụ
            AX-->>V: hiện msg lỗi
        end
    end
```

### 2.3 Cài trả lời tự động khi vắng mặt

1. Người dùng bật trả lời tự động, nhập tiêu đề, nội dung, ngày bắt đầu/kết thúc, số ngày giữa 2 lần trả lời.
2. FE gọi `POST /api/portal/autoreply`.
3. Svc `SetAutoReply`:
   - `Validate`: nội dung tối đa 4000 ký tự, ngày đúng dạng YYYY-MM-DD, khoảng cách 1–30 ngày.
   - `loadMailbox` để lấy domain và local part.
   - `ApplyVacation`:
     - Tạo thư mục `vmail-data/<domain>/<local>/sieve/`.
     - Ghi `billionmail.sieve` (file tạm rồi đổi tên).
     - Nếu đã có `.dovecot.sieve` khác thì đổi tên thành `.bak-<time>`.
     - Tạo symlink `.dovecot.sieve → sieve/billionmail.sieve`.
     - Khi tắt: xoá symlink nếu nó trỏ vào script của BillionMail, rồi `restoreBackup` đổi tên bản `.dovecot.sieve.bak-*` mới nhất (nếu có) về lại `.dovecot.sieve`, nên bộ lọc Sieve cũ của người dùng chạy lại.
   - Upsert bảng `mailbox_autoreply`.
4. Ghi log và trả "Saved successfully".

```mermaid
sequenceDiagram
    autonumber
    actor M as Chủ hộp thư
    participant FE as Frontend /portal
    participant C as PortalCtrl
    participant S as mailbox_portal
    participant FS as vmail-data (ổ đĩa)
    participant DB as DB
    M->>FE: bật trả lời tự động, nhập nội dung
    FE->>C: POST /api/portal/autoreply + X-Portal-Token
    C->>C: Session lấy email
    C->>S: SetAutoReply(email, cfg)
    S->>S: Validate cfg
    S->>DB: loadMailbox(email)
    S->>FS: ApplyVacation
    alt enabled
        FS->>FS: ghi sieve/billionmail.sieve
        FS->>FS: backup .dovecot.sieve cũ nếu có
        FS->>FS: symlink .dovecot.sieve
    else disabled
        FS->>FS: xoá symlink nếu trỏ vào script của BillionMail
        opt có .dovecot.sieve.bak-*
            FS->>FS: khôi phục bản backup mới nhất về .dovecot.sieve
        end
    end
    S->>DB: UPSERT mailbox_autoreply
    C->>DB: ghi log
    C-->>FE: đã lưu
```

### 2.4 Thư đến khi đang bật trả lời tự động

```mermaid
sequenceDiagram
    autonumber
    participant X as Người gửi bên ngoài
    participant P as Postfix
    participant R as Rspamd
    participant D as Dovecot LMTP + Sieve
    participant MB as Hộp thư
    X->>P: SMTP gửi thư tới user@domain
    P->>R: quét spam
    R-->>P: điểm spam, header X-Spam
    P->>D: chuyển thư qua LMTP
    D->>MB: lưu thư vào INBOX
    D->>D: chạy ~/.dovecot.sieve (vacation)
    alt thư không phải spam, trong khoảng ngày, chưa trả lời người này trong N ngày
        D->>P: gửi thư trả lời tự động
        P->>X: thư trả lời tự động
    else
        D->>D: không trả lời
    end
```

### 2.5 Cài chuyển tiếp thư

1. FE gọi `POST /api/portal/forward` với `{enabled, to[]}`.
2. Svc `SetForward`:
   - `CleanForwardTargets`: kiểm tra định dạng email, bỏ trùng, bỏ chính địa chỉ của mình, tối đa 10 địa chỉ.
   - Chưa có dòng `alias` cho địa chỉ này: INSERT (`goto` = danh sách địa chỉ). Đã có: UPDATE `goto` và `active`.
3. Postfix đọc bảng `alias` qua pgsql. Thư đến được giao vào hộp thư và gửi thêm bản tới các địa chỉ chuyển tiếp.

```mermaid
sequenceDiagram
    autonumber
    actor M as Chủ hộp thư
    participant FE as Frontend /portal
    participant C as PortalCtrl
    participant S as mailbox_portal
    participant DB as DB (alias)
    participant P as Postfix
    M->>FE: nhập địa chỉ chuyển tiếp
    FE->>C: POST /api/portal/forward
    C->>S: SetForward(email, {enabled, to})
    S->>S: CleanForwardTargets (định dạng, bỏ trùng, tối đa 10)
    S->>DB: alias đã tồn tại?
    alt chưa có
        S->>DB: INSERT alias(address, goto, active)
    else đã có
        S->>DB: UPDATE alias goto, active
    end
    C-->>FE: đã lưu
    Note over P,DB: thư đến sau đó: Postfix tra alias, giao vào hộp thư và gửi thêm tới các địa chỉ goto
```

### 2.6 Chủ hộp thư đổi mật khẩu

1. Ở tab Mật khẩu, người dùng nhập mật khẩu cũ, mới và xác nhận. FE kiểm tra xác nhận khớp; không khớp thì báo lỗi và không gọi API.
2. FE gọi `POST /api/portal/password {old_password, new_password}` kèm `X-Portal-Token` (qua luồng 2.2).
3. Svc `ChangePassword`:
   - `loadMailbox`, kiểm tra mật khẩu cũ bằng md5-crypt; sai thì "Current password is incorrect".
   - `IsCompliantPassword`: tối thiểu 8 ký tự, có chữ hoa, chữ thường và chữ số; không đạt thì báo lỗi.
   - Băm md5-crypt, UPDATE `mailbox.password`, `password_encode` (Dovecot/Roundcube dùng mật khẩu mới ngay).
   - Ký token portal mới với `pv` theo hash mới và trả về `{token, ttl}`.
4. Ghi log `changed the mailbox password`.
5. FE lưu token mới vào `sessionStorage`, nên phiên hiện tại tiếp tục dùng được. Mọi token cũ (máy khác, tab khác) có `pv` cũ nên bị 401 ở request kế tiếp.

```mermaid
sequenceDiagram
    autonumber
    actor M as Chủ hộp thư
    participant FE as Frontend /portal
    participant C as PortalCtrl.Password
    participant S as mailbox_portal
    participant DB as DB (mailbox)
    M->>FE: nhập mật khẩu cũ, mới, xác nhận
    FE->>FE: confirm == new?
    alt không khớp
        FE-->>M: báo mật khẩu không khớp
    else khớp
        FE->>C: POST /api/portal/password + X-Portal-Token
        C->>S: Session(token) (luồng 2.2)
        C->>S: ChangePassword(email, old, new)
        S->>DB: loadMailbox
        alt sai mật khẩu cũ
            S-->>C: ErrWrongPassword
        else mật khẩu mới yếu
            S-->>C: ErrWeakPassword
        else hợp lệ
            S->>DB: UPDATE mailbox password, password_encode
            S->>S: IssueToken(email, hash mới) - pv mới
            S-->>C: token mới, ttl
            C->>DB: ghi log
        end
        C-->>FE: success + token / lỗi
        alt thành công
            FE->>FE: sessionStorage = token mới
            FE-->>M: Đã đổi mật khẩu
        else lỗi
            FE-->>M: hiện lỗi
        end
    end
    Note over FE,DB: các token cũ còn pv của hash cũ, Session trả 401 ở request tiếp theo
```

---

## 3. Báo cáo theo từng người nhận

### 3.1 Xem báo cáo

1. Người dùng mở `/reports` và chọn bộ lọc (chiến dịch, domain, trạng thái, khoảng ngày, email).
2. FE gọi `GET /api/report/recipients?...&page&page_size`.
3. Qua luồng chung. Module `report` dùng được với quyền `reports` hoặc `overview`.
4. Svc `report.List` ghép `mailstat_send_mails` với dữ liệu người gửi, chiến dịch, mở, nhấp và trả từng dòng.
5. Svc `report.Summarize` đếm tổng theo trạng thái: đã gửi, bounce, deferred, mở, nhấp, báo spam.
6. FE hiện thẻ tổng hợp (có tỷ lệ) và bảng. Bấm vào một thẻ thì lọc theo trạng thái đó.

### 3.2 Xuất CSV

1. FE gọi `GET /api/report/recipients_export` với cùng bộ lọc.
2. Svc `ExportCSV` lấy tối đa `ExportLimit` dòng.
3. Ctrl trả file `recipients-<time>.csv` có UTF-8 BOM, để Excel đọc đúng tiếng Việt.

```mermaid
sequenceDiagram
    autonumber
    actor U as Marketer
    participant FE as Frontend /reports
    participant C as ReportCtrl
    participant S as report service
    participant DB as DB (mailstat_*)
    U->>FE: chọn bộ lọc
    FE->>C: GET /api/report/recipients (qua JWT + RBAC)
    C->>S: List(filter)
    S->>DB: send_mails JOIN senders, tasks, opened, clicked
    DB-->>S: các dòng
    C->>S: Summarize(filter)
    S->>DB: đếm theo trạng thái
    C-->>FE: list, total, summary
    FE-->>U: thẻ tổng hợp + bảng
    U->>FE: bấm Xuất
    FE->>C: GET /api/report/recipients_export
    C->>S: ExportCSV(filter, ExportLimit)
    S->>DB: truy vấn
    C-->>FE: file CSV (UTF-8 BOM)
    FE-->>U: tải file
```

---

## 4. Automation (luồng gửi tự động)

### 4.1 Tạo và bật luồng

1. Người dùng mở `/automation`, tab "Luồng tự động", bấm "Tạo luồng".
2. FE tải các danh sách để chọn: nhóm (`/contact/group/all`), thẻ (`/tags/all`), template (`/email_template/all`), chiến dịch (`/batch_mail/task/list`), mailbox gửi (`/mailbox/list`).
3. Người dùng chọn trigger, rồi thêm các bước *Chờ* / *Gửi email* (có thể kèm điều kiện).
4. FE gọi `POST /api/automation/save`. Svc `SaveFlow` chạy `Flow.Validate`:
   - Trigger có đủ id (nhóm, thẻ hoặc chiến dịch).
   - Có ít nhất 1 bước gửi và tối đa 20 bước.
   - Bước chờ dài từ 1 phút đến 365 ngày.
   - Bước gửi có template, tiêu đề và người gửi hợp lệ.
   - Bước có điều kiện phải đứng sau một bước gửi.
   - Luồng mới lưu với `status = 0` (tạm dừng). Khi sửa trigger thì `last_scan_time = now`.
5. Người dùng bật luồng, FE gọi `POST /api/automation/status {status: 1}`. Nếu `last_scan_time = 0` thì đặt bằng `now`, để chỉ các sự kiện sau thời điểm bật mới được tính.
6. Tuỳ chọn: bấm "Thêm liên hệ hiện có", FE gọi `POST /api/automation/enroll_existing`. Svc `EnrollExisting` lấy toàn bộ liên hệ đang active của nhóm/thẻ và INSERT vào `automation_runs`, bỏ qua liên hệ đã có.

```mermaid
sequenceDiagram
    autonumber
    actor U as Marketer
    participant FE as Frontend /automation
    participant C as AutomationCtrl
    participant S as automation service
    participant DB as DB
    U->>FE: Tạo luồng
    FE->>C: GET nhóm, thẻ, template, chiến dịch, mailbox
    C-->>FE: dữ liệu cho các ô chọn
    U->>FE: chọn trigger, thêm bước Chờ / Gửi
    FE->>C: POST /api/automation/save
    C->>S: SaveFlow(flow)
    S->>S: Flow.Validate
    alt không hợp lệ
        S-->>C: lỗi (ví dụ "Bước 2: chọn template")
        C-->>FE: lỗi
    else hợp lệ
        S->>DB: INSERT automation_flows (status = 0) hoặc UPDATE
        C->>DB: ghi operation log
        C-->>FE: id
    end
    U->>FE: bật luồng
    FE->>C: POST /api/automation/status {status 1}
    C->>S: SetFlowStatus
    S->>DB: status = 1, last_scan_time = now nếu đang là 0
    opt Thêm liên hệ hiện có
        U->>FE: bấm Thêm liên hệ hiện có
        FE->>C: POST /api/automation/enroll_existing
        C->>S: EnrollExisting
        S->>DB: SELECT liên hệ active của nhóm/thẻ
        S->>DB: INSERT automation_runs ON CONFLICT DO NOTHING
        C-->>FE: added = N
    end
```

### 4.2 Bộ chạy automation (mỗi 1 phút)

**Bước A – Ghi danh (`scanTriggers`)**, chạy cho từng luồng đang bật, với khoảng thời gian `(last_scan_time, now]`:

| Trigger | Truy vấn |
|---|---|
| `contact_added` | `bm_contacts` với `group_id = X`, `active = 1`, `create_time` trong khoảng |
| `tag_added` | `bm_contact_tags` JOIN `bm_contacts` với `tag_id = X`, `create_time` trong khoảng |
| `opened` | `mailstat_opened` với `campaign_id = task`, `log_time` trong khoảng |
| `clicked` | `mailstat_clicked` với `campaign_id = task`, `log_time` trong khoảng |

Với mỗi kết quả: `INSERT automation_runs (step_index 0, next_run_at now, status waiting) ON CONFLICT (flow_id, contact_email) DO NOTHING`, nên mỗi liên hệ chỉ vào một luồng 1 lần. Xong thì cập nhật `last_scan_time = now`.

**Bước B – Chạy các bước đến hạn (`processDue` → `Advance`):**
1. Lấy tối đa 200 dòng `automation_runs` có `status = waiting` và `next_run_at ≤ now`, thuộc các luồng đang bật.
2. Với mỗi dòng, `Advance`:
   1. `Stopped()`: liên hệ đã huỷ đăng ký (`bm_contacts.active = 0`) hoặc có trong `abnormal_recipient`. Nếu đúng thì `status = stopped`.
   2. Lặp qua các bước bắt đầu từ `step_index`:
      - **Chờ:** `step_index++`, `next_run_at = now + phút × 60`, dừng vòng lặp.
      - **Gửi:**
        - `ConditionMet`: điều kiện mở/nhấp được kiểm tra trong `mailstat_opened/clicked` với `campaign_id = 1.500.000.000 + flowId` và `log_time ≥ last_sent_at`. Không đạt thì bỏ qua bước này và đi tiếp.
        - `CanSend`: gọi `send_limit.Take`. Domain đã hết hạn mức thì `next_run_at = now + 10 phút`, dừng.
        - `Send`: lấy template và liên hệ, `RenderForContact` (biến và link huỷ đăng ký), lấy SMTP sender (dùng lại theo địa chỉ gửi trong mỗi lượt chạy), `GenerateMessageID`, `MailTracker` gắn pixel mở và link tracking, gửi qua Postfix.
        - Lỗi gửi: `attempts++`. Đủ 3 lần thì `status = failed`, chưa đủ thì `next_run_at = now + 15 phút`.
        - Thành công: `sent_count++`, `last_sent_at = now`, `step_index++`, đi tiếp sang bước sau.
   3. Hết bước thì `status = done`.
3. UPDATE dòng `automation_runs`.

Có cờ `running` nên nếu lượt trước chưa xong thì lượt mới bị bỏ qua.

```mermaid
sequenceDiagram
    autonumber
    participant T as Timer (1 phút)
    participant A as automation.Tick
    participant DB as DB
    participant SL as send_limit
    participant RD as Redis
    participant BM as batch_mail.RenderForContact
    participant SM as SMTP sender
    participant P as Postfix
    T->>A: Tick
    A->>A: running? bỏ qua nếu đang chạy
    A->>DB: SELECT automation_flows WHERE status = 1
    loop mỗi luồng
        A->>DB: truy vấn sự kiện trigger trong (last_scan_time, now]
        A->>DB: INSERT automation_runs ON CONFLICT DO NOTHING
        A->>DB: UPDATE last_scan_time = now
    end
    A->>DB: SELECT runs waiting, next_run_at ≤ now, LIMIT 200
    loop mỗi run
        A->>DB: Stopped? (bm_contacts.active = 0 hoặc abnormal_recipient)
        alt đã rời
            A->>A: status = stopped
        else
            loop các bước từ step_index
                alt bước Chờ
                    A->>A: next_run_at = now + chờ, step_index++, dừng
                else bước Gửi
                    opt có điều kiện
                        A->>DB: mailstat_opened / clicked của luồng từ last_sent_at
                        alt không đạt
                            A->>A: bỏ qua bước, step_index++
                        end
                    end
                    A->>SL: Take(addresser)
                    SL->>RD: INCR bộ đếm giờ / ngày
                    alt hết hạn mức
                        A->>A: next_run_at = now + 10 phút, dừng
                    else còn hạn mức
                        A->>DB: template, contact
                        A->>BM: render nội dung, tiêu đề, link huỷ đăng ký
                        A->>SM: GenerateMessageID, gắn tracking
                        SM->>P: SMTP gửi
                        alt lỗi
                            A->>A: attempts++, thử lại sau 15 phút, sau 3 lần thì failed
                        else thành công
                            A->>A: sent_count++, last_sent_at = now, step_index++
                        end
                    end
                end
            end
        end
        A->>DB: UPDATE automation_runs
    end
```

### 4.3 Người nhận mở hoặc nhấp email của luồng (đầu vào cho điều kiện và trigger)

```mermaid
sequenceDiagram
    autonumber
    actor R as Người nhận
    participant MC as Trình đọc mail
    participant H as /pmta/* (CampaignEventHandler)
    participant DB as DB
    R->>MC: mở email
    MC->>H: GET pixel tracking (token ký HMAC)
    H->>H: kiểm tra chữ ký token
    H->>DB: INSERT mailstat_opened (campaign_id = 1.5e9 + flowId, recipient)
    R->>MC: nhấp link
    MC->>H: GET link tracking
    H->>DB: INSERT mailstat_clicked
    H-->>MC: 302 tới URL gốc
    Note over DB: lượt chạy automation kế tiếp đọc các dòng này để xét điều kiện "đã mở / đã nhấp"
```

### 4.4 Xem tiến độ liên hệ trong luồng

1. Ở bảng luồng (`FlowTable.vue`), bấm "Liên hệ". Modal `FlowRuns.vue` mở với bộ lọc trạng thái = Tất cả, ô tìm rỗng, trang 1.
2. FE gọi `GET /api/automation/runs?flow_id&status&keyword&page&page_size`, qua JWT + RBAC (module `automation`).
3. API kiểm tra `flow_id ≥ 1`, `status ∈ {'', waiting, done, stopped, failed}`.
4. Svc `ListRuns`:
   - Chuẩn hoá `page ≥ 1`. `page_size` ngoài 1–200 thì dùng 20.
   - Lọc `automation_runs` theo `flow_id`, `status` (nếu có), `contact_email LIKE %keyword%` (nếu có).
   - `COUNT` lấy tổng, rồi lấy trang hiện tại sắp xếp `id DESC`.
5. Trả `{total, list}`. Mỗi dòng có `contact_email`, `status`, `step_index`, `sent_count`, `next_run_at`, `last_error`.
6. FE hiển thị:
   - Bước = `min(step_index, số bước) / số bước`.
   - "Bước tiếp lúc" chỉ hiện khi đang `waiting`.
   - Lỗi gần nhất (rút gọn).
7. Đổi bộ lọc, tìm kiếm hoặc chuyển trang thì gọi lại API (đổi bộ lọc thì về trang 1).

```mermaid
sequenceDiagram
    autonumber
    actor U as Marketer
    participant FT as FlowTable.vue
    participant FR as FlowRuns.vue (modal)
    participant MW as JWT + RBAC
    participant C as AutomationCtrl.Runs
    participant S as automation.ListRuns
    participant DB as DB
    U->>FT: bấm "Liên hệ" của luồng
    FT->>FR: open(flow)
    FR->>FR: status = '', keyword = '', page = 1
    FR->>MW: GET /api/automation/runs?flow_id&status&keyword&page&page_size
    MW->>C: module automation
    C->>S: ListRuns(flowId, status, keyword, page, pageSize)
    S->>S: page ≥ 1, pageSize ngoài 1..200 thì 20
    S->>DB: COUNT automation_runs WHERE flow_id (+ status, + email LIKE)
    S->>DB: SELECT ... ORDER BY id DESC LIMIT/OFFSET
    S-->>C: list, total
    C-->>FR: {total, list}
    FR-->>U: bảng: email, trạng thái, bước x/y, đã gửi, bước tiếp lúc, lỗi
    opt đổi lọc / tìm / sang trang
        U->>FR: thao tác
        FR->>MW: gọi lại API (lọc mới thì page = 1)
    end
```

---

## 5. Webhook

### 5.1 Cấu hình webhook

1. Người dùng vào tab Webhook, bấm "Thêm", nhập tên, URL, sự kiện và secret (để trống thì hệ thống tự tạo).
2. FE gọi `POST /api/webhook/save`. Svc `SaveEndpoint`:
   - `ValidateURL`: chỉ nhận http/https.
   - `ParseEvents`: chỉ nhận sự kiện có trong danh sách.
   - Secret trống: khi tạo thì `NewSecret()`, khi sửa thì giữ secret cũ.
   - INSERT hoặc UPDATE `webhook_endpoints`.
3. "Test": `POST /api/webhook/test`. Svc `TestEndpoint` gửi ngay sự kiện `webhook.test` có chữ ký và ghi `last_status / last_error` vào endpoint.

```mermaid
sequenceDiagram
    autonumber
    actor U as Admin / Marketer
    participant FE as Frontend tab Webhook
    participant C as WebhookCtrl
    participant S as webhook service
    participant DB as DB
    participant RX as Hệ thống nhận (n8n, CRM)
    U->>FE: nhập tên, URL, sự kiện
    FE->>C: POST /api/webhook/save
    C->>S: SaveEndpoint
    S->>S: ValidateURL, ParseEvents, tạo secret nếu trống
    S->>DB: INSERT / UPDATE webhook_endpoints
    C-->>FE: id
    U->>FE: bấm Test
    FE->>C: POST /api/webhook/test
    C->>S: TestEndpoint
    S->>RX: POST webhook.test + chữ ký
    RX-->>S: HTTP status
    S->>DB: UPDATE last_status, last_error, last_sent_at
    C-->>FE: kết quả
```

### 5.2 Thu thập và gửi sự kiện (mỗi 20 giây)

**collect** đọc 6 nguồn, mỗi nguồn có con trỏ riêng trong `webhook_cursor`:

| Nguồn | Bảng | Cột con trỏ | Sự kiện |
|---|---|---|---|
| opened | `mailstat_opened` | `id` | `email.opened` |
| clicked | `mailstat_clicked` | `id` | `email.clicked` |
| complaints | `mailstat_complaints` | `id` | `email.complained` |
| unsubscribe | `unsubscribe_records` | `id` | `contact.unsubscribed` |
| send | `mailstat_send_mails` (+ senders, message_ids) | `log_time_millis` | `email.delivered` / `bounced` / `deferred` theo status |
| receive | `mailstat_receive_mails` | `log_time_millis` | `email.received` |

1. Lấy các endpoint đang bật.
2. Với mỗi nguồn:
   - Chưa có con trỏ (lần chạy đầu) hoặc không có endpoint nào: đặt con trỏ = MAX hiện tại (bỏ qua dữ liệu cũ) và chuyển nguồn tiếp.
   - Có: lấy tối đa 500 dòng mới hơn con trỏ, tạo payload `{event, time, data}`. Với mỗi endpoint đã đăng ký sự kiện đó, INSERT `webhook_queue (pending)`. Lưu con trỏ mới.

**deliver:**
1. Lấy tối đa 100 dòng `webhook_queue` có `status = pending`, `next_try_at ≤ now`, endpoint đang bật.
2. POST JSON kèm các header:
   - `X-BillionMail-Event`
   - `X-BillionMail-Timestamp`
   - `X-BillionMail-Signature = sha256=HMAC(secret, timestamp + "." + body)`
3. Nhận 2xx thì `status = sent`. Lỗi thì `attempts++` và `NextRetry` hẹn lại sau 1 phút, 5 phút, 30 phút, 2 giờ, 6 giờ. Sau 6 lần thì `status = failed`.
4. Cập nhật kết quả gần nhất vào endpoint.

**Prune** (mỗi 24 giờ): xoá các dòng queue cũ hơn 7 ngày.

```mermaid
sequenceDiagram
    autonumber
    participant T as Timer (20 giây)
    participant W as webhook.Tick
    participant DB as DB
    participant RX as Hệ thống nhận
    T->>W: Tick
    W->>DB: SELECT webhook_endpoints WHERE active = 1
    loop 6 nguồn (opened, clicked, complaints, unsubscribe, send, receive)
        W->>DB: đọc webhook_cursor
        alt chưa có con trỏ hoặc không có endpoint
            W->>DB: con trỏ = MAX hiện tại (bỏ qua dữ liệu cũ)
        else
            W->>DB: SELECT các dòng có cursor lớn hơn con trỏ, LIMIT 500
            loop mỗi dòng và mỗi endpoint đã đăng ký sự kiện
                W->>DB: INSERT webhook_queue (pending)
            end
            W->>DB: lưu con trỏ mới
        end
    end
    W->>DB: SELECT queue pending, next_try_at ≤ now, LIMIT 100
    loop mỗi delivery
        W->>W: Sign(secret, timestamp, body)
        W->>RX: POST JSON + X-BillionMail-Signature
        alt 2xx
            W->>DB: status = sent
        else lỗi và chưa quá 6 lần
            W->>DB: attempts++, next_try_at = now + backoff
        else quá 6 lần
            W->>DB: status = failed
        end
        W->>DB: UPDATE endpoint last_status, last_error
    end
```

### 5.3 Hệ thống nhận xác thực chữ ký

```mermaid
sequenceDiagram
    autonumber
    participant BM as BillionMail
    participant RX as Hệ thống nhận
    BM->>RX: POST body + Timestamp + Signature
    RX->>RX: tính sha256 HMAC(secret, timestamp + "." + body)
    alt khớp Signature và timestamp còn mới
        RX-->>BM: 200 OK
        RX->>RX: xử lý sự kiện
    else không khớp
        RX-->>BM: 401 (BillionMail sẽ thử lại)
    end
```

### 5.4 Xem lịch sử và gửi lại

1. Ở bảng webhook (`WebhookTable.vue`), bấm "Lịch sử". Modal mở ở trang 1.
2. FE gọi `GET /api/webhook/deliveries?endpoint_id&status=&page&page_size`, qua JWT + RBAC (module `automation` hoặc `settings`).
3. Svc `ListDeliveries`:
   - Chuẩn hoá trang như 4.4.
   - Lọc `webhook_queue` theo `endpoint_id` (và `status` nếu có), `COUNT`, lấy trang `id DESC`.
   - Lịch sử chỉ giữ 7 ngày vì `Prune` chạy mỗi 24 giờ.
4. FE hiển thị thời gian, sự kiện, trạng thái (pending/sent/failed), số lần thử, nội dung hoặc lỗi gần nhất. Nút "Thử lại" chỉ hiện khi `status ≠ sent`.
5. Bấm "Thử lại":
   - FE gọi `POST /api/webhook/retry {id}`.
   - Svc `RetryDelivery` UPDATE `status = pending, attempts = 0, next_try_at = 0`.
   - FE tải lại danh sách.
6. Lượt `webhook.Tick` kế tiếp (tối đa khoảng 20 giây sau) gửi lại. Nếu endpoint đang tắt thì dòng vẫn ở `pending` và chưa được gửi, vì `deliver` chỉ lấy endpoint `active = 1`.

```mermaid
sequenceDiagram
    autonumber
    actor U as Người dùng
    participant WT as WebhookTable.vue
    participant MW as JWT + RBAC
    participant C as WebhookCtrl
    participant S as webhook service
    participant DB as DB
    participant T as Timer 20s (webhook.Tick)
    participant RX as Hệ thống nhận
    U->>WT: bấm "Lịch sử"
    WT->>MW: GET /api/webhook/deliveries?endpoint_id&page
    MW->>C: Deliveries
    C->>S: ListDeliveries(endpointId, status, page, size)
    S->>DB: COUNT + SELECT webhook_queue WHERE endpoint_id ORDER BY id DESC
    C-->>WT: {total, list}
    WT-->>U: bảng lịch sử, nút Thử lại cho dòng chưa sent
    U->>WT: bấm "Thử lại"
    WT->>MW: POST /api/webhook/retry {id}
    MW->>C: Retry
    C->>S: RetryDelivery(id)
    S->>DB: UPDATE status = pending, attempts = 0, next_try_at = 0
    C-->>WT: ok
    WT->>MW: tải lại danh sách
    T->>S: deliver()
    S->>DB: pending, next_try_at ≤ now, endpoint active
    alt endpoint đang tắt
        S->>S: bỏ qua, dòng vẫn pending
    else
        S->>RX: POST có chữ ký
        RX-->>S: HTTP status
        S->>DB: sent / attempts++ backoff / failed
    end
```

---

## 6. API key

### 6.1 Tạo API key

1. Người dùng vào Cài đặt → API Keys, nhập tên, số request mỗi phút và ngày hết hạn.
2. FE gọi `POST /api/api_key/create`, qua luồng chung (module `settings`).
3. Ctrl lấy `accountId` của người đang đăng nhập. Svc `CreateApiKey`:
   - Kiểm tra tên. Nếu có ngày hết hạn thì phải ở tương lai.
   - `NewApiKeyValue()` tạo `bm_` + 48 ký tự hex ngẫu nhiên.
   - INSERT `api_keys (key_prefix = 10 ký tự đầu, key_hash = SHA-256, account_id, rate_limit, expires_at)`.
4. Key gốc chỉ trả về đúng 1 lần. FE hiện ô để sao chép kèm cảnh báo. DB chỉ lưu hash.
5. Admin thấy key của mọi tài khoản, người khác chỉ thấy key của mình. Tắt key (`/api_key/status`) hoặc xoá key (`/api_key/delete`) đều xoá cache của key đó.

```mermaid
sequenceDiagram
    autonumber
    actor U as Người dùng
    participant FE as Frontend Settings/API Keys
    participant C as ApiKeyCtrl
    participant S as rbac.CreateApiKey
    participant DB as DB
    U->>FE: nhập tên, rate limit, ngày hết hạn
    FE->>C: POST /api/api_key/create (JWT phiên đăng nhập)
    C->>C: CurrentAccountId
    C->>S: CreateApiKey(accountId, name, rate, expires)
    S->>S: validate, NewApiKeyValue = bm_xxx
    S->>S: HashApiKey = SHA-256
    S->>DB: INSERT api_keys (prefix, hash, account_id...)
    S-->>C: key gốc
    C->>DB: ghi operation log
    C-->>FE: key (chỉ một lần)
    FE-->>U: hiện key, nút Sao chép, cảnh báo không xem lại được
```

### 6.2 Hệ thống ngoài gọi API bằng API key

1. Client gửi `X-API-Key: bm_...` (hoặc `Authorization: Bearer bm_...`).
2. **SafePath**: request `/api/` có API key thì cho qua. Việc kiểm tra key do JWT middleware làm.
3. **IPWL**: vẫn áp dụng. Nếu bật whitelist thì IP của client phải nằm trong danh sách.
4. **JWT**:
   - `ApiKeyFromRequest` tìm thấy key. `ApiKeyForbiddenPath` (`api_key`, `users`, `account`, `role`, `permission`) thì trả 403.
   - `AuthenticateApiKey`:
     - Lấy bản ghi từ cache `API_KEY_<hash>` (30 giây). Không có thì đọc DB theo `key_hash`.
     - `ApiKeyUsable`: key bị tắt thì "Invalid API key", hết hạn thì "API key has expired".
     - Đếm theo phút: `INCR BM_APIKEY_RATE:<id>:<phút>` (hết hạn sau 120 giây). Vượt `rate_limit` thì trả code 429. Redis lỗi thì vẫn cho qua.
     - Lần dùng trước cách hơn 60 giây thì cập nhật `last_used_at`.
   - Đưa `accountId` của chủ key vào context (`apiKey = true`).
5. **RBAC**: xét như với tài khoản chủ key (bị khoá thì 401, không có quyền module thì 403).
6. Ctrl xử lý bình thường. Vì vậy mọi API sẵn có (contacts, nhóm, template, chiến dịch, mailbox, domain...) đều gọi được bằng key.

```mermaid
sequenceDiagram
    autonumber
    participant X as Hệ thống ngoài
    participant SP as SafePath
    participant IP as IPWL
    participant J as JWT
    participant CA as Cache
    participant DB as DB
    participant RD as Redis
    participant R as RBAC
    participant C as Ctrl bất kỳ
    X->>SP: /api/contact/... + X-API-Key bm_xxx
    SP->>SP: có API key thì bỏ qua kiểm tra session safe path
    SP->>IP: tiếp tục
    alt bật whitelist và IP không có trong danh sách
        IP-->>X: 403
    end
    IP->>J: tiếp tục
    J->>J: ApiKeyFromRequest
    alt đường dẫn cấm (users, api_key, role...)
        J-->>X: 403 API keys cannot manage users or API keys
    end
    J->>CA: API_KEY_hash
    alt không có trong cache
        J->>DB: SELECT api_keys WHERE key_hash
        J->>CA: lưu 30 giây
    end
    J->>J: ApiKeyUsable (active, expires_at)
    alt bị tắt hoặc hết hạn
        J-->>X: 401
    end
    J->>RD: INCR BM_APIKEY_RATE id phút
    alt vượt rate_limit
        J-->>X: 429 rate limit exceeded
    end
    opt lần dùng trước cách hơn 60 giây
        J->>DB: UPDATE last_used_at
    end
    J->>R: ctx accountId = chủ key
    R->>DB: AccessForAccount(chủ key)
    alt chủ key bị khoá hoặc không có quyền
        R-->>X: 401 / 403
    end
    R->>C: xử lý
    C-->>X: JSON
```

### 6.3 Tài liệu API

`GET /swagger` (Swagger UI) và `GET /api.json` (OpenAPI) do GoFrame sinh từ các struct `g.Meta` của request. Cả hai vẫn nằm sau SafePath và IP whitelist.

---

## 7. Giới hạn gửi theo domain

### 7.1 Cấu hình giới hạn

1. Cài đặt → Giới hạn gửi. Chọn domain, nhập giới hạn mỗi giờ và mỗi ngày (0 là không giới hạn).
2. FE gọi `POST /api/send_limit/save`. Svc `Save`:
   - `Validate`: domain viết thường, giới hạn từ 0 đến 10 triệu.
   - Nếu cả hai giới hạn bằng 0 thì DELETE. Nếu không thì UPSERT `domain_send_limits`.
   - Xoá cache giới hạn (bình thường cache 1 phút).
3. `GET /api/send_limit/list` trả cấu hình kèm số đã dùng (đọc từ Redis key giờ/ngày hiện tại).

```mermaid
sequenceDiagram
    autonumber
    actor A as Admin
    participant FE as Frontend Settings/Giới hạn gửi
    participant C as SendLimitCtrl
    participant S as send_limit
    participant DB as DB
    participant RD as Redis
    A->>FE: chọn domain, giới hạn giờ / ngày
    FE->>C: POST /api/send_limit/save
    C->>S: Save(limit)
    S->>S: Validate
    alt hourly = 0 và daily = 0
        S->>DB: DELETE domain_send_limits
    else
        S->>DB: UPSERT domain_send_limits
    end
    S->>S: xoá cache giới hạn
    C->>DB: ghi operation log
    C-->>FE: đã lưu
    FE->>C: GET /api/send_limit/list
    C->>S: List
    S->>DB: đọc cấu hình
    S->>RD: GET bộ đếm giờ và ngày hiện tại
    C-->>FE: giới hạn + số đã dùng
```

### 7.2 Kiểm tra hạn mức khi gửi (`Take`)

1. `DomainOf(sender)` lấy domain từ địa chỉ gửi. Domain không có cấu hình thì cho gửi luôn.
2. Có giới hạn giờ: `INCR BM_SENDLIMIT:<domain>:h:<YYYYMMDDHH>` (hết hạn sau 2 giờ). Vượt giới hạn thì `DECR` và trả `false`.
3. Có giới hạn ngày: `INCR BM_SENDLIMIT:<domain>:d:<YYYYMMDD>` (hết hạn sau 48 giờ). Vượt giới hạn thì `DECR` cả key ngày lẫn key giờ, trả `false`.
4. Redis lỗi thì trả `true` để không chặn mail.

Cách xử lý khi hết hạn mức ở từng nơi gửi:

| Nơi gửi | Hàm | Khi hết hạn mức |
|---|---|---|
| Chiến dịch (`task_executor.processRecipientBatch`) | `send_limit.Wait` | Cứ 30 giây kiểm tra lại, chờ sang khung giờ/ngày mới, dừng chờ khi task bị huỷ |
| API gửi (`ProcessApiMailQueue`, `WorkerPool.processMail`) | `send_limit.Take` | Bỏ qua, giữ `status = pending`, lượt chạy sau gửi tiếp |
| Automation (`liveEnv.CanSend`) | `send_limit.Take` | `next_run_at = now + 10 phút` |

```mermaid
sequenceDiagram
    autonumber
    participant TE as Task executor (chiến dịch)
    participant AQ as API mail queue
    participant AU as Automation
    participant SL as send_limit.Take
    participant RD as Redis
    participant P as Postfix
    par Chiến dịch
        loop mỗi người nhận
            TE->>SL: Wait(addresser, 30s)
            loop đến khi còn hạn mức
                SL->>RD: INCR giờ / ngày
                alt vượt giới hạn
                    SL->>RD: DECR
                    SL-->>TE: chưa được gửi, chờ 30 giây
                end
            end
            TE->>P: gửi
        end
    and API gửi
        AQ->>SL: Take(addresser)
        alt false
            AQ->>AQ: giữ pending, xử lý ở lượt sau
        else true
            AQ->>P: gửi
        end
    and Automation
        AU->>SL: Take(addresser)
        alt false
            AU->>AU: next_run_at = now + 10 phút
        else true
            AU->>P: gửi
        end
    end
```

---

## Phụ lục: bảng dữ liệu liên quan

| Tính năng | Bảng / key |
|---|---|
| Người dùng & quyền | `account`, `role` (cột `modules`, `read_only`), `account_role`, cache `ACCOUNT_ACCESS_<id>` |
| Portal | `mailbox`, `alias`, `mailbox_autoreply`, file `vmail-data/<domain>/<user>/sieve/billionmail.sieve`, cache `PORTAL_LOGIN_FAIL_*` |
| Báo cáo | `mailstat_send_mails`, `mailstat_senders`, `mailstat_message_ids`, `mailstat_opened`, `mailstat_clicked`, `mailstat_complaints`, `email_tasks` |
| Automation | `automation_flows`, `automation_runs` |
| Webhook | `webhook_endpoints`, `webhook_queue`, `webhook_cursor` |
| API key | `api_keys`, cache `API_KEY_<hash>`, Redis `BM_APIKEY_RATE:<id>:<phút>` |
| Giới hạn gửi | `domain_send_limits`, Redis `BM_SENDLIMIT:<domain>:h:<giờ>` / `:d:<ngày>` |
