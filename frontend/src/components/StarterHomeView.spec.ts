import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import StarterHomeView from './StarterHomeView.vue'

const sampleDBs = [
  {
    name: 'My_Games',
    basePath: '/tmp/My_Games',
    type: 'scid',
    category: 'User Databases',
    numGames: 42,
    description: 'Personal games',
    sizeStr: '12 KB',
    exists: true,
  },
]

describe('StarterHomeView.vue', () => {
  beforeEach(() => {
    ;(window as any).go = {
      main: {
        App: {
          ImportPlayerGames: vi.fn().mockResolvedValue({
            profileName: 'DrNykterstein',
            totalDownloaded: 12,
            lichessGames: 12,
            chessComGames: 0,
            imported: 10,
            duplicatesSkipped: 2,
            targetDbPath: '/tmp/DrNykterstein_Games',
          }),
        },
      },
    }
  })

  it('renders greeting, 4 activity cards, and installed databases and emits actions', async () => {
    const wrapper = mount(StarterHomeView, {
      props: {
        dbName: 'My_Games',
        totalGames: 42,
        playerDisplayName: 'Chris',
        lichessUsername: 'chris_lichess',
        onboardingCompleted: false,
        discoveredDatabases: sampleDBs,
      },
    })

    expect(wrapper.text()).toContain('Welcome back, Chris')
    expect(wrapper.text()).toContain('Play a Game')
    expect(wrapper.text()).toContain('Learn & Train')
    expect(wrapper.text()).toContain('Import My Games or Any Player')
    expect(wrapper.text()).toContain('Master Databases & Local Files')

    await wrapper.find('[data-testid="home-play-academy-btn"]').trigger('click')
    expect(wrapper.emitted('openAcademy')?.[0]).toEqual(['career'])

    await wrapper.find('[data-testid="home-play-engine-btn"]').trigger('click')
    expect(wrapper.emitted('playVsEngine')).toHaveLength(1)

    await wrapper.find('[data-testid="home-tactics-btn"]').trigger('click')
    expect(wrapper.emitted('tacticsTrainer')).toHaveLength(1)

    await wrapper.find('[data-testid="home-mega-catalog-btn"]').trigger('click')
    expect(wrapper.emitted('openMegaCatalog')).toHaveLength(1)

    await wrapper.find('[data-testid="home-open-local-db-btn"]').trigger('click')
    expect(wrapper.emitted('openLocalDB')).toHaveLength(1)

    await wrapper.find('[data-testid="home-db-card-My_Games"]').trigger('click')
    expect(wrapper.emitted('openDiscoveredBase')?.[0]).toEqual(['/tmp/My_Games'])
  })

  it('validates empty username and imports games for any Lichess or Chess.com player', async () => {
    const wrapper = mount(StarterHomeView, {
      props: {
        dbName: 'My_Games',
        totalGames: 42,
        onboardingCompleted: true,
        discoveredDatabases: sampleDBs,
      },
    })

    // Empty username shows validation error
    await wrapper.find('form').trigger('submit')
    expect(wrapper.find('[data-testid="quick-import-error"]').exists()).toBe(true)

    // Submit Lichess player
    await wrapper.find('[data-testid="quick-import-username"]').setValue('DrNykterstein')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    const mockImport = (window as any).go.main.App.ImportPlayerGames
    expect(mockImport).toHaveBeenCalledWith(expect.objectContaining({
      playerName: 'DrNykterstein',
      lichessUsername: 'DrNykterstein',
      chessComUsername: '',
      targetMode: 'dedicated',
      maxGames: 200,
    }))

    expect(wrapper.find('[data-testid="quick-import-success"]').text()).toContain('Imported 10 games')
    expect(wrapper.emitted('playerGamesImported')?.[0]?.[0]).toMatchObject({
      username: 'DrNykterstein',
      platform: 'lichess',
      imported: 10,
      targetDbPath: '/tmp/DrNykterstein_Games',
    })

    await wrapper.find('[data-testid="quick-import-open-db-btn"]').trigger('click')
    expect(wrapper.emitted('openDiscoveredBase')?.[0]).toEqual(['/tmp/DrNykterstein_Games'])

    // Switch to Chess.com and submit
    await wrapper.find('[data-testid="quick-import-chesscom-btn"]').trigger('click')
    await wrapper.find('[data-testid="quick-import-username"]').setValue('Hikaru')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(mockImport).toHaveBeenLastCalledWith(expect.objectContaining({
      playerName: 'Hikaru',
      lichessUsername: '',
      chessComUsername: 'Hikaru',
    }))
  })

  it('shows engine or built-in coach status pill and Browse Classic Games shortcut', async () => {
    const wrapperEngine = mount(StarterHomeView, {
      props: {
        dbName: 'Classic_Master_Games',
        totalGames: 21,
        onboardingCompleted: true,
        discoveredDatabases: sampleDBs,
        engineName: 'Stockfish',
        classicDbPath: '/data/Classic_Master_Games',
      },
    })
    expect(wrapperEngine.find('[data-testid="home-engine-status"]').text()).toContain('Engine: Stockfish')
    await wrapperEngine.find('[data-testid="home-browse-classic-btn"]').trigger('click')
    expect(wrapperEngine.emitted('openDiscoveredBase')?.[0]).toEqual(['/data/Classic_Master_Games'])

    const wrapperCoach = mount(StarterHomeView, {
      props: {
        dbName: 'Classic_Master_Games',
        totalGames: 21,
        onboardingCompleted: true,
        discoveredDatabases: sampleDBs,
        usingBuiltInCoach: true,
      },
    })
    expect(wrapperCoach.find('[data-testid="home-engine-status"]').text()).toContain('Built-in Coach active')
  })
})
