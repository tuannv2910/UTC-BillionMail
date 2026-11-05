import { RouteRecordRaw } from 'vue-router'
import { Layout } from '@/router/constant'

const route: RouteRecordRaw = {
	path: '/reports',
	component: Layout,
	meta: {
		sort: 5,
		key: 'reports',
		title: 'Reports',
		titleKey: 'layout.menu.reports',
	},
	children: [
		{
			path: '/reports',
			name: 'Reports',
			component: () => import('@/views/reports/index.vue'),
		},
	],
}

export default route
