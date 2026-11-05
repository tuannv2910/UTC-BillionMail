package v1

import (
	"billionmail-core/utility/types/api_v1"

	"github.com/gogf/gf/v2/frame/g"
)

type ListReq struct {
	g.Meta        `path:"/send_limit/list" method:"get" tags:"Send limits" summary:"Per-domain sending limits with current usage"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
}

type ListRes struct {
	api_v1.StandardRes
}

type SaveReq struct {
	g.Meta        `path:"/send_limit/save" method:"post" tags:"Send limits" summary:"Set the hourly/daily limit of a sending domain (0 = unlimited)"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Domain        string `json:"domain" v:"required"`
	HourlyLimit   int    `json:"hourly_limit" v:"min:0"`
	DailyLimit    int    `json:"daily_limit" v:"min:0"`
}

type SaveRes struct {
	api_v1.StandardRes
}

type DeleteReq struct {
	g.Meta        `path:"/send_limit/delete" method:"post" tags:"Send limits" summary:"Remove the limit of a domain"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Domain        string `json:"domain" v:"required"`
}

type DeleteRes struct {
	api_v1.StandardRes
}
