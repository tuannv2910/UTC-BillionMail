package v1

import (
	"billionmail-core/internal/service/report"
	"billionmail-core/utility/types/api_v1"

	"github.com/gogf/gf/v2/frame/g"
)

// RecipientFilter is shared by the report endpoints.
type RecipientFilter struct {
	TaskId    int    `json:"task_id" dc:"Campaign (task) ID, 0 for all"`
	Domain    string `json:"domain" dc:"Sender domain"`
	Status    string `json:"status" v:"in:,sent,bounced,deferred,opened,not_opened,clicked,complained" dc:"Outcome filter"`
	Keyword   string `json:"keyword" dc:"Recipient contains"`
	StartTime int64  `json:"start_time" dc:"Unix seconds, default 7 days ago"`
	EndTime   int64  `json:"end_time" dc:"Unix seconds, default now"`
}

func (f RecipientFilter) ToFilter(page, pageSize int) report.Filter {
	return report.Filter{
		TaskId: f.TaskId, Domain: f.Domain, Status: f.Status, Keyword: f.Keyword,
		Start: f.StartTime, End: f.EndTime, Page: page, PageSize: pageSize,
	}
}

type RecipientListReq struct {
	g.Meta        `path:"/report/recipients" method:"get" tags:"Report" summary:"Per-recipient delivery report"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	RecipientFilter
	Page     int `json:"page" d:"1"`
	PageSize int `json:"page_size" d:"20"`
}

type RecipientListRes struct {
	api_v1.StandardRes
	Data struct {
		Total   int            `json:"total"`
		List    []report.Row   `json:"list"`
		Summary report.Summary `json:"summary"`
	} `json:"data"`
}

type RecipientExportReq struct {
	g.Meta        `path:"/report/recipients_export" method:"get" tags:"Report" summary:"Export the per-recipient report as CSV"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	RecipientFilter
}

type RecipientExportRes struct {
	api_v1.StandardRes
}
