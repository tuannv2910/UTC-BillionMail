// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package automation

import (
	"context"

	"billionmail-core/api/automation/v1"
)

type IAutomationV1 interface {
	List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error)
	Get(ctx context.Context, req *v1.GetReq) (res *v1.GetRes, err error)
	Save(ctx context.Context, req *v1.SaveReq) (res *v1.SaveRes, err error)
	Status(ctx context.Context, req *v1.StatusReq) (res *v1.StatusRes, err error)
	Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error)
	Enroll(ctx context.Context, req *v1.EnrollReq) (res *v1.EnrollRes, err error)
	Runs(ctx context.Context, req *v1.RunsReq) (res *v1.RunsRes, err error)
}
