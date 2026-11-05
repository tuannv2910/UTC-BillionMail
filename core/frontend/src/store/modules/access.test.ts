import { describe, it, expect, vi } from 'vitest'

vi.mock('@/api/modules/users', () => ({ getMe: vi.fn() }))

import { canAccessRoute } from './access'

const me = (modules: string[], is_admin = false) => ({
	account_id: 2,
	username: 'bob',
	email: '',
	is_admin,
	read_only: false,
	modules,
	roles: [],
})

describe('canAccessRoute', () => {
	it('allows everything without a profile', () => {
		expect(canAccessRoute(null, 'settings')).toBe(true)
	})

	it('allows admins everywhere', () => {
		expect(canAccessRoute(me([], true), 'users')).toBe(true)
	})

	it('maps menu keys to modules', () => {
		const marketer = me(['marketing', 'contacts'])
		expect(canAccessRoute(marketer, 'market')).toBe(true)
		expect(canAccessRoute(marketer, 'template')).toBe(true)
		expect(canAccessRoute(marketer, 'contacts')).toBe(true)
		expect(canAccessRoute(marketer, 'settings')).toBe(false)
		expect(canAccessRoute(marketer, 'users')).toBe(false)
	})

	it('allows keys that are not access-controlled', () => {
		expect(canAccessRoute(me([]), 'webmail')).toBe(true)
	})
})
