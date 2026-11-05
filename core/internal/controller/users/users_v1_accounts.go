package users

import (
	"context"

	v1 "billionmail-core/api/users/v1"
	"billionmail-core/internal/service/rbac"
)

func (c *ControllerV1) UserList(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	res = &v1.UserListRes{}
	list, total, err := rbac.ListUsers(ctx, req.Keyword, req.Page, req.PageSize)
	if err != nil {
		res.SetError(err)
		return res, nil
	}
	res.Data.Total = total
	res.Data.List = list
	res.SetSuccess("ok")
	return res, nil
}

func (c *ControllerV1) UserCreate(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error) {
	res = &v1.UserCreateRes{}
	finish(ctx, res, rbac.CreateUser(ctx, req.Username, req.Email, req.Password, req.RoleIds),
		"Account created successfully", "Created account %s", req.Username)
	return res, nil
}

func (c *ControllerV1) UserUpdate(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error) {
	res = &v1.UserUpdateRes{}
	actor := rbac.CurrentAccountId(ctx)
	finish(ctx, res, rbac.UpdateUser(ctx, actor, req.AccountId, req.Email, req.Status, req.RoleIds),
		"Account updated successfully", "Updated account %d (status %d, roles %v)", req.AccountId, req.Status, req.RoleIds)
	return res, nil
}

func (c *ControllerV1) UserResetPassword(ctx context.Context, req *v1.UserResetPasswordReq) (res *v1.UserResetPasswordRes, err error) {
	res = &v1.UserResetPasswordRes{}
	finish(ctx, res, rbac.ResetUserPassword(ctx, req.AccountId, req.Password),
		"Password changed successfully", "Reset password of account %d", req.AccountId)
	return res, nil
}

func (c *ControllerV1) UserDelete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error) {
	res = &v1.UserDeleteRes{}
	actor := rbac.CurrentAccountId(ctx)
	finish(ctx, res, rbac.DeleteUser(ctx, actor, req.AccountId),
		"Account deleted successfully", "Deleted account %d", req.AccountId)
	return res, nil
}

func (c *ControllerV1) RoleList(ctx context.Context, req *v1.RoleListReq) (res *v1.RoleListRes, err error) {
	res = &v1.RoleListRes{}
	list, err := rbac.ListRoles(ctx)
	if err != nil {
		res.SetError(err)
		return res, nil
	}
	res.Data.List = list
	res.Data.Modules = rbac.GrantableModules
	res.SetSuccess("ok")
	return res, nil
}

func (c *ControllerV1) RoleCreate(ctx context.Context, req *v1.RoleCreateReq) (res *v1.RoleCreateRes, err error) {
	res = &v1.RoleCreateRes{}
	finish(ctx, res, rbac.CreateRole(ctx, req.RoleName, req.Description, req.Modules, req.ReadOnly),
		"Role created successfully", "Created role %s (modules %v, read-only %v)", req.RoleName, req.Modules, req.ReadOnly)
	return res, nil
}

func (c *ControllerV1) RoleUpdate(ctx context.Context, req *v1.RoleUpdateReq) (res *v1.RoleUpdateRes, err error) {
	res = &v1.RoleUpdateRes{}
	finish(ctx, res, rbac.UpdateRole(ctx, req.RoleId, req.Description, req.Modules, req.ReadOnly),
		"Role updated successfully", "Updated role %d (modules %v, read-only %v)", req.RoleId, req.Modules, req.ReadOnly)
	return res, nil
}

func (c *ControllerV1) RoleDelete(ctx context.Context, req *v1.RoleDeleteReq) (res *v1.RoleDeleteRes, err error) {
	res = &v1.RoleDeleteRes{}
	finish(ctx, res, rbac.DeleteRole(ctx, req.RoleId),
		"Role deleted successfully", "Deleted role %d", req.RoleId)
	return res, nil
}
