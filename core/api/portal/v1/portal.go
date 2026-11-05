package v1

import (
	"billionmail-core/internal/service/mailbox_portal"
	"billionmail-core/utility/types/api_v1"

	"github.com/gogf/gf/v2/frame/g"
)

// Mailbox self-service endpoints. Authenticated with the X-Portal-Token header
// returned by /portal/login, never with an admin token.

type LoginReq struct {
	g.Meta   `path:"/portal/login" method:"post" tags:"Mailbox portal" summary:"Sign in with a mailbox address"`
	Email    string `json:"email" v:"required|email" dc:"Mailbox address"`
	Password string `json:"password" v:"required" dc:"Mailbox password"`
}

type LoginRes struct {
	api_v1.StandardRes
	Data struct {
		Token string `json:"token"`
		TTL   int64  `json:"ttl"`
		Email string `json:"email"`
	} `json:"data"`
}

type InfoReq struct {
	g.Meta `path:"/portal/info" method:"get" tags:"Mailbox portal" summary:"Mailbox profile"`
}

type InfoRes struct {
	api_v1.StandardRes
	Data *mailbox_portal.Info `json:"data"`
}

type PasswordReq struct {
	g.Meta      `path:"/portal/password" method:"post" tags:"Mailbox portal" summary:"Change mailbox password"`
	OldPassword string `json:"old_password" v:"required"`
	NewPassword string `json:"new_password" v:"required"`
}

type PasswordRes struct {
	api_v1.StandardRes
	Data struct {
		Token string `json:"token" dc:"New session token; older sessions are signed out"`
		TTL   int64  `json:"ttl"`
	} `json:"data"`
}

type GetAutoReplyReq struct {
	g.Meta `path:"/portal/autoreply" method:"get" tags:"Mailbox portal" summary:"Out-of-office settings"`
}

type GetAutoReplyRes struct {
	api_v1.StandardRes
	Data mailbox_portal.AutoReply `json:"data"`
}

type SetAutoReplyReq struct {
	g.Meta `path:"/portal/autoreply" method:"post" tags:"Mailbox portal" summary:"Save out-of-office settings"`
	mailbox_portal.AutoReply
}

type SetAutoReplyRes struct {
	api_v1.StandardRes
}

type GetForwardReq struct {
	g.Meta `path:"/portal/forward" method:"get" tags:"Mailbox portal" summary:"Forwarding settings"`
}

type GetForwardRes struct {
	api_v1.StandardRes
	Data mailbox_portal.Forward `json:"data"`
}

type SetForwardReq struct {
	g.Meta `path:"/portal/forward" method:"post" tags:"Mailbox portal" summary:"Save forwarding settings"`
	mailbox_portal.Forward
}

type SetForwardRes struct {
	api_v1.StandardRes
}
