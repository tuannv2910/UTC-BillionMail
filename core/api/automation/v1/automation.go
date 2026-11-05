package v1

import (
	"billionmail-core/internal/service/automation"
	"billionmail-core/utility/types/api_v1"

	"github.com/gogf/gf/v2/frame/g"
)

type ListReq struct {
	g.Meta        `path:"/automation/list" method:"get" tags:"Automation" summary:"List automation flows with statistics"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
}

type ListRes struct {
	api_v1.StandardRes
}

type GetReq struct {
	g.Meta        `path:"/automation/get" method:"get" tags:"Automation" summary:"Get one automation flow"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int    `json:"id" v:"required|min:1"`
}

type GetRes struct {
	api_v1.StandardRes
}

type SaveReq struct {
	g.Meta         `path:"/automation/save" method:"post" tags:"Automation" summary:"Create (id = 0) or update an automation flow"`
	Authorization  string            `json:"authorization" dc:"Authorization" in:"header"`
	Id             int               `json:"id"`
	Name           string            `json:"name" v:"required"`
	TriggerType    string            `json:"trigger_type" v:"required|in:contact_added,tag_added,opened,clicked"`
	TriggerGroupId int               `json:"trigger_group_id"`
	TriggerTagId   int               `json:"trigger_tag_id"`
	TriggerTaskId  int               `json:"trigger_task_id"`
	Steps          []automation.Step `json:"steps" v:"required"`
}

type SaveRes struct {
	api_v1.StandardRes
}

type StatusReq struct {
	g.Meta        `path:"/automation/status" method:"post" tags:"Automation" summary:"Activate (1) or pause (0) a flow"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int    `json:"id" v:"required|min:1"`
	Status        int    `json:"status" v:"in:0,1"`
}

type StatusRes struct {
	api_v1.StandardRes
}

type DeleteReq struct {
	g.Meta        `path:"/automation/delete" method:"post" tags:"Automation" summary:"Delete a flow and its contacts"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int    `json:"id" v:"required|min:1"`
}

type DeleteRes struct {
	api_v1.StandardRes
}

type EnrollReq struct {
	g.Meta        `path:"/automation/enroll_existing" method:"post" tags:"Automation" summary:"Add the current members of the trigger group or tag"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Id            int    `json:"id" v:"required|min:1"`
}

type EnrollRes struct {
	api_v1.StandardRes
}

type RunsReq struct {
	g.Meta        `path:"/automation/runs" method:"get" tags:"Automation" summary:"Contacts in a flow and their progress"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	FlowId        int    `json:"flow_id" v:"required|min:1"`
	Status        string `json:"status" v:"in:,waiting,done,stopped,failed"`
	Keyword       string `json:"keyword"`
	Page          int    `json:"page" d:"1"`
	PageSize      int    `json:"page_size" d:"20"`
}

type RunsRes struct {
	api_v1.StandardRes
}
