import { defineStore } from 'pinia'
import { getMe, type MeInfo } from '@/api/modules/users'

// Menu route key (route.meta.key) -> backend access module.
export const routeModuleMap: Record<string, string> = {
	overview: 'overview',
	market: 'marketing',
	template: 'marketing',
	api: 'marketing',
	'video-outreach': 'marketing',
	contacts: 'contacts',
	domain: 'domains',
	mailbox: 'mailboxes',
	smtp: 'smtp',
	reports: 'reports',
	automation: 'automation',
	logs: 'logs',
	settings: 'settings',
	users: 'users',
}

/**
 * Whether the account may open the menu route with the given key.
 * Unknown keys and a missing profile (older backend) are allowed so that the
 * UI never locks everyone out; the backend still enforces access.
 */
export const canAccessRoute = (me: MeInfo | null, key: string) => {
	if (!me) return true
	if (me.is_admin) return true
	const module = routeModuleMap[key]
	if (!module) return true
	return me.modules.includes(module)
}

export default defineStore('AccessStore', () => {
	const me = ref<MeInfo | null>(null)
	const loadedToken = ref('')

	const load = async (token: string) => {
		if (loadedToken.value === token && me.value) return
		try {
			me.value = await getMe()
		} catch {
			me.value = null
		}
		loadedToken.value = token
	}

	const reset = () => {
		me.value = null
		loadedToken.value = ''
	}

	const can = (key: string) => canAccessRoute(me.value, key)

	return { me, load, reset, can }
})
