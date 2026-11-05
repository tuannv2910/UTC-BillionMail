import { instance } from '@/api'
import i18n from '@/i18n'

const { t } = i18n.global

export interface MeInfo {
	account_id: number
	username: string
	email: string
	is_admin: boolean
	read_only: boolean
	modules: string[]
	roles: string[]
}

export interface RoleBrief {
	role_id: number
	role_name: string
}

export interface UserRow {
	account_id: number
	username: string
	email: string
	status: number
	last_login_time: number
	create_time: number
	roles: RoleBrief[]
}

export interface RoleRow {
	role_id: number
	role_name: string
	description: string
	modules: string[]
	read_only: boolean
	builtin: boolean
	users: number
}

const saving = () => ({ fetchOptions: { loading: t('users.api.saving'), successMessage: true } })

export const getMe = () => instance.get('/users/me') as Promise<MeInfo>

export const changeOwnPassword = (params: { old_password: string; new_password: string }) =>
	instance.post('/users/change_password', params, saving())

export const getUserList = (params: { page: number; page_size: number; keyword: string }) =>
	instance.get('/users/list', { params })

export const createUser = (params: {
	username: string
	email: string
	password: string
	role_ids: number[]
}) => instance.post('/users/create', params, saving())

export const updateUser = (params: { account_id: number; email: string; status: number; role_ids: number[] }) =>
	instance.post('/users/update', params, saving())

export const resetUserPassword = (params: { account_id: number; password: string }) =>
	instance.post('/users/reset_password', params, saving())

export const deleteUser = (params: { account_id: number }) =>
	instance.post('/users/delete', params, saving())

export const getRoleList = () => instance.get('/users/roles') as Promise<{ list: RoleRow[]; modules: string[] }>

export const createRole = (params: {
	role_name: string
	description: string
	modules: string[]
	read_only: boolean
}) => instance.post('/users/role_create', params, saving())

export const updateRole = (params: { role_id: number; description: string; modules: string[]; read_only: boolean }) =>
	instance.post('/users/role_update', params, saving())

export const deleteRole = (params: { role_id: number }) => instance.post('/users/role_delete', params, saving())
