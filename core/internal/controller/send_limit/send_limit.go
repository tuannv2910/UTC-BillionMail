package send_limit

import (
	"context"
	"fmt"

	"billionmail-core/api/send_limit"
	v1 "billionmail-core/api/send_limit/v1"
	"billionmail-core/internal/consts"
	"billionmail-core/internal/service/public"
	svc "billionmail-core/internal/service/send_limit"

	"github.com/gogf/gf/v2/errors/gerror"
)

type ControllerV1 struct{}

func NewV1() send_limit.ISendLimitV1 {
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

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error) {
	res = &v1.ListRes{}
	res.Data, err = svc.List(ctx)
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Save(ctx context.Context, req *v1.SaveReq) (res *v1.SaveRes, err error) {
	res = &v1.SaveRes{}
	err = svc.Save(ctx, svc.Limit{Domain: req.Domain, HourlyLimit: req.HourlyLimit, DailyLimit: req.DailyLimit})
	if err == nil {
		_ = public.WriteLog(ctx, public.LogParams{
			Type: consts.LOGTYPE.Domain,
			Log:  fmt.Sprintf("Set send limit of %s: %d/hour, %d/day", req.Domain, req.HourlyLimit, req.DailyLimit),
		})
	}
	reply(ctx, res, err, "Saved successfully")
	return res, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	res = &v1.DeleteRes{}
	err = svc.Delete(ctx, req.Domain)
	if err == nil {
		_ = public.WriteLog(ctx, public.LogParams{Type: consts.LOGTYPE.Domain, Log: "Removed send limit of " + req.Domain})
	}
	reply(ctx, res, err, "Deleted successfully")
	return res, nil
}
