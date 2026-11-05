package portal

import (
	"context"

	"billionmail-core/api/portal"
	v1 "billionmail-core/api/portal/v1"
	"billionmail-core/internal/consts"
	"billionmail-core/internal/service/mailbox_portal"
	"billionmail-core/internal/service/public"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type ControllerV1 struct{}

func NewV1() portal.IPortalV1 {
	return &ControllerV1{}
}

type result interface {
	SetSuccess(msg string)
	SetError(err error)
}

// mailbox returns the signed-in mailbox, or sets a 401 on res.
func mailbox(ctx context.Context, res result, code *int) (string, bool) {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		res.SetError(mailbox_portal.ErrInvalidToken)
		return "", false
	}
	email, err := mailbox_portal.Session(ctx, r.Header.Get("X-Portal-Token"))
	if err != nil {
		*code = 401
		res.SetError(gerror.New(public.LangCtx(ctx, err.Error())))
		return "", false
	}
	return email, true
}

func reply(ctx context.Context, res result, err error, okMsg string) {
	if err != nil {
		res.SetError(gerror.New(public.LangCtx(ctx, err.Error())))
		return
	}
	res.SetSuccess(public.LangCtx(ctx, okMsg))
}

func audit(ctx context.Context, email, action string) {
	_ = public.WriteLog(ctx, public.LogParams{
		Type: consts.LOGTYPE.MailboxPortal,
		Log:  email + ": " + action,
	})
}

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	res = &v1.LoginRes{}
	ip := ""
	if r := g.RequestFromCtx(ctx); r != nil {
		ip = r.GetClientIp()
	}
	token, ttl, err := mailbox_portal.Login(ctx, req.Email, req.Password, ip)
	if err != nil {
		reply(ctx, res, err, "")
		return res, nil
	}
	res.Data.Token = token
	res.Data.TTL = ttl
	res.Data.Email = req.Email
	audit(ctx, req.Email, "signed in to the mailbox portal")
	res.SetSuccess(public.LangCtx(ctx, "Login successful"))
	return res, nil
}

func (c *ControllerV1) Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error) {
	res = &v1.InfoRes{}
	email, ok := mailbox(ctx, res, &res.Code)
	if !ok {
		return res, nil
	}
	res.Data, err = mailbox_portal.GetInfo(ctx, email)
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Password(ctx context.Context, req *v1.PasswordReq) (res *v1.PasswordRes, err error) {
	res = &v1.PasswordRes{}
	email, ok := mailbox(ctx, res, &res.Code)
	if !ok {
		return res, nil
	}
	res.Data.Token, res.Data.TTL, err = mailbox_portal.ChangePassword(ctx, email, req.OldPassword, req.NewPassword)
	if err == nil {
		audit(ctx, email, "changed the mailbox password")
	}
	reply(ctx, res, err, "Password changed successfully")
	return res, nil
}

func (c *ControllerV1) GetAutoReply(ctx context.Context, req *v1.GetAutoReplyReq) (res *v1.GetAutoReplyRes, err error) {
	res = &v1.GetAutoReplyRes{}
	email, ok := mailbox(ctx, res, &res.Code)
	if !ok {
		return res, nil
	}
	res.Data, err = mailbox_portal.GetAutoReply(ctx, email)
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) SetAutoReply(ctx context.Context, req *v1.SetAutoReplyReq) (res *v1.SetAutoReplyRes, err error) {
	res = &v1.SetAutoReplyRes{}
	email, ok := mailbox(ctx, res, &res.Code)
	if !ok {
		return res, nil
	}
	err = mailbox_portal.SetAutoReply(ctx, email, req.AutoReply)
	if err == nil {
		audit(ctx, email, "updated the automatic reply")
	}
	reply(ctx, res, err, "Saved successfully")
	return res, nil
}

func (c *ControllerV1) GetForward(ctx context.Context, req *v1.GetForwardReq) (res *v1.GetForwardRes, err error) {
	res = &v1.GetForwardRes{}
	email, ok := mailbox(ctx, res, &res.Code)
	if !ok {
		return res, nil
	}
	res.Data, err = mailbox_portal.GetForward(ctx, email)
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) SetForward(ctx context.Context, req *v1.SetForwardReq) (res *v1.SetForwardRes, err error) {
	res = &v1.SetForwardRes{}
	email, ok := mailbox(ctx, res, &res.Code)
	if !ok {
		return res, nil
	}
	err = mailbox_portal.SetForward(ctx, email, req.Forward)
	if err == nil {
		audit(ctx, email, "updated mail forwarding")
	}
	reply(ctx, res, err, "Saved successfully")
	return res, nil
}
