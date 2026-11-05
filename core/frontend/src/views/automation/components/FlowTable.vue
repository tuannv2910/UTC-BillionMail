<template>
	<bt-table-layout>
		<template #toolsLeft>
			<n-button type="primary" @click="editor?.open(null)">{{ $t('automation.flow.add') }}</n-button>
		</template>
		<template #toolsRight>
			<n-button @click="load">{{ $t('common.actions.refresh') }}</n-button>
		</template>
		<template #table>
			<n-alert class="mb-12px" type="info" :show-icon="false">{{ $t('automation.flow.intro') }}</n-alert>
			<n-data-table :loading="loading" :columns="columns" :data="flows" />
		</template>
		<template #modal>
			<flow-editor ref="editor" @saved="load" />
			<flow-runs ref="runs" />
		</template>
	</bt-table-layout>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NButton, NFlex, NSwitch } from 'naive-ui'
import { confirm, Message } from '@/utils'
import { deleteFlow, enrollExisting, getFlowList, setFlowStatus, type Flow } from '@/api/modules/automation'
import FlowEditor from './FlowEditor.vue'
import FlowRuns from './FlowRuns.vue'

const { t } = useI18n()

const flows = ref<Flow[]>([])
const loading = ref(false)
const editor = ref<InstanceType<typeof FlowEditor>>()
const runs = ref<InstanceType<typeof FlowRuns>>()

const load = async () => {
	loading.value = true
	try {
		const res = await getFlowList()
		flows.value = Array.isArray(res) ? res : []
	} finally {
		loading.value = false
	}
}

const toggle = async (row: Flow, on: boolean) => {
	await setFlowStatus({ id: row.id, status: on ? 1 : 0 })
	load()
}

const handleEnroll = (row: Flow) => {
	confirm({
		title: t('automation.flow.enrollTitle'),
		content: t('automation.flow.enrollContent', { name: row.name }),
		onConfirm: async () => {
			const res = await enrollExisting({ id: row.id })
			Message.success(t('automation.flow.enrolled', { count: res?.added || 0 }))
			load()
		},
	})
}

const handleDelete = (row: Flow) => {
	confirm({
		title: t('automation.flow.deleteTitle'),
		content: t('automation.flow.deleteContent', { name: row.name }),
		confirmText: t('common.actions.delete'),
		confirmType: 'error',
		onConfirm: async () => {
			await deleteFlow({ id: row.id })
			load()
		},
	})
}

const columns = computed<DataTableColumns<Flow>>(() => [
	{
		key: 'name',
		title: t('automation.flow.name'),
		minWidth: 200,
		render: row => (
			<div>
				<div class="font-500">{row.name}</div>
				<div class="text-12px text-desc">
					{t(`automation.trigger.${row.trigger_type}`)} · {t('automation.flow.stepCount', { count: row.steps.length })}
				</div>
			</div>
		),
	},
	{
		key: 'status',
		title: t('automation.flow.active'),
		width: 100,
		render: row => <NSwitch value={row.status === 1} onUpdateValue={(v: boolean) => toggle(row, v)} />,
	},
	{ key: 'waiting', title: t('automation.runStatus.waiting'), width: 100, render: row => row.stats?.waiting ?? 0 },
	{ key: 'done', title: t('automation.runStatus.done'), width: 100, render: row => row.stats?.done ?? 0 },
	{
		key: 'stopped',
		title: t('automation.flow.stoppedFailed'),
		width: 130,
		render: row => `${row.stats?.stopped ?? 0} / ${row.stats?.failed ?? 0}`,
	},
	{ key: 'sent', title: t('automation.flow.emailsSent'), width: 110, render: row => row.stats?.sent ?? 0 },
	{
		title: t('common.columns.actions'),
		key: 'actions',
		align: 'right',
		width: 260,
		render: row => (
			<NFlex inline={true} justify="end">
				<NButton type="primary" text={true} onClick={() => runs.value?.open(row)}>
					{t('automation.flow.contacts')}
				</NButton>
				{(row.trigger_type === 'contact_added' || row.trigger_type === 'tag_added') && (
					<NButton type="primary" text={true} onClick={() => handleEnroll(row)}>
						{t('automation.flow.enroll')}
					</NButton>
				)}
				<NButton type="primary" text={true} onClick={() => editor.value?.open(row)}>
					{t('common.actions.edit')}
				</NButton>
				<NButton type="error" text={true} onClick={() => handleDelete(row)}>
					{t('common.actions.delete')}
				</NButton>
			</NFlex>
		),
	},
])

load()
</script>
