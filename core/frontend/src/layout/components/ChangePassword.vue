<template>
	<modal :title="$t('users.password.change')" width="440">
		<bt-form ref="formRef" class="pt-8px" :model="form" :rules="rules">
			<n-form-item :label="$t('users.password.current')" path="old_password">
				<n-input v-model:value="form.old_password" type="password" show-password-on="click" />
			</n-form-item>
			<n-form-item :label="$t('users.user.newPassword')" path="new_password">
				<n-input
					v-model:value="form.new_password"
					type="password"
					show-password-on="click"
					:placeholder="$t('users.user.passwordHint')" />
			</n-form-item>
			<n-form-item :label="$t('users.password.confirm')" path="confirm">
				<n-input v-model:value="form.confirm" type="password" show-password-on="click" />
			</n-form-item>
		</bt-form>
	</modal>
</template>

<script lang="ts" setup>
import { FormRules } from 'naive-ui'
import { useModal } from '@/hooks/modal/useModal'
import { changeOwnPassword } from '@/api/modules/users'
import router from '@/router'
import { useUserStore } from '@/store'
import { Message } from '@/utils'

const { t } = useI18n()
const userStore = useUserStore()

const formRef = useTemplateRef('formRef')
const form = reactive({ old_password: '', new_password: '', confirm: '' })

const rules: FormRules = {
	old_password: { required: true, trigger: 'blur', message: t('users.password.currentRequired') },
	new_password: {
		trigger: ['blur', 'input'],
		validator: () => (form.new_password.length >= 8 ? true : new Error(t('users.user.passwordHint'))),
	},
	confirm: {
		trigger: ['blur', 'input'],
		validator: () => (form.confirm === form.new_password ? true : new Error(t('users.password.mismatch'))),
	},
}

const [Modal] = useModal({
	onChangeState: isOpen => {
		if (isOpen) {
			form.old_password = ''
			form.new_password = ''
			form.confirm = ''
		}
	},
	onConfirm: async () => {
		await formRef.value?.validate()
		await changeOwnPassword({ old_password: form.old_password, new_password: form.new_password })
		// The server signs out every session of the account, this one included.
		Message.info(t('users.password.signInAgain'))
		userStore.resetLoginInfo()
		router.push('/login')
	},
})
</script>
