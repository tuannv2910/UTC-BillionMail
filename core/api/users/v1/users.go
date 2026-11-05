package v1

import (
	"billionmail-core/internal/service/rbac"
	"billionmail-core/utility/types/api_v1"

	"github.com/gogf/gf/v2/frame/g"
)

type MeReq struct {
	g.Meta        `path:"/users/me" method:"get" tags:"Users" summary:"Current account and its module access"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
}

type MeRes struct {
	api_v1.StandardRes
	Data struct {
		AccountId int64    `json:"account_id"`
		Username  string   `json:"username"`
		Email     string   `json:"email"`
		IsAdmin   bool     `json:"is_admin"`
		ReadOnly  bool     `json:"read_only"`
		Modules   []string `json:"modules"`
		Roles     []string `json:"roles"`
	} `json:"data"`
}

type ChangePasswordReq struct {
	g.Meta        `path:"/users/change_password" method:"post" tags:"Users" summary:"Change own password"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	OldPassword   string `json:"old_password" v:"required" dc:"Current password"`
	NewPassword   string `json:"new_password" v:"required|min-length:8" dc:"New password"`
}

type ChangePasswordRes struct {
	api_v1.StandardRes
}

type UserListReq struct {
	g.Meta        `path:"/users/list" method:"get" tags:"Users" summary:"List accounts"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	Keyword       string `json:"keyword" dc:"Username or email"`
	Page          int    `json:"page" d:"1"`
	PageSize      int    `json:"page_size" d:"20"`
}

type UserListRes struct {
	api_v1.StandardRes
	Data struct {
		Total int             `json:"total"`
		List  []rbac.UserInfo `json:"list"`
	} `json:"data"`
}

type UserCreateReq struct {
	g.Meta        `path:"/users/create" method:"post" tags:"Users" summary:"Create account"`
	Authorization string  `json:"authorization" dc:"Authorization" in:"header"`
	Username      string  `json:"username" v:"required" dc:"Username"`
	Email         string  `json:"email" v:"email" dc:"Email"`
	Password      string  `json:"password" v:"required|min-length:8" dc:"Password"`
	RoleIds       []int64 `json:"role_ids" v:"required" dc:"Role IDs"`
}

type UserCreateRes struct {
	api_v1.StandardRes
}

type UserUpdateReq struct {
	g.Meta        `path:"/users/update" method:"post" tags:"Users" summary:"Update account"`
	Authorization string  `json:"authorization" dc:"Authorization" in:"header"`
	AccountId     int64   `json:"account_id" v:"required|min:1" dc:"Account ID"`
	Email         string  `json:"email" v:"email" dc:"Email"`
	Status        int     `json:"status" v:"in:0,1" dc:"1 active, 0 disabled"`
	RoleIds       []int64 `json:"role_ids" v:"required" dc:"Role IDs"`
}

type UserUpdateRes struct {
	api_v1.StandardRes
}

type UserResetPasswordReq struct {
	g.Meta        `path:"/users/reset_password" method:"post" tags:"Users" summary:"Set a new password for an account"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	AccountId     int64  `json:"account_id" v:"required|min:1" dc:"Account ID"`
	Password      string `json:"password" v:"required|min-length:8" dc:"New password"`
}

type UserResetPasswordRes struct {
	api_v1.StandardRes
}

type UserDeleteReq struct {
	g.Meta        `path:"/users/delete" method:"post" tags:"Users" summary:"Delete account"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	AccountId     int64  `json:"account_id" v:"required|min:1" dc:"Account ID"`
}

type UserDeleteRes struct {
	api_v1.StandardRes
}

type RoleListReq struct {
	g.Meta        `path:"/users/roles" method:"get" tags:"Users" summary:"List roles"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
}

type RoleListRes struct {
	api_v1.StandardRes
	Data struct {
		List    []rbac.RoleInfo `json:"list"`
		Modules []string        `json:"modules" dc:"Modules that can be granted"`
	} `json:"data"`
}

type RoleCreateReq struct {
	g.Meta        `path:"/users/role_create" method:"post" tags:"Users" summary:"Create role"`
	Authorization string   `json:"authorization" dc:"Authorization" in:"header"`
	RoleName      string   `json:"role_name" v:"required" dc:"Role name"`
	Description   string   `json:"description" dc:"Description"`
	Modules       []string `json:"modules" dc:"Granted modules, * for all"`
	ReadOnly      bool     `json:"read_only" dc:"Only GET requests"`
}

type RoleCreateRes struct {
	api_v1.StandardRes
}

type RoleUpdateReq struct {
	g.Meta        `path:"/users/role_update" method:"post" tags:"Users" summary:"Update role"`
	Authorization string   `json:"authorization" dc:"Authorization" in:"header"`
	RoleId        int64    `json:"role_id" v:"required|min:1" dc:"Role ID"`
	Description   string   `json:"description" dc:"Description"`
	Modules       []string `json:"modules" dc:"Granted modules, * for all"`
	ReadOnly      bool     `json:"read_only" dc:"Only GET requests"`
}

type RoleUpdateRes struct {
	api_v1.StandardRes
}

type RoleDeleteReq struct {
	g.Meta        `path:"/users/role_delete" method:"post" tags:"Users" summary:"Delete role"`
	Authorization string `json:"authorization" dc:"Authorization" in:"header"`
	RoleId        int64  `json:"role_id" v:"required|min:1" dc:"Role ID"`
}

type RoleDeleteRes struct {
	api_v1.StandardRes
}
