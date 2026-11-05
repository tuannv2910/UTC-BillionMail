import { instance } from '@/api'
import i18n from '@/i18n'

const { t } = i18n.global

export interface WebhookEndpoint {
	id: number
	name: string
	url: string
	secret: string
	events: string[]
	active: number
	last_status: number
	last_error: string
	last_sent_at: number
	create_time: number
}

export interface WebhookDelivery {
	id: number
	event: string
	payload: string
	attempts: number
	next_try_at: number
	status: 'pending' | 'sent' | 'failed'
	last_error: string
	create_time: number
}

const saving = () => ({ fetchOptions: { loading: t('automation.api.saving'), successMessage: true } })

export const getWebhookList = () =>
	instance.get('/webhook/list') as Promise<{ list: WebhookEndpoint[]; events: string[] }>

export const saveWebhook = (params: {
	id: number
	name: string
	url: string
	secret: string
	events: string[]
	active: number
}) => instance.post('/webhook/save', params, saving())

export const deleteWebhook = (params: { id: number }) => instance.post('/webhook/delete', params, saving())

export const testWebhook = (params: { id: number }) =>
	instance.post('/webhook/test', params, {
		fetchOptions: { loading: t('automation.webhook.testing'), successMessage: true },
	})

export const getWebhookDeliveries = (params: { endpoint_id: number; status: string; page: number; page_size: number }) =>
	instance.get('/webhook/deliveries', { params }) as Promise<{ total: number; list: WebhookDelivery[] }>

export const retryWebhookDelivery = (params: { id: number }) => instance.post('/webhook/retry', params, saving())
