import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import OpeningTreeModal from './OpeningTreeModal.vue'

vi.mock('../../wailsjs/go/main/App', () => ({
  GetPolyglotBooks: vi.fn().mockResolvedValue(['gm2600.bin']),
  QueryPolyglotBook: vi.fn().mockResolvedValue([]),
}))

describe('OpeningTreeModal.vue', () => {
  const treeData = {
    fen: 'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1',
    totalGames: 42,
    moves: [
      {
        move: 'e4',
        uci: 'e2e4',
        count: 30,
        whiteWins: 14,
        draws: 10,
        blackWins: 6,
        scorePct: 63.3,
      },
    ],
  }

  it('does not render when closed', () => {
    const wrapper = mount(OpeningTreeModal, {
      props: { isOpen: false, treeData },
    })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('renders dialog wrapping OpeningTree and hides pop-out button', () => {
    const wrapper = mount(OpeningTreeModal, {
      props: {
        isOpen: true,
        treeData,
        dbOpen: true,
        dbName: 'MasterDB',
        ecoCode: 'B90',
        openingName: 'Sicilian Najdorf',
      },
    })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Opening Tree & Repertoire Explorer')
    expect(wrapper.text()).toContain('B90')
    expect(wrapper.text()).toContain('Sicilian Najdorf')
    expect(wrapper.find('button[title="Open Dedicated Opening Tree Window (F3)"]').exists()).toBe(false)
  })

  it('forwards playMove, refresh, and closes on backdrop click', async () => {
    const wrapper = mount(OpeningTreeModal, {
      props: { isOpen: true, treeData, dbOpen: true },
    })

    await wrapper.find('tbody tr').trigger('click')
    expect(wrapper.emitted('playMove')).toEqual([['e2e4']])

    await wrapper.find('button[title="Refresh Opening Tree"]').trigger('click')
    expect(wrapper.emitted('refresh')).toBeTruthy()

    await wrapper.find('[role="dialog"]').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
