import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import StarterTopBar from './StarterTopBar.vue'

describe('StarterTopBar.vue', () => {
  it('renders 5 primary tabs, active DB pill, and Pro Workstation switch', async () => {
    const wrapper = mount(StarterTopBar, {
      props: {
        activeTab: 'home',
        dbName: 'My_Games',
        totalGames: 1250,
        currentUITheme: 'dark',
        playerDisplayName: 'Chris',
      },
    })

    for (const id of ['home', 'play', 'learn', 'databases', 'analyze']) {
      expect(wrapper.find(`[data-testid="starter-tab-${id}"]`).exists()).toBe(true)
    }

    expect(wrapper.text()).toContain('My_Games')
    expect(wrapper.text()).toContain('1.3k')
    expect(wrapper.text()).toContain('Pro Workstation')

    await wrapper.find('[data-testid="starter-tab-play"]').trigger('click')
    expect(wrapper.emitted('selectTab')?.[0]).toEqual(['play'])

    await wrapper.find('[data-testid="switch-to-pro-btn"]').trigger('click')
    expect(wrapper.emitted('switchToPro')).toHaveLength(1)
  })
})
