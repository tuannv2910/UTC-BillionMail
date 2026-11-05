<template>
	<bt-table-layout>
		<template #toolsLeft>
			<n-button type="primary" @click="openForm(null)">{{ $t('automation.webhook.add') }}</n-button>
		</template>
		<template #toolsRight>
			<n-button @click="load">{{ $t('common.actions.refresh') }}</n-button>
		</template>
		<template #table>
			<n-alert class="mb-12px" type="info" :show-icon="false">{{ $t('automation.webhook.intro') }}</n-alert>
			<n-data-table :loading="loading" :columns="columns" :data="list" />
		</template>
		<template #modal>
			<n-modal
				v-model:show="formShow"
				preset="card"
				class="max-w-640px"
				:title="form.id ? $t('automation.webhook.edit') : $t('automation.webhook.add')">
				<n-form label-placement="top">
					<n-form-item :label="$t('automation.webhook.name')">
						<n-input v-model:value="form.name" :maxlength="128" />
					</n-form-item>
					<n-form-item :label="$t('automation.webhook.url')">
						<n-input v-model:value="form.url" placeholder="https://" />
					</n-form-item>
					<n-form-item :label="$t('automation.webhook.events')">
						<n-checkbox-group v-model:value="form.events">
							<n-grid :cols="2" :y-gap="6">
								<n-gi v-for="ev in events" :key="ev">
									<n-checkbox :value="ev" :label="eventLabel(ev)" />
								</n-gi>
							</n-grid>
						</n-checkbox-group>
					</n-form-item>
					<div class="text-12px text-desc -mt-12px mb-12px">{{ $t('automation.webhook.eventsHelp') }}</div>
					<n-form-item :label="$t('automation.webhook.secret')">
						<n-input
							v-model:value="form.secret"
							:placeholder="form.id ? $t('automation.webhook.secretKeep') : $t('automation.webhook.secretAuto')" />
					</n-form-item>
					<n-form-item :label="$t('automation.webhook.active')">
						<n-switch v-model:value="formActive" />
					</n-form-item>
					<div class="text-12px text-desc">{{ $t('automation.webhook.signHelp') }}</div>
				</n-form>
				<template #footer>
					<n-flex justify="end">
						<n-button @click="formShow = false">{{ $t('common.actions.cancel') }}</n-button>
						<n-button type="primary" :loading="saving" @click="handleSave">{{ $t('common.actions.save') }}</n-button>
					</n-flex>
				</template>
			</n-modal>

			<n-modal
				v-model:show="logShow"
				preset="card"
				class="max-w-900px"
				:title="$t('automation.webhook.deliveries', { name: logEndpoint?.name })">
				<n-data-table
					remote
					:loading="logLoading"
					:columns="logColumns"
					:data="logs"
					:pagination="logPagination"
					:max-height="420" />
			</n-modal>
		</template>
	</bt-table-layout>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NButton, NEllipsis, NFlex, NTag, PaginationProps } from 'naive-ui'
import { confirm, formatTime } from '@/utils'
import { useCopy } from '@/hooks/useCopy'
import {
	deleteWebhook,
	getWebhookDeliveries,
	getWebhookList,
	retryWebhookDelivery,
	saveWebhook,
	testWebhook,
	type WebhookDelivery,
	type WebhookEndpoint,
} from '@/api/modules/webhook'

const { t } = useI18n()
const { copyText } = useCopy()

const list = ref<WebhookEndpoint[]>([])
const events = ref<string[]>([])
const loading = ref(false)

const eventLabel = (ev: string) => t(`automation.events.${ev.replace('.', '_')}`)

const load = async () => {
	loading.value = true
	try {
		const res = await getWebhookList()
		list.value = res?.list || []
		events.value = res?.events || []
	} finally {
		loading.value = false
	}
}

const formShow = ref(false)
const saving = ref(false)
const form = reactive({ id: 0, name: '', url: '', secret: '', events: [] as string[], active: 1 })
const formActive = computed({
	get: () => form.active === 1,
	set: (v: boolean) => (form.active = v ? 1 : 0),
})

const openForm = (row: WebhookEndpoint | null) => {
	Object.assign(form, { id: 0, name: '', url: '', secret: '', events: [], active: 1 })
	if (row) Object.assign(form, { id: row.id, name: row.name, url: row.url, events: [...row.events], active: row.active })
	formShow.value = true
}

const handleSave = async () => {
	saving.value = true
	try {
		await saveWebhook({ ...form })
		formShow.value = false
		load()
	} finally {
		saving.value = false
	}
}

const handleDelete = (row: WebhookEndpoint) => {
	confirm({
		title: t('automation.webhook.deleteTitle'),
		content: t('automation.webhook.deleteContent', { name: row.name }),
		confirmText: t('common.actions.delete'),
		confirmType: 'error',
		onConfirm: async () => {
			await deleteWebhook({ id: row.id })
			load()
		},
	})
}

const handleTest = async (row: WebhookEndpoint) => {
	try {
		await testWebhook({ id: row.id })
	} finally {
		load()
	}
}

const columns = computed<DataTableColumns<WebhookEndpoint>>(() => [
	{
		key: 'name',
		title: t('automation.webhook.name'),
		minWidth: 220,
		render: row => (
			<div>
				<div class="font-500">{row.name}</div>
				<NEllipsis class="text-12px text-desc" style="max-width: 320px">
					{row.url}
				</NEllipsis>
			</div>
		),
	},
	{
		key: 'events',
		title: t('automation.webhook.events'),
		minWidth: 160,
		render: row => (row.events.length ? row.events.map(eventLabel).join(', ') : t('automation.webhook.allEvents')),
	},
	{
		key: 'active',
		title: t('automation.webhook.active'),
		width: 90,
		render: row => (
			<NTag size="small" bordered={false} type={row.active ? 'success' : 'default'}>
				{row.active ? t('automation.webhook.on') : t('automation.webhook.off')}
			</NTag>
		),
	},
	{
		key: 'last',
		title: t('automation.webhook.lastResult'),
		minWidth: 160,
		render: row =>
			row.last_sent_at ? (
				<div>
					<NTag size="small" bordered={false} type={row.last_error ? 'error' : 'success'}>
						{row.last_error || `HTTP ${row.last_status}`}
					</NTag>
					<div class="text-12px text-desc">{formatTime(row.last_sent_at)}</div>
				</div>
			) : (
				'-'
			),
	},
	{
		title: t('common.columns.actions'),
		key: 'actions',
		align: 'right',
		width: 300,
		render: row => (
			<NFlex inline={true} justify="end">
				<NButton type="primary" text={true} onClick={() => handleTest(row)}>
					{t('common.actions.test')}
				</NButton>
				<NButton type="primary" text={true} onClick={() => openLogs(row)}>
					{t('automation.webhook.history')}
				</NButton>
				<NButton type="primary" text={true} onClick={() => copyText(row.secret)}>
					{t('automation.webhook.copySecret')}
				</NButton>
				<NButton type="primary" text={true} onClick={() => openForm(row)}>
					{t('common.actions.edit')}
				</NButton>
				<NButton type="error" text={true} onClick={() => handleDelete(row)}>
					{t('common.actions.delete')}
				</NButton>
			</NFlex>
		),
	},
])

const logShow = ref(false)
const logLoading = ref(false)
const logEndpoint = ref<WebhookEndpoint | null>(null)
const logs = ref<WebhookDelivery[]>([])
const logPagination = reactive<PaginationProps>({
	page: 1,
	pageSize: 20,
	itemCount: 0,
	prefix: ({ itemCount }) => t('ui.common.total', { count: itemCount }),
	onUpdatePage: (page: number) => {
		logPagination.page = page
		loadLogs()
	},
})

const loadLogs = async () => {
	if (!logEndpoint.value) return
	logLoading.value = true
	try {
		const res = await getWebhookDeliveries({
			endpoint_id: logEndpoint.value.id,
			status: '',
			page: logPagination.page || 1,
			page_size: logPagination.pageSize || 20,
		})
		logs.value = res?.list || []
		logPagination.itemCount = res?.total || 0
	} finally {
		logLoading.value = false
	}
}

const openLogs = (row: WebhookEndpoint) => {
	logEndpoint.value = row
	logPagination.page = 1
	logShow.value = true
	loadLogs()
}

const deliveryType: Record<string, 'info' | 'success' | 'error'> = { pending: 'info', sent: 'success', failed: 'error' }

const logColumns = computed<DataTableColumns<WebhookDelivery>>(() => [
	{ key: 'create_time', title: t('automation.runs.time'), width: 170, render: row => formatTime(row.create_time) },
	{ key: 'event', title: t('automation.webhook.event'), width: 170, render: row => eventLabel(row.event) },
	{
		key: 'status',
		title: t('automation.runs.status'),
		width: 110,
		render: row => (
			<NTag size="small" bordered={false} type={deliveryType[row.status]}>
				{t(`automation.delivery.${row.status}`)}
			</NTag>
		),
	},
	{ key: 'attempts', title: t('automation.webhook.attempts'), width: 90 },
	{
		key: 'payload',
		title: t('automation.webhook.payload'),
		minWidth: 200,
		render: row => <NEllipsis style="max-width: 260px">{row.last_error || row.payload}</NEllipsis>,
	},
	{
		key: 'actions',
		title: '',
		width: 90,
		align: 'right',
		render: row =>
			row.status !== 'sent' ? (
				<NButton
					text={true}
					type="primary"
					onClick={async () => {
						await retryWebhookDelivery({ id: row.id })
						loadLogs()
					}}>
					{t('automation.webhook.retry')}
				</NButton>
			) : null,
	},
])

load()
</script>
