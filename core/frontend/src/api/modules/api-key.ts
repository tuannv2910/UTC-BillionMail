import { instance } from '@/api'
import i18n from '@/i18n'

const { t } = i18n.global

export interface ApiKey {
	id: number
	name: string
	key_prefix: string
	account_id: number
	username: string
	rate_limit: number
	expires_at: number
	active: number
	last_used_at: number
	create_time: number
}

export interface SendLimit {
	domain: string
	hourly_limit: number
	daily_limit: number
	hourly_used: number
	daily_used: number
}

const saving = () => ({ fetchOptions: { loading: t('apiKeys.saving'), successMessage: true } })

export const getApiKeyList = () => instance.get('/api_key/list') as Promise<ApiKey[]>

export const createApiKey = (params: { name: string; rate_limit: number; expires_at: number }) =>
	instance.post('/api_key/create', params, saving()) as Promise<{ key: string }>

export const setApiKeyStatus = (params: { id: number; active: number }) =>
	instance.post('/api_key/status', params, saving())

export const deleteApiKey = (params: { id: number }) => instance.post('/api_key/delete', params, saving())

export const getSendLimits = () => instance.get('/send_limit/list') as Promise<SendLimit[]>

export const saveSendLimit = (params: { domain: string; hourly_limit: number; daily_limit: number }) =>
	instance.post('/send_limit/save', params, saving())

export const deleteSendLimit = (params: { domain: string }) => instance.post('/send_limit/delete', params, saving())
