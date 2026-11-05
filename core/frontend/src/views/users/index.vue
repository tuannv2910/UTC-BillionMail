<template>
	<div class="p-24px">
		<n-tabs v-model:value="tab" type="line" animated>
			<n-tab-pane name="users" :tab="$t('users.tabs.users')">
				<user-table :roles="roles" />
			</n-tab-pane>
			<n-tab-pane name="roles" :tab="$t('users.tabs.roles')">
				<role-table :roles="roles" :modules="modules" :loading="rolesLoading" @refresh="loadRoles" />
			</n-tab-pane>
		</n-tabs>
	</div>
</template>

<script lang="ts" setup>
import { getRoleList, type RoleRow } from '@/api/modules/users'
import UserTable from './components/UserTable.vue'
import RoleTable from './components/RoleTable.vue'

const tab = ref('users')
const roles = ref<RoleRow[]>([])
const modules = ref<string[]>([])
const rolesLoading = ref(false)

const loadRoles = async () => {
	rolesLoading.value = true
	try {
		const res = await getRoleList()
		roles.value = res?.list || []
		modules.value = res?.modules || []
	} finally {
		rolesLoading.value = false
	}
}

loadRoles()
</script>
