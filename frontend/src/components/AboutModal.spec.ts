import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import AboutModal from './AboutModal.vue'
import * as AppBindings from '../../wailsjs/go/main/App'

vi.mock('../../wailsjs/go/main/App', () => ({
  GetVersionInfo: vi.fn(),
}))

describe('AboutModal.vue', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(AppBindings.GetVersionInfo).mockResolvedValue({
      version: '2.3.0',
      gitCommit: 'abc1234',
      buildDate: '2026-12-25',
      channel: 'stable',
      goVersion: 'go1.27.5',
      platform: 'linux/amd64',
      compiler: 'gc',
    })
  })

  it('renders dialog semantics and backend version info', async () => {
    const wrapper = mount(AboutModal)
    await flushPromises()

    const dialog = wrapper.find('[role="dialog"]')
    expect(dialog.exists()).toBe(true)
    expect(dialog.attributes('aria-modal')).toBe('true')
    expect(wrapper.text()).toContain('v2.3.0')
    expect(wrapper.text()).toContain('abc1234')
    expect(wrapper.text()).toContain('go1.27.5')
  })

  it('closes on backdrop click and header close button', async () => {
    const wrapper = mount(AboutModal)
    await flushPromises()

    await wrapper.find('[role="dialog"]').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(1)

    await wrapper.find('button[aria-label="Close"]').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(2)
  })

  it('copies system info to clipboard', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })

    const wrapper = mount(AboutModal)
    await flushPromises()

    const copyBtn = wrapper.findAll('button').find(b => b.text().includes('Copy Info'))
    expect(copyBtn).toBeDefined()
    await copyBtn?.trigger('click')
    await flushPromises()

    expect(writeText).toHaveBeenCalledWith(expect.stringContaining('NewScid v2.3.0 (stable)'))
    expect(writeText).toHaveBeenCalledWith(expect.stringContaining('Commit: abc1234'))
    expect(wrapper.text()).toContain('Copied!')
  })
})
