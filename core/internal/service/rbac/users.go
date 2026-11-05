package rbac

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"billionmail-core/internal/service/public"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/crypto/bcrypt"
)

// User and role management for the "Users & roles" settings page.

// RoleBrief is a role reference attached to a user.
type RoleBrief struct {
	RoleId   int64  `json:"role_id"`
	RoleName string `json:"role_name"`
}

// UserInfo is a user row for the management page.
type UserInfo struct {
	AccountId     int64       `json:"account_id"`
	Username      string      `json:"username"`
	Email         string      `json:"email"`
	Status        int         `json:"status"`
	LastLoginTime int64       `json:"last_login_time"`
	CreateTime    int64       `json:"create_time"`
	Roles         []RoleBrief `json:"roles"`
}

// RoleInfo is a role row for the management page.
type RoleInfo struct {
	RoleId      int64    `json:"role_id"`
	RoleName    string   `json:"role_name"`
	Description string   `json:"description"`
	Modules     []string `json:"modules"`
	ReadOnly    bool     `json:"read_only"`
	Builtin     bool     `json:"builtin"`
	Users       int      `json:"users"`
}

type roleRow struct {
	RoleId      int64  `json:"role_id"`
	RoleName    string `json:"role_name"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	Modules     string `json:"modules"`
	ReadOnly    int    `json:"read_only"`
}

func (r roleRow) access() RoleAccess {
	return RoleAccess{Name: r.RoleName, Modules: ParseModules(r.Modules), ReadOnly: r.ReadOnly == 1}
}

var (
	ErrUsernameInvalid  = errors.New("Username must be 3-32 characters: letters, digits, dot, dash or underscore")
	ErrPasswordTooShort = errors.New("Password must be at least 8 characters")
	ErrLastAdmin        = errors.New("At least one active administrator must remain")
	ErrSelfAction       = errors.New("You cannot disable or delete your own account")
	ErrBuiltinRole      = errors.New("The admin role cannot be changed or deleted")
	ErrRoleInUse        = errors.New("The role is still assigned to users")
	ErrRoleNameInvalid  = errors.New("Role name must be 2-32 characters: letters, digits, dash or underscore")
	ErrNoRole           = errors.New("Select at least one role")
)

var (
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,32}$`)
	roleNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{2,32}$`)
)

// ValidateUsername checks the username format.
func ValidateUsername(u string) error {
	if !usernamePattern.MatchString(u) {
		return ErrUsernameInvalid
	}
	return nil
}

// ValidatePassword checks the minimum password policy.
func ValidatePassword(p string) error {
	if len(p) < 8 {
		return ErrPasswordTooShort
	}
	return nil
}

// ValidateRoleName checks the role name format.
func ValidateRoleName(n string) error {
	if !roleNamePattern.MatchString(n) {
		return ErrRoleNameInvalid
	}
	return nil
}

// CurrentAccountId returns the signed-in account of the request in ctx.
func CurrentAccountId(ctx context.Context) int64 {
	if r := ghttp.RequestFromCtx(ctx); r != nil {
		if v := r.GetCtxVar("accountId"); !v.IsNil() {
			return v.Int64()
		}
	}
	return GetCurrentAccountId(ctx)
}

func accessCacheKey(accountId int64) string { return fmt.Sprintf("ACCOUNT_ACCESS_%d", accountId) }

type accountAccess struct {
	Status int
	Roles  []RoleAccess
}

// AccessForAccount returns the account status and role access (cached briefly
// so that changes apply within seconds without a DB hit per request).
func AccessForAccount(ctx context.Context, accountId int64) (status int, roles []RoleAccess, err error) {
	key := accessCacheKey(accountId)
	if cached, ok := public.GetCache(key).(accountAccess); ok {
		return cached.Status, cached.Roles, nil
	}
	statusVal, err := g.DB().Model("account").Where("account_id", accountId).Value("status")
	if err != nil {
		return 0, nil, err
	}
	if statusVal == nil {
		return 0, nil, nil
	}
	rows, err := rolesOfAccount(ctx, accountId)
	if err != nil {
		return 0, nil, err
	}
	for _, r := range rows {
		if r.Status == 1 {
			roles = append(roles, r.access())
		}
	}
	status = statusVal.Int()
	public.SetCache(key, accountAccess{Status: status, Roles: roles}, 15)
	return status, roles, nil
}

func invalidateAccess(accountId int64) {
	public.RemoveCache(accessCacheKey(accountId))
	public.RemoveCache(fmt.Sprintf("ACCOUNT_ROLES_%d", accountId))
}

func rolesOfAccount(ctx context.Context, accountId int64) ([]roleRow, error) {
	var rows []roleRow
	err := g.DB().Model("role r").
		InnerJoin("account_role ar", "r.role_id = ar.role_id").
		Where("ar.account_id", accountId).
		Fields("r.role_id, r.role_name, r.description, r.status, r.modules, r.read_only").
		OrderAsc("r.role_id").
		Scan(&rows)
	return rows, err
}

// ListUsers returns users with their roles.
func ListUsers(ctx context.Context, keyword string, page, pageSize int) ([]UserInfo, int, error) {
	m := g.DB().Model("account")
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		m = m.Where("(username ILIKE ? OR email ILIKE ?)", "%"+keyword+"%", "%"+keyword+"%")
	}
	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}
	var users []UserInfo
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	err = m.Fields("account_id, username, email, status, last_login_time, create_time").
		OrderAsc("account_id").Page(page, pageSize).Scan(&users)
	if err != nil {
		return nil, 0, err
	}
	for i := range users {
		rows, err := rolesOfAccount(ctx, users[i].AccountId)
		if err != nil {
			return nil, 0, err
		}
		users[i].Roles = []RoleBrief{}
		for _, r := range rows {
			users[i].Roles = append(users[i].Roles, RoleBrief{RoleId: r.RoleId, RoleName: r.RoleName})
		}
	}
	return users, total, nil
}

func adminRoleId(ctx context.Context) (int64, error) {
	v, err := g.DB().Model("role").Where("role_name", AdminRoleName).Value("role_id")
	if err != nil || v == nil {
		return 0, err
	}
	return v.Int64(), nil
}

// activeAdminIds returns enabled accounts holding the admin role.
func activeAdminIds(ctx context.Context) ([]int64, error) {
	arr, err := g.DB().Model("account a").
		InnerJoin("account_role ar", "a.account_id = ar.account_id").
		InnerJoin("role r", "r.role_id = ar.role_id").
		Where("r.role_name", AdminRoleName).
		Where("a.status", 1).
		Fields("a.account_id").Array()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(arr))
	for _, v := range arr {
		ids = append(ids, v.Int64())
	}
	return ids, nil
}

// RemainsAdmin reports whether at least one active admin is left after the
// account `changed` ends up with the given admin/active state.
func RemainsAdmin(activeAdmins []int64, changed int64, staysActiveAdmin bool) bool {
	if staysActiveAdmin {
		return true
	}
	for _, id := range activeAdmins {
		if id != changed {
			return true
		}
	}
	return false
}

func validRoleIds(ctx context.Context, roleIds []int64) ([]int64, error) {
	if len(roleIds) == 0 {
		return nil, ErrNoRole
	}
	arr, err := g.DB().Model("role").WhereIn("role_id", roleIds).Fields("role_id").Array()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(arr))
	for _, v := range arr {
		ids = append(ids, v.Int64())
	}
	if len(ids) == 0 {
		return nil, ErrNoRole
	}
	return ids, nil
}

func bindRoles(ctx context.Context, accountId int64, roleIds []int64) error {
	if _, err := g.DB().Model("account_role").Where("account_id", accountId).Delete(); err != nil {
		return err
	}
	for _, id := range roleIds {
		if _, err := g.DB().Model("account_role").Data(g.Map{
			"account_id":  accountId,
			"role_id":     id,
			"create_time": time.Now().Unix(),
		}).InsertIgnore(); err != nil {
			return err
		}
	}
	invalidateAccess(accountId)
	return nil
}

// CreateUser adds a new account with the given roles.
func CreateUser(ctx context.Context, username, email, password string, roleIds []int64) error {
	username = strings.TrimSpace(username)
	if err := ValidateUsername(username); err != nil {
		return err
	}
	if err := ValidatePassword(password); err != nil {
		return err
	}
	ids, err := validRoleIds(ctx, roleIds)
	if err != nil {
		return err
	}
	exists, err := g.DB().Model("account").Where("username", username).Count()
	if err != nil {
		return err
	}
	if exists > 0 {
		return fmt.Errorf("Username %s already exists", username)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	if _, err = g.DB().Model("account").Data(g.Map{
		"username":    username,
		"password":    string(hash),
		"email":       strings.TrimSpace(email),
		"status":      1,
		"language":    "",
		"create_time": now,
		"update_time": now,
	}).Insert(); err != nil {
		return err
	}
	idVal, err := g.DB().Model("account").Where("username", username).Value("account_id")
	if err != nil || idVal == nil {
		return fmt.Errorf("failed to load the new account: %v", err)
	}
	return bindRoles(ctx, idVal.Int64(), ids)
}

// UpdateUser changes email, status and roles of an account.
func UpdateUser(ctx context.Context, actorId, accountId int64, email string, status int, roleIds []int64) error {
	ids, err := validRoleIds(ctx, roleIds)
	if err != nil {
		return err
	}
	if status != 1 {
		status = 0
	}
	if accountId == actorId && status != 1 {
		return ErrSelfAction
	}
	adminId, err := adminRoleId(ctx)
	if err != nil {
		return err
	}
	staysAdmin := false
	for _, id := range ids {
		if id == adminId {
			staysAdmin = true
		}
	}
	if accountId == actorId && !staysAdmin {
		// Removing your own admin role would lock you out of this page.
		if admins, _ := activeAdminIds(ctx); containsId(admins, actorId) {
			return ErrSelfAction
		}
	}
	admins, err := activeAdminIds(ctx)
	if err != nil {
		return err
	}
	if !RemainsAdmin(admins, accountId, staysAdmin && status == 1) {
		return ErrLastAdmin
	}
	if _, err = g.DB().Model("account").Data(g.Map{
		"email":       strings.TrimSpace(email),
		"status":      status,
		"update_time": time.Now().Unix(),
	}).Where("account_id", accountId).Update(); err != nil {
		return err
	}
	return bindRoles(ctx, accountId, ids)
}

func containsId(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// ResetUserPassword sets a new password for an account.
func ResetUserPassword(ctx context.Context, accountId int64, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if _, err = g.DB().Model("account").Data(g.Map{
		"password":    string(hash),
		"update_time": time.Now().Unix(),
	}).Where("account_id", accountId).Update(); err != nil {
		return err
	}
	// Sign out every existing session of the account.
	if err = JWT().RevokeAccountSessions(ctx, accountId); err != nil {
		g.Log().Warning(ctx, "revoke sessions failed:", accountId, err)
	}
	return nil
}

// ChangeOwnPassword verifies the old password before setting a new one.
func ChangeOwnPassword(ctx context.Context, accountId int64, oldPassword, newPassword string) error {
	hashVal, err := g.DB().Model("account").Where("account_id", accountId).Value("password")
	if err != nil || hashVal == nil {
		return errors.New("Account not found")
	}
	if bcrypt.CompareHashAndPassword([]byte(hashVal.String()), []byte(oldPassword)) != nil {
		return errors.New("Current password is incorrect")
	}
	return ResetUserPassword(ctx, accountId, newPassword)
}

// DeleteUser removes an account.
func DeleteUser(ctx context.Context, actorId, accountId int64) error {
	if accountId == actorId {
		return ErrSelfAction
	}
	admins, err := activeAdminIds(ctx)
	if err != nil {
		return err
	}
	if !RemainsAdmin(admins, accountId, false) {
		return ErrLastAdmin
	}
	if _, err = g.DB().Model("account_role").Where("account_id", accountId).Delete(); err != nil {
		return err
	}
	if _, err = g.DB().Model("account").Where("account_id", accountId).Delete(); err != nil {
		return err
	}
	invalidateAccess(accountId)
	if err = deleteAccountApiKeys(ctx, accountId); err != nil {
		return err
	}
	if err = JWT().RevokeAccountSessions(ctx, accountId); err != nil {
		g.Log().Warning(ctx, "revoke sessions failed:", accountId, err)
	}
	return nil
}

// deleteAccountApiKeys removes the API keys of a deleted account.
func deleteAccountApiKeys(ctx context.Context, accountId int64) error {
	hashes, err := g.DB().Model("api_keys").Ctx(ctx).Where("account_id", accountId).Fields("key_hash").Array()
	if err != nil {
		return err
	}
	if _, err = g.DB().Model("api_keys").Ctx(ctx).Where("account_id", accountId).Delete(); err != nil {
		return err
	}
	for _, h := range hashes {
		public.RemoveCache(apiKeyCacheKey(h.String()))
	}
	return nil
}

// invalidateRoleHolders drops the cached access of every account with the role.
func invalidateRoleHolders(ctx context.Context, roleId int64) error {
	ids, err := g.DB().Model("account_role").Ctx(ctx).Where("role_id", roleId).Fields("account_id").Array()
	if err != nil {
		return err
	}
	for _, id := range ids {
		invalidateAccess(id.Int64())
	}
	return nil
}

// ListRoles returns all roles with their module grants and user counts.
func ListRoles(ctx context.Context) ([]RoleInfo, error) {
	var rows []roleRow
	if err := g.DB().Model("role").
		Fields("role_id, role_name, description, status, modules, read_only").
		OrderAsc("role_id").Scan(&rows); err != nil {
		return nil, err
	}
	out := make([]RoleInfo, 0, len(rows))
	for _, r := range rows {
		cnt, err := g.DB().Model("account_role").Where("role_id", r.RoleId).Count()
		if err != nil {
			return nil, err
		}
		info := RoleInfo{
			RoleId:      r.RoleId,
			RoleName:    r.RoleName,
			Description: r.Description,
			Modules:     ParseModules(r.Modules),
			ReadOnly:    r.ReadOnly == 1,
			Builtin:     r.RoleName == AdminRoleName,
			Users:       cnt,
		}
		if info.Builtin {
			info.Modules = append(append([]string{}, GrantableModules...), ModuleUsers)
		}
		out = append(out, info)
	}
	return out, nil
}

func roleData(description string, modules []string, readOnly bool) g.Map {
	ro := 0
	if readOnly {
		ro = 1
	}
	return g.Map{
		"description": strings.TrimSpace(description),
		"modules":     strings.Join(NormalizeModules(modules), ","),
		"read_only":   ro,
		"update_time": time.Now().Unix(),
	}
}

// CreateRole adds a module-based role.
func CreateRole(ctx context.Context, name, description string, modules []string, readOnly bool) error {
	name = strings.TrimSpace(name)
	if err := ValidateRoleName(name); err != nil {
		return err
	}
	if strings.EqualFold(name, AdminRoleName) {
		return ErrBuiltinRole
	}
	exists, err := g.DB().Model("role").Where("role_name", name).Count()
	if err != nil {
		return err
	}
	if exists > 0 {
		return fmt.Errorf("Role %s already exists", name)
	}
	data := roleData(description, modules, readOnly)
	data["role_name"] = name
	data["status"] = 1
	data["create_time"] = time.Now().Unix()
	_, err = g.DB().Model("role").Data(data).Insert()
	return err
}

// UpdateRole changes a role's description and grants.
func UpdateRole(ctx context.Context, roleId int64, description string, modules []string, readOnly bool) error {
	name, err := g.DB().Model("role").Where("role_id", roleId).Value("role_name")
	if err != nil {
		return err
	}
	if name == nil {
		return errors.New("Role not found")
	}
	if name.String() == AdminRoleName {
		return ErrBuiltinRole
	}
	if _, err = g.DB().Model("role").Data(roleData(description, modules, readOnly)).Where("role_id", roleId).Update(); err != nil {
		return err
	}
	// Apply the new grants at once instead of after the cache expires.
	return invalidateRoleHolders(ctx, roleId)
}

// DeleteRole removes an unused, non-builtin role.
func DeleteRole(ctx context.Context, roleId int64) error {
	name, err := g.DB().Model("role").Where("role_id", roleId).Value("role_name")
	if err != nil {
		return err
	}
	if name == nil {
		return nil
	}
	if name.String() == AdminRoleName {
		return ErrBuiltinRole
	}
	cnt, err := g.DB().Model("account_role").Where("role_id", roleId).Count()
	if err != nil {
		return err
	}
	if cnt > 0 {
		return ErrRoleInUse
	}
	_, err = g.DB().Model("role").Where("role_id", roleId).Delete()
	return err
}

// EnsureDefaultRoles adds the access columns and the marketer/viewer roles.
func EnsureDefaultRoles(ctx context.Context) {
	for _, sql := range []string{
		`ALTER TABLE role ADD COLUMN IF NOT EXISTS modules TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE role ADD COLUMN IF NOT EXISTS read_only INT NOT NULL DEFAULT 0`,
	} {
		if _, err := g.DB().Exec(ctx, sql); err != nil {
			g.Log().Warning(ctx, "role migration failed:", err)
			return
		}
	}
	defaults := []struct {
		name, desc string
		modules    []string
		readOnly   bool
	}{
		{"marketer", "Campaigns, templates, contacts and reports",
			[]string{ModuleOverview, ModuleMarketing, ModuleContacts, ModuleReports, ModuleAutomation}, false},
		{"viewer", "Read-only access to every page", []string{AllModules}, true},
	}
	for _, d := range defaults {
		cnt, err := g.DB().Model("role").Where("role_name", d.name).Count()
		if err != nil || cnt > 0 {
			continue
		}
		if err := CreateRole(ctx, d.name, d.desc, d.modules, d.readOnly); err != nil {
			g.Log().Warning(ctx, "create default role failed:", d.name, err)
		}
	}
}
