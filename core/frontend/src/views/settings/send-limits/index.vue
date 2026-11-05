<template>
	<bt-table-layout>
		<template #toolsLeft>
			<n-button type="primary" @click="openForm(null)">{{ $t('sendLimits.add') }}</n-button>
		</template>
		<template #toolsRight>
			<n-button @click="load">{{ $t('common.actions.refresh') }}</n-button>
		</template>
		<template #table>
			<n-alert class="mb-12px" type="info" :show-icon="false">{{ $t('sendLimits.intro') }}</n-alert>
			<n-data-table :loading="loading" :columns="columns" :data="list" />
		</template>
		<template #modal>
			<n-modal
				v-model:show="formShow"
				preset="card"
				class="max-w-480px"
				:title="editing ? $t('sendLimits.edit') : $t('sendLimits.add')">
				<n-form label-placement="top">
					<n-form-item :label="$t('sendLimits.domain')">
						<n-select v-model:value="form.domain" :options="domainOptions" filterable tag :disabled="editing" />
					</n-form-item>
					<n-form-item :label="$t('sendLimits.hourly')">
						<n-input-number v-model:value="form.hourly_limit" :min="0" class="w-full" />
					</n-form-item>
					<n-form-item :label="$t('sendLimits.daily')">
						<n-input-number v-model:value="form.daily_limit" :min="0" class="w-full" />
					</n-form-item>
					<div class="text-12px text-desc">{{ $t('sendLimits.zero') }}</div>
				</n-form>
				<template #footer>
					<n-flex justify="end">
						<n-button @click="formShow = false">{{ $t('common.actions.cancel') }}</n-button>
						<n-button type="primary" :loading="saving" @click="handleSave">{{ $t('common.actions.save') }}</n-button>
					</n-flex>
				</template>
			</n-modal>
		</template>
	</bt-table-layout>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NButton, NFlex, NProgress, SelectOption } from 'naive-ui'
import { confirm, isArray } from '@/utils'
import { getDomainAll } from '@/api/modules/domain'
import { deleteSendLimit, getSendLimits, saveSendLimit, type SendLimit } from '@/api/modules/api-key'

const { t } = useI18n()

const list = ref<SendLimit[]>([])
const loading = ref(false)
const domainOptions = ref<SelectOption[]>([])

const load = async () => {
	loading.value = true
	try {
		const res = await getSendLimits()
		list.value = Array.isArray(res) ? res : []
	} finally {
		loading.value = false
	}
}

const loadDomains = async () => {
	const res = await getDomainAll()
	if (isArray<{ domain: string }>(res)) domainOptions.value = res.map(d => ({ label: d.domain, value: d.domain }))
}

const formShow = ref(false)
const saving = ref(false)
const editing = ref(false)
const form = reactive({ domain: null as string | null, hourly_limit: 0, daily_limit: 0 })

const openForm = (row: SendLimit | null) => {
	editing.value = !!row
	Object.assign(form, row ? { ...row } : { domain: null, hourly_limit: 0, daily_limit: 0 })
	formShow.value = true
	if (!domainOptions.value.length) loadDomains()
}

const handleSave = async () => {
	saving.value = true
	try {
		await saveSendLimit({
			domain: form.domain || '',
			hourly_limit: form.hourly_limit || 0,
			daily_limit: form.daily_limit || 0,
		})
		formShow.value = false
		load()
	} finally {
		saving.value = false
	}
}

const handleDelete = (row: SendLimit) => {
	confirm({
		title: t('sendLimits.deleteTitle'),
		content: t('sendLimits.deleteContent', { domain: row.domain }),
		confirmText: t('common.actions.delete'),
		confirmType: 'error',
		onConfirm: async () => {
			await deleteSendLimit({ domain: row.domain })
			load()
		},
	})
}

const usage = (used: number, limit: number) => {
	if (!limit) return <span class="text-desc">{t('sendLimits.unlimited')}</span>
	const pct = Math.min(100, Math.round((used / limit) * 100))
	return (
		<div>
			<div class="text-12px">
				{used} / {limit}
			</div>
			<NProgress type="line" percentage={pct} showIndicator={false} status={pct >= 100 ? 'error' : 'default'} />
		</div>
	)
}

const columns = computed<DataTableColumns<SendLimit>>(() => [
	{ key: 'domain', title: t('sendLimits.domain'), minWidth: 180 },
	{ key: 'hourly', title: t('sendLimits.hourUsage'), width: 200, render: row => usage(row.hourly_used, row.hourly_limit) },
	{ key: 'daily', title: t('sendLimits.dayUsage'), width: 200, render: row => usage(row.daily_used, row.daily_limit) },
	{
		title: t('common.columns.actions'),
		key: 'actions',
		align: 'right',
		width: 140,
		render: row => (
			<NFlex inline={true}>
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

load()
</script>
