<template>
	<modal :title="$t('users.user.resetPasswordFor', { name: username })" width="440">
		<bt-form ref="formRef" class="pt-8px" :model="form" :rules="rules">
			<n-form-item :label="$t('users.user.newPassword')" path="password">
				<n-input
					v-model:value="form.password"
					type="password"
					show-password-on="click"
					:placeholder="$t('users.user.passwordHint')" />
			</n-form-item>
		</bt-form>
	</modal>
</template>

<script lang="ts" setup>
import { FormRules } from 'naive-ui'
import { useModal } from '@/hooks/modal/useModal'
import { resetUserPassword, type UserRow } from '@/api/modules/users'

const { t } = useI18n()

const formRef = useTemplateRef('formRef')
const accountId = ref(0)
const username = ref('')
const form = reactive({ password: '' })

const rules: FormRules = {
	password: {
		trigger: ['blur', 'input'],
		validator: () => (form.password.length >= 8 ? true : new Error(t('users.user.passwordHint'))),
	},
}

const [Modal, modalApi] = useModal({
	onChangeState: isOpen => {
		if (!isOpen) return
		const { row } = modalApi.getState<{ row: UserRow }>()
		accountId.value = row.account_id
		username.value = row.username
		form.password = ''
	},
	onConfirm: async () => {
		await formRef.value?.validate()
		await resetUserPassword({ account_id: accountId.value, password: form.password })
	},
})
</script>
