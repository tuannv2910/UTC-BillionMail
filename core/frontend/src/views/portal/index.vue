<template>
	<div class="portal">
		<div v-if="!signedIn" class="portal-card portal-login">
			<img class="w-64px mx-auto block" src="@/assets/images/logo.png" />
			<h2 class="text-center mt-12px mb-4px">{{ $t('portal.title') }}</h2>
			<p class="text-center text-desc mb-20px">{{ $t('portal.subtitle') }}</p>
			<n-form size="large" @submit.prevent="handleLogin">
				<n-form-item :show-label="false">
					<n-input v-model:value="login.email" :placeholder="$t('portal.email')" />
				</n-form-item>
				<n-form-item :show-label="false">
					<n-input
						v-model:value="login.password"
						type="password"
						show-password-on="click"
						:placeholder="$t('portal.password')"
						@keyup.enter="handleLogin" />
				</n-form-item>
				<n-button type="primary" block size="large" :loading="busy" @click="handleLogin">
					{{ $t('portal.signIn') }}
				</n-button>
			</n-form>
		</div>

		<div v-else class="portal-card portal-main">
			<div class="flex items-center justify-between mb-16px">
				<div>
					<div class="text-18px font-600">{{ info?.full_name || info?.email }}</div>
					<div class="text-desc">{{ info?.email }}</div>
				</div>
				<n-flex>
					<n-button tag="a" :href="info?.webmail || '/roundcube/'" target="_blank">
						{{ $t('portal.openWebmail') }}
					</n-button>
					<n-button @click="handleLogout">{{ $t('portal.signOut') }}</n-button>
				</n-flex>
			</div>

			<div v-if="info" class="mb-20px">
				<div class="text-13px text-desc mb-4px">
					{{ $t('portal.storage') }}: {{ getByteUnit(info.used_quota) }}
					<template v-if="info.quota > 0"> / {{ getByteUnit(info.quota) }}</template>
				</div>
				<n-progress
					v-if="info.quota > 0"
					type="line"
					:percentage="Math.min(100, Math.round((info.used_quota / info.quota) * 100))"
					:show-indicator="false" />
			</div>

			<n-tabs type="line" animated>
				<n-tab-pane name="autoreply" :tab="$t('portal.autoReply.tab')">
					<n-form label-placement="top" class="pt-8px">
						<n-form-item :label="$t('portal.autoReply.enable')">
							<n-switch v-model:value="autoReply.enabled" />
						</n-form-item>
						<template v-if="autoReply.enabled">
							<n-form-item :label="$t('portal.autoReply.subject')">
								<n-input v-model:value="autoReply.subject" :placeholder="$t('portal.autoReply.subjectHint')" />
							</n-form-item>
							<n-form-item :label="$t('portal.autoReply.body')">
								<n-input v-model:value="autoReply.body" type="textarea" :rows="6" />
							</n-form-item>
							<n-grid :cols="3" :x-gap="12">
								<n-gi>
									<n-form-item :label="$t('portal.autoReply.start')">
										<n-date-picker
											v-model:formatted-value="autoReply.start_date"
											value-format="yyyy-MM-dd"
											type="date"
											clearable
											class="w-full" />
									</n-form-item>
								</n-gi>
								<n-gi>
									<n-form-item :label="$t('portal.autoReply.end')">
										<n-date-picker
											v-model:formatted-value="autoReply.end_date"
											value-format="yyyy-MM-dd"
											type="date"
											clearable
											class="w-full" />
									</n-form-item>
								</n-gi>
								<n-gi>
									<n-form-item :label="$t('portal.autoReply.days')">
										<n-input-number v-model:value="autoReply.days" :min="1" :max="30" class="w-full" />
									</n-form-item>
								</n-gi>
							</n-grid>
							<div class="text-12px text-desc mb-12px">{{ $t('portal.autoReply.help') }}</div>
						</template>
						<n-button type="primary" :loading="busy" @click="saveAutoReply">
							{{ $t('common.actions.save') }}
						</n-button>
					</n-form>
				</n-tab-pane>

				<n-tab-pane name="forward" :tab="$t('portal.forward.tab')">
					<n-form label-placement="top" class="pt-8px">
						<n-form-item :label="$t('portal.forward.enable')">
							<n-switch v-model:value="forward.enabled" />
						</n-form-item>
						<n-form-item v-if="forward.enabled" :label="$t('portal.forward.to')">
							<n-dynamic-tags v-model:value="forward.to" :max="10" />
						</n-form-item>
						<div class="text-12px text-desc mb-12px">{{ $t('portal.forward.help') }}</div>
						<n-button type="primary" :loading="busy" @click="saveForward">
							{{ $t('common.actions.save') }}
						</n-button>
					</n-form>
				</n-tab-pane>

				<n-tab-pane name="password" :tab="$t('portal.password')">
					<n-form label-placement="top" class="pt-8px max-w-420px">
						<n-form-item :label="$t('users.password.current')">
							<n-input v-model:value="pwd.old_password" type="password" show-password-on="click" />
						</n-form-item>
						<n-form-item :label="$t('users.user.newPassword')">
							<n-input v-model:value="pwd.new_password" type="password" show-password-on="click" />
						</n-form-item>
						<n-form-item :label="$t('users.password.confirm')">
							<n-input v-model:value="pwd.confirm" type="password" show-password-on="click" />
						</n-form-item>
						<div class="text-12px text-desc mb-12px">{{ $t('portal.passwordRule') }}</div>
						<n-button type="primary" :loading="busy" @click="savePassword">
							{{ $t('users.password.change') }}
						</n-button>
					</n-form>
				</n-tab-pane>
			</n-tabs>
		</div>
	</div>
</template>

<script lang="ts" setup>
import { getByteUnit, Message } from '@/utils'
import {
	PortalAuthError,
	portalChangePassword,
	portalGetAutoReply,
	portalGetForward,
	portalInfo,
	portalLogin,
	portalSetAutoReply,
	portalSetForward,
	portalToken,
	type AutoReply,
	type Forward,
	type PortalInfo,
} from '@/api/modules/portal'

const { t } = useI18n()

const signedIn = ref(!!portalToken.get())
const busy = ref(false)
const info = ref<PortalInfo | null>(null)
const login = reactive({ email: '', password: '' })
const autoReply = reactive<AutoReply>({ enabled: false, subject: '', body: '', start_date: '', end_date: '', days: 1 })
const forward = reactive<Forward>({ enabled: false, to: [] })
const pwd = reactive({ old_password: '', new_password: '', confirm: '' })

const run = async (fn: () => Promise<unknown>, okMsg?: string) => {
	busy.value = true
	try {
		await fn()
		if (okMsg) Message.success(okMsg)
	} catch (e) {
		if (e instanceof PortalAuthError) {
			signedIn.value = false
			Message.warning(t('portal.sessionExpired'))
		}
	} finally {
		busy.value = false
	}
}

const loadAll = () =>
	run(async () => {
		info.value = await portalInfo()
		Object.assign(autoReply, await portalGetAutoReply())
		autoReply.start_date = autoReply.start_date || ''
		autoReply.end_date = autoReply.end_date || ''
		const f = await portalGetForward()
		forward.enabled = f.enabled
		forward.to = f.to || []
	})

const handleLogin = () =>
	run(async () => {
		const res = await portalLogin({ email: login.email.trim(), password: login.password })
		portalToken.set(res.token)
		login.password = ''
		signedIn.value = true
		await loadAll()
	})

const handleLogout = () => {
	portalToken.set('')
	signedIn.value = false
	info.value = null
}

const saveAutoReply = () =>
	run(
		() =>
			portalSetAutoReply({
				...autoReply,
				start_date: autoReply.start_date || '',
				end_date: autoReply.end_date || '',
			}),
		t('portal.saved')
	)

const saveForward = () => run(() => portalSetForward({ ...forward }), t('portal.saved'))

const savePassword = () => {
	if (pwd.new_password !== pwd.confirm) {
		Message.error(t('users.password.mismatch'))
		return
	}
	return run(async () => {
		// Older sessions are signed out; keep this one with the new token.
		const res = await portalChangePassword({ old_password: pwd.old_password, new_password: pwd.new_password })
		if (res?.token) portalToken.set(res.token)
		pwd.old_password = ''
		pwd.new_password = ''
		pwd.confirm = ''
	}, t('portal.passwordChanged'))
}

onMounted(() => {
	if (signedIn.value) loadAll()
})
</script>

<style lang="scss" scoped>
.portal {
	min-height: 100vh;
	display: flex;
	align-items: flex-start;
	justify-content: center;
	padding: 48px 16px;
	background: var(--color-bg-1, #f4f6f8);
}

.portal-card {
	width: 100%;
	background: var(--color-bg-2, #fff);
	border-radius: 12px;
	padding: 28px;
	box-shadow: 0 2px 12px rgb(0 0 0 / 6%);
}

.portal-login {
	max-width: 400px;
	margin-top: 8vh;
}

.portal-main {
	max-width: 760px;
}
</style>
