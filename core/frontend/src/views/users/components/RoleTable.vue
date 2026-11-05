<template>
	<bt-table-layout>
		<template #toolsLeft>
			<n-button type="primary" @click="handleAdd">{{ $t('users.role.add') }}</n-button>
		</template>
		<template #toolsRight>
			<n-button @click="emit('refresh')">{{ $t('common.actions.refresh') }}</n-button>
		</template>
		<template #table>
			<n-alert class="mb-12px" type="info" :show-icon="false">{{ $t('users.role.help') }}</n-alert>
			<n-data-table :loading="loading" :columns="columns" :data="roles"></n-data-table>
		</template>
		<template #modal>
			<form-modal />
		</template>
	</bt-table-layout>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NButton, NFlex, NTag } from 'naive-ui'
import { confirm } from '@/utils'
import { useModal } from '@/hooks/modal/useModal'
import { deleteRole, type RoleRow } from '@/api/modules/users'
import RoleForm from './RoleForm.vue'

const props = defineProps<{ roles: RoleRow[]; modules: string[]; loading: boolean }>()
const emit = defineEmits<{ refresh: [] }>()

const { t } = useI18n()

const moduleLabel = (m: string) => (m === '*' ? t('users.modules.all') : t(`users.modules.${m}`))

const columns = computed<DataTableColumns<RoleRow>>(() => [
	{
		key: 'role_name',
		title: t('users.role.name'),
		render: row => (
			<div>
				<div class="font-500">{row.role_name}</div>
				<div class="text-12px text-desc">{row.description}</div>
			</div>
		),
	},
	{
		key: 'modules',
		title: t('users.role.modules'),
		render: row => (
			<NFlex size={4}>
				{row.modules.map(m => (
					<NTag size="small" bordered={false}>
						{moduleLabel(m)}
					</NTag>
				))}
			</NFlex>
		),
	},
	{
		key: 'read_only',
		title: t('users.role.access'),
		width: 120,
		render: row => (row.read_only ? t('users.role.readOnly') : t('users.role.readWrite')),
	},
	{ key: 'users', title: t('users.role.users'), width: 100 },
	{
		title: t('common.columns.actions'),
		key: 'actions',
		align: 'right',
		width: 140,
		render: row =>
			row.builtin ? (
				<span class="text-desc">{t('users.role.builtin')}</span>
			) : (
				<NFlex inline={true}>
					<NButton type="primary" text={true} onClick={() => handleEdit(row)}>
						{t('common.actions.edit')}
					</NButton>
					<NButton type="error" text={true} onClick={() => handleDelete(row)}>
						{t('common.actions.delete')}
					</NButton>
				</NFlex>
			),
	},
])

const [FormModal, formModalApi] = useModal({
	component: RoleForm,
	state: { refresh: () => emit('refresh') },
})

const handleAdd = () => {
	formModalApi.setState({ row: null, modules: props.modules })
	formModalApi.open()
}

const handleEdit = (row: RoleRow) => {
	formModalApi.setState({ row, modules: props.modules })
	formModalApi.open()
}

const handleDelete = (row: RoleRow) => {
	confirm({
		title: t('users.role.deleteTitle'),
		content: t('users.role.deleteContent', { name: row.role_name }),
		confirmText: t('common.actions.delete'),
		confirmType: 'error',
		onConfirm: async () => {
			await deleteRole({ role_id: row.role_id })
			emit('refresh')
		},
	})
}
</script>
