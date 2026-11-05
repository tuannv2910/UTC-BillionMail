<template>
	<bt-table-layout>
		<template #toolsLeft>
			<n-button type="primary" @click="openCreate">{{ $t('apiKeys.add') }}</n-button>
		</template>
		<template #toolsRight>
			<n-button @click="load">{{ $t('common.actions.refresh') }}</n-button>
		</template>
		<template #table>
			<n-alert class="mb-12px" type="info" :show-icon="false">
				<div>{{ $t('apiKeys.intro') }}</div>
				<code class="block mt-6px text-12px">curl -H "X-API-Key: bm_..." {{ origin }}/api/contact/group/all</code>
				<div class="mt-6px">
					{{ $t('apiKeys.docs') }}
					<a :href="`${origin}/swagger`" target="_blank" class="text-primary">{{ origin }}/swagger</a>
				</div>
			</n-alert>
			<n-data-table :loading="loading" :columns="columns" :data="list" />
		</template>
		<template #modal>
			<n-modal v-model:show="createShow" preset="card" class="max-w-520px" :title="$t('apiKeys.add')">
				<template v-if="!createdKey">
					<n-form label-placement="top">
						<n-form-item :label="$t('apiKeys.name')">
							<n-input v-model:value="form.name" :maxlength="128" />
						</n-form-item>
						<n-form-item :label="$t('apiKeys.rateLimit')">
							<n-input-number v-model:value="form.rate_limit" :min="1" :max="6000" class="w-full" />
						</n-form-item>
						<n-form-item :label="$t('apiKeys.expires')">
							<n-date-picker v-model:value="form.expires" type="date" clearable class="w-full" />
						</n-form-item>
					</n-form>
				</template>
				<template v-else>
					<n-alert type="warning" class="mb-12px">{{ $t('apiKeys.copyOnce') }}</n-alert>
					<n-input-group>
						<n-input :value="createdKey" readonly />
						<n-button type="primary" @click="copyText(createdKey)">{{ $t('common.actions.copy') }}</n-button>
					</n-input-group>
				</template>
				<template #footer>
					<n-flex justify="end">
						<n-button v-if="createdKey" type="primary" @click="createShow = false">
							{{ $t('common.actions.confirm') }}
						</n-button>
						<template v-else>
							<n-button @click="createShow = false">{{ $t('common.actions.cancel') }}</n-button>
							<n-button type="primary" :loading="saving" @click="handleCreate">
								{{ $t('common.actions.create') }}
							</n-button>
						</template>
					</n-flex>
				</template>
			</n-modal>
		</template>
	</bt-table-layout>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NButton, NFlex, NSwitch } from 'naive-ui'
import { endOfDay } from 'date-fns'
import { confirm, formatTime } from '@/utils'
import { useCopy } from '@/hooks/useCopy'
import { createApiKey, deleteApiKey, getApiKeyList, setApiKeyStatus, type ApiKey } from '@/api/modules/api-key'

const { t } = useI18n()
const { copyText } = useCopy()
const origin = window.location.origin

const list = ref<ApiKey[]>([])
const loading = ref(false)

const load = async () => {
	loading.value = true
	try {
		const res = await getApiKeyList()
		list.value = Array.isArray(res) ? res : []
	} finally {
		loading.value = false
	}
}

const createShow = ref(false)
const saving = ref(false)
const createdKey = ref('')
const form = reactive({ name: '', rate_limit: 60, expires: null as number | null })

const openCreate = () => {
	Object.assign(form, { name: '', rate_limit: 60, expires: null })
	createdKey.value = ''
	createShow.value = true
}

const handleCreate = async () => {
	saving.value = true
	try {
		const res = await createApiKey({
			name: form.name,
			rate_limit: form.rate_limit || 60,
			expires_at: form.expires ? Math.floor(endOfDay(form.expires).getTime() / 1000) : 0,
		})
		createdKey.value = res?.key || ''
		load()
	} finally {
		saving.value = false
	}
}

const handleDelete = (row: ApiKey) => {
	confirm({
		title: t('apiKeys.deleteTitle'),
		content: t('apiKeys.deleteContent', { name: row.name }),
		confirmText: t('common.actions.delete'),
		confirmType: 'error',
		onConfirm: async () => {
			await deleteApiKey({ id: row.id })
			load()
		},
	})
}

const columns = computed<DataTableColumns<ApiKey>>(() => [
	{
		key: 'name',
		title: t('apiKeys.name'),
		minWidth: 180,
		render: row => (
			<div>
				<div class="font-500">{row.name}</div>
				<code class="text-12px text-desc">{row.key_prefix}…</code>
			</div>
		),
	},
	{ key: 'username', title: t('apiKeys.owner'), width: 140 },
	{ key: 'rate_limit', title: t('apiKeys.rateLimit'), width: 130 },
	{
		key: 'expires_at',
		title: t('apiKeys.expires'),
		width: 170,
		render: row => (row.expires_at ? formatTime(row.expires_at) : t('apiKeys.never')),
	},
	{
		key: 'last_used_at',
		title: t('apiKeys.lastUsed'),
		width: 170,
		render: row => (row.last_used_at ? formatTime(row.last_used_at) : '-'),
	},
	{
		key: 'active',
		title: t('apiKeys.active'),
		width: 90,
		render: row => (
			<NSwitch
				value={row.active === 1}
				onUpdateValue={async (v: boolean) => {
					await setApiKeyStatus({ id: row.id, active: v ? 1 : 0 })
					load()
				}}
			/>
		),
	},
	{
		title: t('common.columns.actions'),
		key: 'actions',
		align: 'right',
		width: 100,
		render: row => (
			<NFlex inline={true}>
				<NButton type="error" text={true} onClick={() => handleDelete(row)}>
					{t('common.actions.delete')}
				</NButton>
			</NFlex>
		),
	},
])

load()
</script>
