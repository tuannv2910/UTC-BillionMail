package webhook

import (
	"context"
	"fmt"

	"billionmail-core/api/webhook"
	v1 "billionmail-core/api/webhook/v1"
	"billionmail-core/internal/consts"
	"billionmail-core/internal/service/public"
	svc "billionmail-core/internal/service/webhook"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type ControllerV1 struct{}

func NewV1() webhook.IWebhookV1 {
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
	_ = public.WriteLog(ctx, public.LogParams{Type: consts.LOGTYPE.Automation, Log: msg})
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error) {
	res = &v1.ListRes{}
	list, err := svc.ListEndpoints(ctx)
	if err == nil {
		res.Data = g.Map{"list": list, "events": svc.Events}
	}
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Save(ctx context.Context, req *v1.SaveReq) (res *v1.SaveRes, err error) {
	res = &v1.SaveRes{}
	id, err := svc.SaveEndpoint(ctx, svc.Endpoint{
		Id: req.Id, Name: req.Name, Url: req.Url, Secret: req.Secret, Events: req.Events, Active: req.Active,
	})
	if err == nil {
		res.Data = g.Map{"id": id}
		audit(ctx, fmt.Sprintf("Saved webhook %q (id %d)", req.Name, id))
	}
	reply(ctx, res, err, "Saved successfully")
	return res, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	res = &v1.DeleteRes{}
	err = svc.DeleteEndpoint(ctx, req.Id)
	if err == nil {
		audit(ctx, fmt.Sprintf("Deleted webhook id %d", req.Id))
	}
	reply(ctx, res, err, "Deleted successfully")
	return res, nil
}

func (c *ControllerV1) Test(ctx context.Context, req *v1.TestReq) (res *v1.TestRes, err error) {
	res = &v1.TestRes{}
	status, err := svc.TestEndpoint(ctx, req.Id)
	res.Data = g.Map{"status": status}
	reply(ctx, res, err, "Test event delivered")
	return res, nil
}

func (c *ControllerV1) Deliveries(ctx context.Context, req *v1.DeliveriesReq) (res *v1.DeliveriesRes, err error) {
	res = &v1.DeliveriesRes{}
	list, total, err := svc.ListDeliveries(ctx, req.EndpointId, req.Status, req.Page, req.PageSize)
	if err == nil {
		res.Data = g.Map{"total": total, "list": list}
	}
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Retry(ctx context.Context, req *v1.RetryReq) (res *v1.RetryRes, err error) {
	res = &v1.RetryRes{}
	reply(ctx, res, svc.RetryDelivery(ctx, req.Id), "ok")
	return res, nil
}
