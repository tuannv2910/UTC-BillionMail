package report

import (
	"context"
	"fmt"
	"time"

	"billionmail-core/api/report"
	v1 "billionmail-core/api/report/v1"
	reportsvc "billionmail-core/internal/service/report"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type ControllerV1 struct{}

func NewV1() report.IReportV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) RecipientList(ctx context.Context, req *v1.RecipientListReq) (res *v1.RecipientListRes, err error) {
	res = &v1.RecipientListRes{}
	f := req.RecipientFilter.ToFilter(req.Page, req.PageSize)
	list, total, err := reportsvc.List(ctx, f)
	if err != nil {
		g.Log().Error(ctx, "report list failed:", err)
		res.SetError(gerror.New("Failed to load the report"))
		return res, nil
	}
	summary, err := reportsvc.Summarize(ctx, f)
	if err != nil {
		g.Log().Error(ctx, "report summary failed:", err)
	}
	res.Data.Total = total
	res.Data.List = list
	res.Data.Summary = summary
	res.SetSuccess("ok")
	return res, nil
}

func (c *ControllerV1) RecipientExport(ctx context.Context, req *v1.RecipientExportReq) (res *v1.RecipientExportRes, err error) {
	content, err := reportsvc.ExportCSV(ctx, req.RecipientFilter.ToFilter(1, reportsvc.ExportLimit))
	if err != nil {
		g.Log().Error(ctx, "report export failed:", err)
		return nil, gerror.New("Failed to export the report")
	}
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return nil, gerror.New("Unable to obtain the request context")
	}
	fileName := fmt.Sprintf("recipients-%s.csv", time.Now().Format("20060102-150405"))
	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+fileName)
	// UTF-8 BOM so spreadsheet apps open Vietnamese text correctly.
	r.Response.Write(append([]byte{0xEF, 0xBB, 0xBF}, content...))
	return
}
