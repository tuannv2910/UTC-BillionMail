<template>
	<modal :title="isEdit ? $t('users.user.edit') : $t('users.user.add')" width="520">
		<bt-form ref="formRef" class="pt-8px" :model="form" :rules="rules">
			<n-form-item :label="$t('users.user.username')" path="username">
				<n-input v-model:value="form.username" :disabled="isEdit" :placeholder="$t('users.user.usernameHint')" />
			</n-form-item>
			<n-form-item :label="$t('users.user.email')" path="email">
				<n-input v-model:value="form.email" placeholder="user@example.com" />
			</n-form-item>
			<n-form-item v-if="!isEdit" :label="$t('users.user.password')" path="password">
				<n-input
					v-model:value="form.password"
					type="password"
					show-password-on="click"
					:placeholder="$t('users.user.passwordHint')" />
			</n-form-item>
			<n-form-item :label="$t('users.user.roles')" path="role_ids">
				<n-select v-model:value="form.role_ids" multiple :options="roleOptions" />
			</n-form-item>
			<n-form-item v-if="isEdit" :label="$t('users.user.status')">
				<n-switch v-model:value="form.status" :checked-value="1" :unchecked-value="0">
					<template #checked>{{ $t('users.user.active') }}</template>
					<template #unchecked>{{ $t('users.user.disabled') }}</template>
				</n-switch>
			</n-form-item>
		</bt-form>
	</modal>
</template>

<script lang="ts" setup>
import { FormRules } from 'naive-ui'
import { useModal } from '@/hooks/modal/useModal'
import { createUser, updateUser, type RoleRow, type UserRow } from '@/api/modules/users'

const { t } = useI18n()

const formRef = useTemplateRef('formRef')
const isEdit = ref(false)
const accountId = ref(0)
const roles = ref<RoleRow[]>([])

const form = reactive({
	username: '',
	email: '',
	password: '',
	status: 1,
	role_ids: [] as number[],
})

const roleOptions = computed(() =>
	roles.value.map(r => ({ label: r.role_name, value: r.role_id }))
)

const rules: FormRules = {
	username: {
		trigger: ['blur', 'input'],
		validator: () => {
			if (isEdit.value) return true
			if (!/^[A-Za-z0-9._-]{3,32}$/.test(form.username)) return new Error(t('users.user.usernameHint'))
			return true
		},
	},
	email: {
		trigger: 'blur',
		validator: () => {
			if (form.email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
				return new Error(t('users.user.emailInvalid'))
			}
			return true
		},
	},
	password: {
		trigger: ['blur', 'input'],
		validator: () => {
			if (!isEdit.value && form.password.length < 8) return new Error(t('users.user.passwordHint'))
			return true
		},
	},
	role_ids: {
		trigger: 'change',
		validator: () => (form.role_ids.length ? true : new Error(t('users.user.roleRequired'))),
	},
}

const [Modal, modalApi] = useModal({
	onChangeState: isOpen => {
		if (!isOpen) return
		const state = modalApi.getState<{ row: UserRow | null; roles: RoleRow[] }>()
		roles.value = state.roles || []
		isEdit.value = !!state.row
		accountId.value = state.row?.account_id || 0
		form.username = state.row?.username || ''
		form.email = state.row?.email || ''
		form.password = ''
		form.status = state.row?.status ?? 1
		form.role_ids = state.row?.roles.map(r => r.role_id) || []
	},
	onConfirm: async () => {
		await formRef.value?.validate()
		if (isEdit.value) {
			await updateUser({
				account_id: accountId.value,
				email: form.email,
				status: form.status,
				role_ids: form.role_ids,
			})
		} else {
			await createUser({
				username: form.username,
				email: form.email,
				password: form.password,
				role_ids: form.role_ids,
			})
		}
		modalApi.getState<{ refresh: () => void }>().refresh()
	},
})
</script>
