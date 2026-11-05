package v1

import (
	"billionmail-core/utility/types/api_v1"

	"github.com/gogf/gf/v2/frame/g"
)

type ListReq struct {
	g.Meta        `path:"/webhook/list" method:"get" tags:"Webhook" summary:"List webhook endpoints and the available events"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
}

type ListRes struct {
	api_v1.StandardRes
}

type SaveReq struct {
	g.Meta        `path:"/webhook/save" method:"post" tags:"Webhook" summary:"Create (id = 0) or update a webhook endpoint"`
	Authorization string   `json:"authorization" dc:"Authorization" in:"header"`
	Id            int      `json:"id"`
	Name          string   `json:"name" v:"required"`
	Url           string   `json:"url" v:"required"`
	Secret        string   `json:"secret" dc:"Signing secret; empty keeps the current one (generated on create)"`
	Events        []string `json:"events" dc:"Subscribed events; empty = all"`
	Active        int      `json:"active" d:"1" v:"in:0,1"`
}

type SaveRes struct {
	api_v1.StandardRes
}

type DeleteReq struct {
	g.Meta        `path:"/webhook/delete" method:"post" tags:"Webhook" summary:"Delete a webhook endpoint"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int    `json:"id" v:"required|min:1"`
}

type DeleteRes struct {
	api_v1.StandardRes
}

type TestReq struct {
	g.Meta        `path:"/webhook/test" method:"post" tags:"Webhook" summary:"Send a test event now"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int    `json:"id" v:"required|min:1"`
}

type TestRes struct {
	api_v1.StandardRes
}

type DeliveriesReq struct {
	g.Meta        `path:"/webhook/deliveries" method:"get" tags:"Webhook" summary:"Recent deliveries of an endpoint"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	EndpointId    int    `json:"endpoint_id" v:"required|min:1"`
	Status        string `json:"status" v:"in:,pending,sent,failed"`
	Page          int    `json:"page" d:"1"`
	PageSize      int    `json:"page_size" d:"20"`
}

type DeliveriesRes struct {
	api_v1.StandardRes
}

type RetryReq struct {
	g.Meta        `path:"/webhook/retry" method:"post" tags:"Webhook" summary:"Queue a delivery again"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int64  `json:"id" v:"required|min:1"`
}

type RetryRes struct {
	api_v1.StandardRes
}
