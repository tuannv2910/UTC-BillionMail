// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package report

import (
	"context"

	"billionmail-core/api/report/v1"
)

type IReportV1 interface {
	RecipientList(ctx context.Context, req *v1.RecipientListReq) (res *v1.RecipientListRes, err error)
	RecipientExport(ctx context.Context, req *v1.RecipientExportReq) (res *v1.RecipientExportRes, err error)
}
