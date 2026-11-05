<template>
	<bt-table-layout>
		<template #toolsLeft>
			<n-button type="primary" @click="handleAdd">{{ $t('users.user.add') }}</n-button>
		</template>
		<template #toolsRight>
			<bt-search
				v-model:value="tableParams.keyword"
				:placeholder="$t('users.user.searchPlaceholder')"
				@search="getTableData(true)">
			</bt-search>
		</template>
		<template #table>
			<n-data-table :loading="loading" :columns="columns" :data="tableList"></n-data-table>
		</template>
		<template #pageRight>
			<bt-table-page
				v-model:page="tableParams.page"
				v-model:page-size="tableParams.page_size"
				:item-count="tableTotal"
				@refresh="getTableData">
			</bt-table-page>
		</template>
		<template #modal>
			<form-modal />
			<password-modal />
		</template>
	</bt-table-layout>
</template>

<script lang="tsx" setup>
import { DataTableColumns, NButton, NFlex, NTag } from 'naive-ui'
import { confirm, formatTime } from '@/utils'
import { useTableData } from '@/hooks/useTableData'
import { useModal } from '@/hooks/modal/useModal'
import { deleteUser, getUserList, type RoleRow, type UserRow } from '@/api/modules/users'
import UserForm from './UserForm.vue'
import PasswordForm from './PasswordForm.vue'

const props = defineProps<{ roles: RoleRow[] }>()

const { t } = useI18n()

const { tableParams, tableList, loading, tableTotal, getTableData } = useTableData<
	UserRow,
	{ page: number; page_size: number; keyword: string }
>({
	loading: true,
	immediate: true,
	params: { page: 1, page_size: 20, keyword: '' },
	fetchFn: getUserList,
})

const columns = ref<DataTableColumns<UserRow>>([
	{ key: 'username', title: t('users.user.username') },
	{ key: 'email', title: t('users.user.email'), render: row => row.email || '--' },
	{
		key: 'roles',
		title: t('users.user.roles'),
		render: row => (
			<NFlex size={4}>
				{row.roles.map(r => (
					<NTag size="small" type={r.role_name === 'admin' ? 'success' : 'default'} bordered={false}>
						{r.role_name}
					</NTag>
				))}
			</NFlex>
		),
	},
	{
		key: 'status',
		title: t('users.user.status'),
		render: row => (
			<NTag size="small" type={row.status === 1 ? 'success' : 'error'} bordered={false}>
				{row.status === 1 ? t('users.user.active') : t('users.user.disabled')}
			</NTag>
		),
	},
	{
		key: 'last_login_time',
		title: t('users.user.lastLogin'),
		render: row => (row.last_login_time ? formatTime(row.last_login_time) : '--'),
	},
	{
		title: t('common.columns.actions'),
		key: 'actions',
		align: 'right',
		width: 220,
		render: row => (
			<NFlex inline={true}>
				<NButton type="primary" text={true} onClick={() => handleEdit(row)}>
					{t('common.actions.edit')}
				</NButton>
				<NButton type="primary" text={true} onClick={() => handlePassword(row)}>
					{t('users.user.resetPassword')}
				</NButton>
				<NButton type="error" text={true} onClick={() => handleDelete(row)}>
					{t('common.actions.delete')}
				</NButton>
			</NFlex>
		),
	},
])

const [FormModal, formModalApi] = useModal({
	component: UserForm,
	state: { refresh: getTableData },
})

const [PasswordModal, passwordModalApi] = useModal({
	component: PasswordForm,
	state: {},
})

const handleAdd = () => {
	formModalApi.setState({ row: null, roles: props.roles })
	formModalApi.open()
}

const handleEdit = (row: UserRow) => {
	formModalApi.setState({ row, roles: props.roles })
	formModalApi.open()
}

const handlePassword = (row: UserRow) => {
	passwordModalApi.setState({ row })
	passwordModalApi.open()
}

const handleDelete = (row: UserRow) => {
	confirm({
		title: t('users.user.deleteTitle'),
		content: t('users.user.deleteContent', { name: row.username }),
		confirmText: t('common.actions.delete'),
		confirmType: 'error',
		onConfirm: async () => {
			await deleteUser({ account_id: row.account_id })
			getTableData()
		},
	})
}
</script>
