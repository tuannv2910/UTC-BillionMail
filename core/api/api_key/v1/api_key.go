package v1

import (
	"billionmail-core/utility/types/api_v1"

	"github.com/gogf/gf/v2/frame/g"
)

// API keys authenticate scripts with "X-API-Key: bm_..." (or
// "Authorization: Bearer bm_...") and act with the roles of their account.

type ListReq struct {
	g.Meta        `path:"/api_key/list" method:"get" tags:"API keys" summary:"List API keys (admins see the keys of every account)"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
}

type ListRes struct {
	api_v1.StandardRes
}

type CreateReq struct {
	g.Meta        `path:"/api_key/create" method:"post" tags:"API keys" summary:"Create an API key; the key is returned only once"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Name          string `json:"name" v:"required"`
	RateLimit     int    `json:"rate_limit" d:"60" dc:"Requests per minute"`
	ExpiresAt     int64  `json:"expires_at" dc:"Unix time, 0 = never"`
}

type CreateRes struct {
	api_v1.StandardRes
}

type StatusReq struct {
	g.Meta        `path:"/api_key/status" method:"post" tags:"API keys" summary:"Enable (1) or disable (0) an API key"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int64  `json:"id" v:"required|min:1"`
	Active        int    `json:"active" v:"in:0,1"`
}

type StatusRes struct {
	api_v1.StandardRes
}

type DeleteReq struct {
	g.Meta        `path:"/api_key/delete" method:"post" tags:"API keys" summary:"Revoke an API key"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int64  `json:"id" v:"required|min:1"`
}

type DeleteRes struct {
	api_v1.StandardRes
}
