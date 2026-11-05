import { useAccessStore, useGlobalStore, useUserStore } from '@/store'
import { setLanguage } from '@/i18n'
import { clearPendingRequests } from '@/api'
import { menuList, routes } from '@/router/router'
import router from '@/router/router'
import loadingBar from '@/config/loadingBar'

// Route white list
const whitePathList = ['/login']

// Public pages that never use the admin session
const publicPathList = ['/portal']

router.beforeEach(async (to, from, next) => {
	loadingBar.start()

	clearPendingRequests()

	const globalStore = useGlobalStore()

	// Set the language
	try {
		await globalStore.getLang()
		setLanguage(globalStore.lang)
	} catch {
		setLanguage(globalStore.lang)
	}

	if (publicPathList.includes(to.path)) {
		next()
		return
	}

	// Check if the visited route (or one of its parents) is registered
	const routeExists = to.matched.length > 0 || routes.some(route => route.path === to.path)

	// If the route does not exist, go directly
	if (!routeExists) {
		next()
		return
	}

	const userStore = useUserStore()

	// User is logged in
	if (userStore.isLogin) {
		// If the visited route is in the white list, jump to the home page
		if (whitePathList.includes(to.path)) {
			next('/')
			return
		}
		// Keep accounts out of modules their roles do not grant
		const accessStore = useAccessStore()
		await accessStore.load(userStore.login.token)
		const key = String(to.matched[0]?.meta?.key || '')
		if (key && !accessStore.can(key)) {
			const first = menuList.find(
				item => item.meta && !item.meta.hidden && accessStore.can(String(item.meta.key || ''))
			)
			if (first && first.path !== to.path) {
				next(first.path)
				return
			}
		}
		next()
	} else if (whitePathList.includes(to.path)) {
		// If the visited route is in the white list, go directly
		next()
	} else {
		next('/login')
	}
})

router.afterEach(() => {
	loadingBar.finish()
})

export default router
