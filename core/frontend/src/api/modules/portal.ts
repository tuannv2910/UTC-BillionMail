import axios from 'axios'
import { apiUrlPrefix, Message } from '@/utils'

// Mailbox self-service API. Uses its own client and token so it never mixes
// with the admin session (no admin Authorization header, no admin 401 redirect).

const TOKEN_KEY = 'bm_portal_token'

export const portalToken = {
	get(): string {
		try {
			return window.sessionStorage.getItem(TOKEN_KEY) || ''
		} catch {
			return ''
		}
	},
	set(token: string) {
		try {
			if (token) window.sessionStorage.setItem(TOKEN_KEY, token)
			else window.sessionStorage.removeItem(TOKEN_KEY)
		} catch {
			// storage unavailable: the session lasts until reload
		}
	},
}

const client = axios.create({
	baseURL: `${apiUrlPrefix || ''}/api/portal`,
	timeout: 60000,
	headers: { 'Content-Type': 'application/json' },
})

client.interceptors.request.use(config => {
	const token = portalToken.get()
	if (token) config.headers['X-Portal-Token'] = token
	return config
})

export class PortalAuthError extends Error {}

client.interceptors.response.use(
	response => {
		const { code, data, msg, success } = response.data || {}
		if (code === 0 && success) return data
		if (code === 401) {
			portalToken.set('')
			return Promise.reject(new PortalAuthError(msg))
		}
		if (msg) Message.error(msg)
		return Promise.reject(new Error(msg))
	},
	error => {
		Message.error(error.message)
		return Promise.reject(error)
	}
)

export interface PortalInfo {
	email: string
	full_name: string
	quota: number
	used_quota: number
	webmail: string
}

export interface AutoReply {
	enabled: boolean
	subject: string
	body: string
	start_date: string
	end_date: string
	days: number
}

export interface Forward {
	enabled: boolean
	to: string[]
}

export const portalLogin = (params: { email: string; password: string }) =>
	client.post('/login', params) as Promise<{ token: string; ttl: number; email: string }>

export const portalInfo = () => client.get('/info') as Promise<PortalInfo>

export const portalChangePassword = (params: { old_password: string; new_password: string }) =>
	client.post('/password', params) as Promise<{ token: string; ttl: number }>

export const portalGetAutoReply = () => client.get('/autoreply') as Promise<AutoReply>

export const portalSetAutoReply = (params: AutoReply) => client.post('/autoreply', params)

export const portalGetForward = () => client.get('/forward') as Promise<Forward>

export const portalSetForward = (params: Forward) => client.post('/forward', params)
