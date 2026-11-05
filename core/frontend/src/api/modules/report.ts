import { instance } from '@/api'
import i18n from '@/i18n'

const { t } = i18n.global

export interface ReportFilter {
	task_id: number | null
	domain: string
	status: string
	keyword: string
	start_time: number
	end_time: number
}

export interface ReportRow {
	postfix_message_id: string
	log_time: number
	recipient: string
	sender: string
	task_id: number
	task_name: string
	subject: string
	status: string
	dsn: string
	relay: string
	description: string
	mail_provider: string
	opens: number
	first_open: number
	clicks: number
	complained: boolean
}

export interface ReportSummary {
	total: number
	sent: number
	bounced: number
	deferred: number
	opened: number
	clicked: number
	complained: number
}

const clean = (params: ReportFilter) => ({ ...params, task_id: params.task_id || 0 })

export const getRecipientReport = (params: ReportFilter & { page: number; page_size: number }) =>
	instance.get('/report/recipients', { params: { ...clean(params), page: params.page, page_size: params.page_size } })

export const exportRecipientReport = (params: ReportFilter) =>
	instance.get('/report/recipients_export', {
		params: clean(params),
		responseType: 'blob',
		fetchOptions: { loading: t('reports.exporting') },
	})
