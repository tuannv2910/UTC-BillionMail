package automation

import (
	"context"
	"fmt"

	"billionmail-core/api/automation"
	v1 "billionmail-core/api/automation/v1"
	"billionmail-core/internal/consts"
	svc "billionmail-core/internal/service/automation"
	"billionmail-core/internal/service/public"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type ControllerV1 struct{}

func NewV1() automation.IAutomationV1 {
	return &ControllerV1{}
}

type result interface {
	SetSuccess(msg string)
	SetError(err error)
}

func reply(ctx context.Context, res result, err error, okMsg string) {
	if err != nil {
		g.Log().Warning(ctx, "automation:", err)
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
	res.Data, err = svc.ListFlows(ctx)
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Get(ctx context.Context, req *v1.GetReq) (res *v1.GetRes, err error) {
	res = &v1.GetRes{}
	res.Data, err = svc.GetFlow(ctx, req.Id)
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Save(ctx context.Context, req *v1.SaveReq) (res *v1.SaveRes, err error) {
	res = &v1.SaveRes{}
	id, err := svc.SaveFlow(ctx, svc.Flow{
		Id: req.Id, Name: req.Name, TriggerType: req.TriggerType, TriggerGroupId: req.TriggerGroupId,
		TriggerTagId: req.TriggerTagId, TriggerTaskId: req.TriggerTaskId, Steps: req.Steps,
	})
	if err == nil {
		res.Data = g.Map{"id": id}
		audit(ctx, fmt.Sprintf("Saved automation flow %q (id %d)", req.Name, id))
	}
	reply(ctx, res, err, "Saved successfully")
	return res, nil
}

func (c *ControllerV1) Status(ctx context.Context, req *v1.StatusReq) (res *v1.StatusRes, err error) {
	res = &v1.StatusRes{}
	err = svc.SetFlowStatus(ctx, req.Id, req.Status)
	if err == nil {
		action := "Paused"
		if req.Status == svc.FlowActive {
			action = "Activated"
		}
		audit(ctx, fmt.Sprintf("%s automation flow id %d", action, req.Id))
	}
	reply(ctx, res, err, "Saved successfully")
	return res, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	res = &v1.DeleteRes{}
	err = svc.DeleteFlow(ctx, req.Id)
	if err == nil {
		audit(ctx, fmt.Sprintf("Deleted automation flow id %d", req.Id))
	}
	reply(ctx, res, err, "Deleted successfully")
	return res, nil
}

func (c *ControllerV1) Enroll(ctx context.Context, req *v1.EnrollReq) (res *v1.EnrollRes, err error) {
	res = &v1.EnrollRes{}
	n, err := svc.EnrollExisting(ctx, req.Id)
	if err == nil {
		res.Data = g.Map{"added": n}
		audit(ctx, fmt.Sprintf("Added %d existing contacts to automation flow id %d", n, req.Id))
	}
	reply(ctx, res, err, "ok")
	return res, nil
}

func (c *ControllerV1) Runs(ctx context.Context, req *v1.RunsReq) (res *v1.RunsRes, err error) {
	res = &v1.RunsRes{}
	list, total, err := svc.ListRuns(ctx, req.FlowId, req.Status, req.Keyword, req.Page, req.PageSize)
	if err == nil {
		res.Data = g.Map{"total": total, "list": list}
	}
	reply(ctx, res, err, "ok")
	return res, nil
}
