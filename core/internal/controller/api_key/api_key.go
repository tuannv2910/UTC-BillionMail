package api_key

import (
	"context"
	"fmt"

	"billionmail-core/api/api_key"
	v1 "billionmail-core/api/api_key/v1"
	"billionmail-core/internal/consts"
	"billionmail-core/internal/service/public"
	"billionmail-core/internal/service/rbac"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type ControllerV1 struct{}

func NewV1() api_key.IApiKeyV1 {
	return &ControllerV1{}
}

type result interface {
	SetSuccess(msg string)
	SetError(err error)
}

func reply(ctx context.Context, res result, err error, okMsg string) {
	if err != nil {
		res.SetError(gerror.New(public.LangCtx(ctx, err.Error())))
		return
	}
	res.SetSuccess(public.LangCtx(ctx, okMsg))
}

func audit(ctx context.Context, msg string) {
	_ = public.WriteLog(ctx, public.LogParams{Type: consts.LOGTYPE.ApiKey, Log: msg})
}

// actor returns the signed-in account and whether it is an admin (admins
// manage the keys of every account).
func actor(ctx context.Context) (int64, bool) {
	id := rbac.CurrentAccountId(ctx)
	_, roles, err := rbac.AccessForAccount(ctx, id)
	return id, err == nil && rbac.IsAdmin(roles)
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error) {
	res = &v1.ListRes{}
	id, admin := actor(ctx)
	res.Data, err = rbac.ListApiKeys(ctx, id, admin)
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
	res = &v1.CreateRes{}
	id, _ := actor(ctx)
	key, err := rbac.CreateApiKey(ctx, id, req.Name, req.RateLimit, req.ExpiresAt)
	if err == nil {
		res.Data = g.Map{"key": key}
		audit(ctx, fmt.Sprintf("Created API key %q", req.Name))
	}
	reply(ctx, res, err, "API key created. Copy it now, it will not be shown again")
	return res, nil
}

func (c *ControllerV1) Status(ctx context.Context, req *v1.StatusReq) (res *v1.StatusRes, err error) {
	res = &v1.StatusRes{}
	id, admin := actor(ctx)
	err = rbac.SetApiKeyActive(ctx, req.Id, id, admin, req.Active == 1)
	if err == nil {
		audit(ctx, fmt.Sprintf("Set API key id %d active=%d", req.Id, req.Active))
	}
	reply(ctx, res, err, "Saved successfully")
	return res, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	res = &v1.DeleteRes{}
	id, admin := actor(ctx)
	err = rbac.DeleteApiKey(ctx, req.Id, id, admin)
	if err == nil {
		audit(ctx, fmt.Sprintf("Revoked API key id %d", req.Id))
	}
	reply(ctx, res, err, "Deleted successfully")
	return res, nil
}
