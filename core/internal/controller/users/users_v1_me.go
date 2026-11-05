package users

import (
	"context"

	v1 "billionmail-core/api/users/v1"
	"billionmail-core/internal/service/rbac"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Me(ctx context.Context, req *v1.MeReq) (res *v1.MeRes, err error) {
	res = &v1.MeRes{}
	accountId := rbac.CurrentAccountId(ctx)
	row, err := g.DB().Model("account").Where("account_id", accountId).Fields("username, email").One()
	if err != nil || row.IsEmpty() {
		res.SetError(gerror.New("Account not found"))
		return res, nil
	}
	_, roles, err := rbac.AccessForAccount(ctx, accountId)
	if err != nil {
		res.SetError(err)
		return res, nil
	}
	res.Data.AccountId = accountId
	res.Data.Username = row["username"].String()
	res.Data.Email = row["email"].String()
	res.Data.IsAdmin = rbac.IsAdmin(roles)
	res.Data.Modules, res.Data.ReadOnly = rbac.EffectiveModules(roles)
	if res.Data.Modules == nil {
		res.Data.Modules = []string{}
	}
	res.Data.Roles = []string{}
	for _, r := range roles {
		res.Data.Roles = append(res.Data.Roles, r.Name)
	}
	res.SetSuccess("ok")
	return res, nil
}

func (c *ControllerV1) ChangePassword(ctx context.Context, req *v1.ChangePasswordReq) (res *v1.ChangePasswordRes, err error) {
	res = &v1.ChangePasswordRes{}
	accountId := rbac.CurrentAccountId(ctx)
	finish(ctx, res, rbac.ChangeOwnPassword(ctx, accountId, req.OldPassword, req.NewPassword),
		"Password changed successfully", "Changed own password (account %d)", accountId)
	return res, nil
}
