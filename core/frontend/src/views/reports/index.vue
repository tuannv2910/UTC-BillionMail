<template>
	<div class="p-24px">
		<div class="flex flex-wrap items-center gap-12px mb-16px">
			<n-select
				v-model:value="filter.task_id"
				class="w-240px!"
				filterable
				clearable
				:placeholder="$t('reports.filter.allCampaigns')"
				:options="taskOptions" />
			<n-select v-model:value="filter.domain" class="w-200px!" :options="domainOptions" />
			<n-date-picker v-model:value="range" type="daterange" class="w-260px!" :is-date-disabled="dateDisabled" />
			<bt-search
				v-model:value="filter.keyword"
				:width="220"
				:placeholder="$t('reports.filter.recipient')"
				@search="reload" />
			<n-button type="primary" @click="reload">{{ $t('common.actions.search') }}</n-button>
			<n-button @click="handleExport">{{ $t('common.actions.export') }}</n-button>
		</div>

		<n-grid :cols="7" :x-gap="12" :y-gap="12" responsive="screen" item-responsive class="mb-16px">
			<n-gi v-for="card in cards" :key="card.status" span="7 m:1">
				<n-card
					size="small"
					hoverable
					class="cursor-pointer"
					:class="{ 'report-card--active': filter.status === card.status }"
					@click="setStatus(card.status)">
					<div class="text-12px text-desc">{{ card.label }}</div>
					<div class="text-22px font-600 mt-4px">{{ card.value }}</div>
					<div v-if="card.rate !== null" class="text-12px text-desc">{{ card.rate }}%</div>
				</n-card>
			</n-gi>
		</n-grid>

		<n-data-table
			remote
			:loading="loading"
			:columns="columns"
			:data="rows"
			:pagination="pagination"
			:row-key="(row: ReportRow) => row.postfix_message_id" />
	</div>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NEllipsis, NTag, PaginationProps } from 'naive-ui'
import { endOfDay, startOfDay, subDays } from 'date-fns'
import { formatTime, isArray } from '@/utils'
import { getDomainAll } from '@/api/modules/domain'
import { getTaskList } from '@/api/modules/market/task'
import {
	exportRecipientReport,
	getRecipientReport,
	type ReportFilter,
	type ReportRow,
	type ReportSummary,
} from '@/api/modules/report'

const { t } = useI18n()

const range = ref<[number, number]>([startOfDay(subDays(new Date(), 6)).getTime(), endOfDay(new Date()).getTime()])

const filter = reactive<Omit<ReportFilter, 'start_time' | 'end_time'>>({
	task_id: null,
	domain: '',
	status: '',
	keyword: '',
})

const rows = ref<ReportRow[]>([])
const loading = ref(false)
const summary = ref<ReportSummary>({ total: 0, sent: 0, bounced: 0, deferred: 0, opened: 0, clicked: 0, complained: 0 })

const pagination = reactive<PaginationProps>({
	page: 1,
	pageSize: 20,
	itemCount: 0,
	showSizePicker: true,
	pageSizes: [20, 50, 100],
	prefix: ({ itemCount }) => t('ui.common.total', { count: itemCount }),
	onUpdatePage: (page: number) => {
		pagination.page = page
		load()
	},
	onUpdatePageSize: (size: number) => {
		pagination.pageSize = size
		pagination.page = 1
		load()
	},
})

const dateDisabled = (ts: number) => ts > endOfDay(new Date()).getTime()

const params = (): ReportFilter => ({
	...filter,
	start_time: Math.floor(startOfDay(range.value[0]).getTime() / 1000),
	end_time: Math.floor(endOfDay(range.value[1]).getTime() / 1000),
})

const load = async () => {
	loading.value = true
	try {
		const res = (await getRecipientReport({
			...params(),
			page: pagination.page || 1,
			page_size: pagination.pageSize || 20,
		})) as { list: ReportRow[]; total: number; summary: ReportSummary }
		rows.value = isArray(res?.list) ? res.list : []
		pagination.itemCount = res?.total || 0
		if (res?.summary) summary.value = res.summary
	} finally {
		loading.value = false
	}
}

const reload = () => {
	pagination.page = 1
	load()
}

const setStatus = (status: string) => {
	filter.status = filter.status === status ? '' : status
	reload()
}

watch(() => [filter.task_id, filter.domain, range.value], reload)

const rate = (n: number, base: number) => (base > 0 ? Math.round((n / base) * 1000) / 10 : 0)

const cards = computed(() => {
	const s = summary.value
	return [
		{ status: '', label: t('reports.summary.total'), value: s.total, rate: null },
		{ status: 'sent', label: t('reports.status.sent'), value: s.sent, rate: rate(s.sent, s.total) },
		{ status: 'bounced', label: t('reports.status.bounced'), value: s.bounced, rate: rate(s.bounced, s.total) },
		{ status: 'deferred', label: t('reports.status.deferred'), value: s.deferred, rate: rate(s.deferred, s.total) },
		{ status: 'opened', label: t('reports.status.opened'), value: s.opened, rate: rate(s.opened, s.sent) },
		{ status: 'clicked', label: t('reports.status.clicked'), value: s.clicked, rate: rate(s.clicked, s.sent) },
		{
			status: 'complained',
			label: t('reports.status.complained'),
			value: s.complained,
			rate: rate(s.complained, s.sent),
		},
	]
})

const statusType: Record<string, 'success' | 'error' | 'warning' | 'default'> = {
	sent: 'success',
	bounced: 'error',
	deferred: 'warning',
}

const columns = computed<DataTableColumns<ReportRow>>(() => [
	{ key: 'log_time', title: t('reports.columns.time'), width: 170, render: row => formatTime(row.log_time) },
	{ key: 'recipient', title: t('reports.columns.recipient'), ellipsis: { tooltip: true } },
	{
		key: 'task_name',
		title: t('reports.columns.campaign'),
		ellipsis: { tooltip: true },
		render: row => row.task_name || row.subject || t('reports.columns.noCampaign'),
	},
	{
		key: 'status',
		title: t('reports.columns.status'),
		width: 130,
		render: row => (
			<NTag size="small" bordered={false} type={statusType[row.status] || 'default'}>
				{t(`reports.status.${row.status}`, row.status)}
				{row.complained ? ' · ' + t('reports.status.complained') : ''}
			</NTag>
		),
	},
	{
		key: 'opens',
		title: t('reports.columns.opens'),
		width: 90,
		render: row => (row.opens ? <span title={formatTime(row.first_open)}>{row.opens}</span> : '0'),
	},
	{ key: 'clicks', title: t('reports.columns.clicks'), width: 90 },
	{
		key: 'description',
		title: t('reports.columns.details'),
		render: row => (
			<NEllipsis line-clamp={2} tooltip={{ contentStyle: { maxWidth: '480px' } }}>
				{[row.dsn, row.description].filter(Boolean).join(' – ') || '--'}
			</NEllipsis>
		),
	},
])

const taskOptions = ref<{ label: string; value: number }[]>([])
const domainOptions = ref([{ label: t('common.all.domain'), value: '' }])

const loadOptions = async () => {
	try {
		const res = (await getTaskList({ page: 1, page_size: 200, keyword: '' })) as {
			list: { id: number; task_name: string; subject: string }[]
		}
		taskOptions.value = (res?.list || []).map(task => ({
			label: task.task_name || task.subject || `#${task.id}`,
			value: task.id,
		}))
	} catch {
		taskOptions.value = []
	}
	try {
		const res = await getDomainAll()
		if (isArray<{ domain: string }>(res)) {
			domainOptions.value.push(...res.map(d => ({ label: d.domain, value: d.domain })))
		}
	} catch {
		// domain picker stays with "all"
	}
}

const handleExport = () => exportRecipientReport({ ...params(), status: filter.status })

onMounted(() => {
	loadOptions()
	load()
})
</script>

<style lang="scss" scoped>
.report-card--active {
	border-color: var(--n-color-target, #20a53a);
	box-shadow: 0 0 0 1px #20a53a inset;
}
</style>
