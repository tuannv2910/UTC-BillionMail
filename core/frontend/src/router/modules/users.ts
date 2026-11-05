import { RouteRecordRaw } from 'vue-router'
import { Layout } from '@/router/constant'

const route: RouteRecordRaw = {
	path: '/users',
	component: Layout,
	meta: {
		sort: 10,
		key: 'users',
		title: 'Users',
		titleKey: 'layout.menu.users',
	},
	children: [
		{
			path: '/users',
			name: 'Users',
			component: () => import('@/views/users/index.vue'),
		},
	],
}

export default route
