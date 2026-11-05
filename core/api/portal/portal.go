// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package portal

import (
	"context"

	"billionmail-core/api/portal/v1"
)

type IPortalV1 interface {
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error)
	Password(ctx context.Context, req *v1.PasswordReq) (res *v1.PasswordRes, err error)
	GetAutoReply(ctx context.Context, req *v1.GetAutoReplyReq) (res *v1.GetAutoReplyRes, err error)
	SetAutoReply(ctx context.Context, req *v1.SetAutoReplyReq) (res *v1.SetAutoReplyRes, err error)
	GetForward(ctx context.Context, req *v1.GetForwardReq) (res *v1.GetForwardRes, err error)
	SetForward(ctx context.Context, req *v1.SetForwardReq) (res *v1.SetForwardRes, err error)
}
