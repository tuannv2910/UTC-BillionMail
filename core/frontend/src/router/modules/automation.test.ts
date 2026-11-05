import { describe, it, expect, vi } from 'vitest'

vi.mock('@/router/constant', () => ({
  Layout: () => Promise.resolve({ template: '<router-view />' }),
}))

import route from './automation'

describe('automation route', () => {
  it('has correct path', () => {
    expect(route.path).toBe('/automation')
  })

  it('has correct meta and is shown in the menu', () => {
    expect(route.meta).toMatchObject({
      sort: 3,
      key: 'automation',
      title: 'Automation',
      titleKey: 'layout.menu.automation',
      icon: 'i-mdi-refresh-auto',
    })
    expect(route.meta?.hidden).toBeFalsy()
  })

  it('has one child named Automation', () => {
    expect(route.children).toHaveLength(1)
    expect(route.children![0].name).toBe('Automation')
    expect(route.children![0].path).toBe('/automation')
  })
})
