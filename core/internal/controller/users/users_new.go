package users

import (
	"billionmail-core/api/users"
	"billionmail-core/internal/consts"
	"billionmail-core/internal/service/public"
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
)

type ControllerV1 struct{}

func NewV1() users.IUsersV1 {
	return &ControllerV1{}
}

type result interface {
	SetSuccess(msg string)
	SetError(err error)
}

// finish sets the response from err and writes an operation log on success.
func finish(ctx context.Context, res result, err error, okMsg string, log string, args ...interface{}) {
	if err != nil {
		res.SetError(gerror.New(public.LangCtx(ctx, err.Error())))
		return
	}
	if log != "" {
		_ = public.WriteLog(ctx, public.LogParams{
			Type: consts.LOGTYPE.Users,
			Log:  fmt.Sprintf(log, args...),
		})
	}
	res.SetSuccess(public.LangCtx(ctx, okMsg))
}
