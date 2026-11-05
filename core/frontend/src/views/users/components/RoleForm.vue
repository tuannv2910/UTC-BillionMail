<template>
	<modal :title="isEdit ? $t('users.role.edit') : $t('users.role.add')" width="560">
		<bt-form ref="formRef" class="pt-8px" :model="form" :rules="rules">
			<n-form-item :label="$t('users.role.name')" path="role_name">
				<n-input v-model:value="form.role_name" :disabled="isEdit" :placeholder="$t('users.role.nameHint')" />
			</n-form-item>
			<n-form-item :label="$t('users.role.description')">
				<n-input v-model:value="form.description" />
			</n-form-item>
			<n-form-item :label="$t('users.role.modules')" path="modules">
				<div class="flex flex-col gap-8px">
					<n-checkbox v-model:checked="allModules">{{ $t('users.modules.all') }}</n-checkbox>
					<n-checkbox-group v-if="!allModules" v-model:value="form.modules">
						<n-grid :cols="2" :y-gap="8">
							<n-gi v-for="m in modules" :key="m">
								<n-checkbox :value="m" :label="$t(`users.modules.${m}`)" />
							</n-gi>
						</n-grid>
					</n-checkbox-group>
				</div>
			</n-form-item>
			<n-form-item :label="$t('users.role.access')">
				<n-radio-group v-model:value="form.read_only">
					<n-radio :value="false">{{ $t('users.role.readWrite') }}</n-radio>
					<n-radio :value="true">{{ $t('users.role.readOnly') }}</n-radio>
				</n-radio-group>
			</n-form-item>
		</bt-form>
	</modal>
</template>

<script lang="ts" setup>
import { FormRules } from 'naive-ui'
import { useModal } from '@/hooks/modal/useModal'
import { createRole, updateRole, type RoleRow } from '@/api/modules/users'

const { t } = useI18n()

const formRef = useTemplateRef('formRef')
const isEdit = ref(false)
const roleId = ref(0)
const modules = ref<string[]>([])
const allModules = ref(false)

const form = reactive({
	role_name: '',
	description: '',
	modules: [] as string[],
	read_only: false,
})

const rules: FormRules = {
	role_name: {
		trigger: ['blur', 'input'],
		validator: () =>
			isEdit.value || /^[A-Za-z0-9_-]{2,32}$/.test(form.role_name) ? true : new Error(t('users.role.nameHint')),
	},
	modules: {
		trigger: 'change',
		validator: () => (allModules.value || form.modules.length ? true : new Error(t('users.role.modulesRequired'))),
	},
}

const [Modal, modalApi] = useModal({
	onChangeState: isOpen => {
		if (!isOpen) return
		const state = modalApi.getState<{ row: RoleRow | null; modules: string[] }>()
		modules.value = state.modules || []
		isEdit.value = !!state.row
		roleId.value = state.row?.role_id || 0
		form.role_name = state.row?.role_name || ''
		form.description = state.row?.description || ''
		allModules.value = !!state.row?.modules.includes('*')
		form.modules = (state.row?.modules || []).filter(m => m !== '*')
		form.read_only = !!state.row?.read_only
	},
	onConfirm: async () => {
		await formRef.value?.validate()
		const payload = {
			description: form.description,
			modules: allModules.value ? ['*'] : form.modules,
			read_only: form.read_only,
		}
		if (isEdit.value) {
			await updateRole({ role_id: roleId.value, ...payload })
		} else {
			await createRole({ role_name: form.role_name, ...payload })
		}
		modalApi.getState<{ refresh: () => void }>().refresh()
	},
})
</script>
