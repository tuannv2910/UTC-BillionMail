// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package webhook

import (
	"context"

	"billionmail-core/api/webhook/v1"
)

type IWebhookV1 interface {
	List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error)
	Save(ctx context.Context, req *v1.SaveReq) (res *v1.SaveRes, err error)
	Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error)
	Test(ctx context.Context, req *v1.TestReq) (res *v1.TestRes, err error)
	Deliveries(ctx context.Context, req *v1.DeliveriesReq) (res *v1.DeliveriesRes, err error)
	Retry(ctx context.Context, req *v1.RetryReq) (res *v1.RetryRes, err error)
}
