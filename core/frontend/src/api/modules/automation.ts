import { instance } from '@/api'
import i18n from '@/i18n'

const { t } = i18n.global

export type TriggerType = 'contact_added' | 'tag_added' | 'opened' | 'clicked'
export type StepCondition = '' | 'opened' | 'not_opened' | 'clicked' | 'not_clicked'

export interface FlowStep {
	type: 'wait' | 'send'
	wait_minutes?: number
	template_id?: number | null
	subject?: string
	addresser?: string | null
	full_name?: string
	condition?: StepCondition
}

export interface FlowStats {
	waiting: number
	done: number
	stopped: number
	failed: number
	sent: number
}

export interface Flow {
	id: number
	name: string
	status: number
	trigger_type: TriggerType
	trigger_group_id: number
	trigger_tag_id: number
	trigger_task_id: number
	steps: FlowStep[]
	create_time: number
	update_time: number
	stats?: FlowStats
}

export interface FlowRun {
	id: number
	contact_email: string
	step_index: number
	next_run_at: number
	status: 'waiting' | 'done' | 'stopped' | 'failed'
	sent_count: number
	last_sent_at: number
	last_error: string
	create_time: number
}

const saving = () => ({ fetchOptions: { loading: t('automation.api.saving'), successMessage: true } })

export const getFlowList = () => instance.get('/automation/list') as Promise<Flow[]>

export const saveFlow = (params: Omit<Flow, 'status' | 'create_time' | 'update_time' | 'stats'>) =>
	instance.post('/automation/save', params, saving()) as Promise<{ id: number }>

export const setFlowStatus = (params: { id: number; status: number }) =>
	instance.post('/automation/status', params, saving())

export const deleteFlow = (params: { id: number }) => instance.post('/automation/delete', params, saving())

export const enrollExisting = (params: { id: number }) =>
	instance.post('/automation/enroll_existing', params, saving()) as Promise<{ added: number }>

export const getFlowRuns = (params: {
	flow_id: number
	status: string
	keyword: string
	page: number
	page_size: number
}) => instance.get('/automation/runs', { params }) as Promise<{ total: number; list: FlowRun[] }>
