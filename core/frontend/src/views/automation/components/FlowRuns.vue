<template>
	<n-modal v-model:show="show" preset="card" class="max-w-900px" :title="$t('automation.runs.title', { name: flowName })">
		<n-flex class="mb-12px">
			<n-select v-model:value="status" class="w-180px!" :options="statusOptions" @update:value="reload" />
			<bt-search v-model:value="keyword" :width="240" :placeholder="$t('automation.runs.search')" @search="reload" />
		</n-flex>
		<n-data-table
			remote
			:loading="loading"
			:columns="columns"
			:data="rows"
			:pagination="pagination"
			:max-height="420" />
	</n-modal>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NEllipsis, NTag, PaginationProps } from 'naive-ui'
import { formatTime } from '@/utils'
import { getFlowRuns, type Flow, type FlowRun } from '@/api/modules/automation'

const { t } = useI18n()

const show = ref(false)
const loading = ref(false)
const flowId = ref(0)
const flowName = ref('')
const steps = ref(0)
const status = ref('')
const keyword = ref('')
const rows = ref<FlowRun[]>([])

const statusType: Record<string, 'info' | 'success' | 'warning' | 'error'> = {
	waiting: 'info',
	done: 'success',
	stopped: 'warning',
	failed: 'error',
}

const statusOptions = computed(() => [
	{ label: t('automation.runs.all'), value: '' },
	...['waiting', 'done', 'stopped', 'failed'].map(v => ({ label: t(`automation.runStatus.${v}`), value: v })),
])

const pagination = reactive<PaginationProps>({
	page: 1,
	pageSize: 20,
	itemCount: 0,
	prefix: ({ itemCount }) => t('ui.common.total', { count: itemCount }),
	onUpdatePage: (page: number) => {
		pagination.page = page
		load()
	},
})

const columns = computed<DataTableColumns<FlowRun>>(() => [
	{ key: 'contact_email', title: t('automation.runs.contact'), minWidth: 200 },
	{
		key: 'status',
		title: t('automation.runs.status'),
		width: 130,
		render: row => (
			<NTag size="small" bordered={false} type={statusType[row.status]}>
				{t(`automation.runStatus.${row.status}`)}
			</NTag>
		),
	},
	{
		key: 'step_index',
		title: t('automation.runs.progress'),
		width: 110,
		render: row => `${Math.min(row.step_index, steps.value)} / ${steps.value}`,
	},
	{ key: 'sent_count', title: t('automation.runs.sent'), width: 90 },
	{
		key: 'next_run_at',
		title: t('automation.runs.next'),
		width: 170,
		render: row => (row.status === 'waiting' && row.next_run_at ? formatTime(row.next_run_at) : '-'),
	},
	{
		key: 'last_error',
		title: t('automation.runs.error'),
		minWidth: 160,
		render: row => (row.last_error ? <NEllipsis style="max-width: 220px">{row.last_error}</NEllipsis> : '-'),
	},
])

const load = async () => {
	loading.value = true
	try {
		const res = await getFlowRuns({
			flow_id: flowId.value,
			status: status.value,
			keyword: keyword.value,
			page: pagination.page || 1,
			page_size: pagination.pageSize || 20,
		})
		rows.value = res?.list || []
		pagination.itemCount = res?.total || 0
	} finally {
		loading.value = false
	}
}

const reload = () => {
	pagination.page = 1
	load()
}

const open = (flow: Flow) => {
	flowId.value = flow.id
	flowName.value = flow.name
	steps.value = flow.steps.length
	status.value = ''
	keyword.value = ''
	show.value = true
	reload()
}

defineExpose({ open })
</script>
