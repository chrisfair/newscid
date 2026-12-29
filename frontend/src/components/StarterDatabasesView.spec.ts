import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import StarterDatabasesView from './StarterDatabasesView.vue'

const sampleDatabases = [
  {
    name: 'My_Games',
    basePath: '/data/My_Games',
    type: 'scid',
    category: 'User Databases',
    numGames: 120,
    description: 'Personal games',
    sizeStr: '40 KB',
    exists: true,
  },
  {
    name: 'Masters_2026',
    basePath: '/data/Masters_2026',
    type: 'scid',
    category: 'Master Databases',
    numGames: 350000,
    description: 'Master OTB archive',
    sizeStr: '120 MB',
    exists: true,
  },
]

const sampleRoles = {
  activeDb: { basePath: '/data/My_Games', name: 'My_Games', numGames: 120, description: 'Personal games' },
  defaultDbPath: '/data/My_Games',
  defaultDbName: 'My_Games',
  isActiveDefault: true,
  referenceDb: null,
  referenceDbPath: '',
  referenceDbName: '',
  useRefForTree: true,
  clipbasePath: '/data/Clipbase',
  isClipbase: false,
}

describe('StarterDatabasesView.vue', () => {
  beforeEach(() => {
    ;(window as any).go = {
      main: {
        App: {
          GetMegaDatabaseCatalog: vi.fn().mockResolvedValue([
            {
              id: 'lumbras-otb-2026',
              name: "Lumbra's GigaBase — OTB 2026 Release (Latest)",
              provider: 'LumbrasGigaBase',
              category: 'OTB Master',
              format: '7z-pgn',
              url: 'https://example.com/otb.7z',
              sizeEstimate: '127 MB (.7z)',
              gamesEstimate: '~350,000 OTB games',
              description: 'Latest 2026 OTB games.',
              supportsLimit: true,
              year: 2026,
              isLatest: true,
            },
          ]),
          ImportMegaDatabase: vi.fn().mockResolvedValue({
            sourceId: 'lumbras-otb-2026',
            sourceName: "Lumbra's GigaBase — OTB 2026 Release (Latest)",
            url: 'https://example.com/otb.7z',
            gamesScanned: 1000,
            gamesImported: 950,
            bytesDownloaded: 1024,
            databasePath: '/data/lumbras_otb_2026',
            durationMs: 250,
            autoWiredAsReference: true,
          }),
          SyncUserHomeGames: vi.fn().mockResolvedValue({
            profileName: 'Chris',
            totalDownloaded: 15,
            lichessGames: 15,
            chessComGames: 0,
            imported: 12,
            duplicatesSkipped: 3,
            targetDbPath: '/data/My_Games',
          }),
          ImportPlayerGames: vi.fn().mockResolvedValue({
            profileName: 'DrNykterstein',
            totalDownloaded: 20,
            lichessGames: 20,
            chessComGames: 0,
            imported: 18,
            duplicatesSkipped: 2,
            targetDbPath: '/data/DrNykterstein_Games',
          }),
          ImportLocalFileWithDialog: vi.fn().mockResolvedValue({
            action: 'imported_pgn',
            path: '/data/club_games',
            databaseName: 'club_games',
            gamesImported: 12,
            totalGames: 12,
            summary: 'Imported 12 games into new database club_games.',
          }),
          CancelActiveOperation: vi.fn().mockResolvedValue(undefined),
        },
      },
    }
  })

  it('renders roles strip, filters library, and emits database role actions', async () => {
    const wrapper = mount(StarterDatabasesView, {
      props: {
        rolesStatus: sampleRoles,
        discoveredDatabases: sampleDatabases,
        dbName: 'My_Games',
        totalGames: 120,
        lichessUsername: 'chris_lichess',
      },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Personal Games DB')
    expect(wrapper.text()).toContain('Opening Tree Reference DB')
    expect(wrapper.text()).toContain('Active Workspace DB')

    await wrapper.find('[data-testid="db-hub-search"]').setValue('Masters')
    expect(wrapper.find('[data-testid="hub-db-row-Masters_2026"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="hub-db-row-My_Games"]').exists()).toBe(false)

    await wrapper.find('[data-testid="hub-db-open-Masters_2026"]').trigger('click')
    expect(wrapper.emitted('openDiscoveredBase')?.[0]).toEqual(['/data/Masters_2026'])

    await wrapper.find('[data-testid="hub-db-set-ref-Masters_2026"]').trigger('click')
    expect(wrapper.emitted('setReferenceDB')?.[0]).toEqual(['/data/Masters_2026', true])
  })

  it('syncs saved user accounts and imports any player games', async () => {
    const wrapper = mount(StarterDatabasesView, {
      props: {
        initialSection: 'players',
        rolesStatus: sampleRoles,
        discoveredDatabases: sampleDatabases,
        dbName: 'My_Games',
        totalGames: 120,
        lichessUsername: 'chris_lichess',
      },
    })
    await flushPromises()

    await wrapper.find('[data-testid="hub-sync-my-games-btn"]').trigger('click')
    await flushPromises()
    expect((window as any).go.main.App.SyncUserHomeGames).toHaveBeenCalledWith(250)
    expect(wrapper.find('[data-testid="hub-sync-success"]').text()).toContain('Synced 12 new games')

    await wrapper.find('[data-testid="hub-player-username"]').setValue('DrNykterstein')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect((window as any).go.main.App.ImportPlayerGames).toHaveBeenCalledWith(expect.objectContaining({
      playerName: 'DrNykterstein',
      lichessUsername: 'DrNykterstein',
      targetMode: 'dedicated',
    }))
    expect(wrapper.find('[data-testid="hub-player-success"]').text()).toContain('Imported 18 games')

    await wrapper.find('[data-testid="hub-player-open-db-btn"]').trigger('click')
    expect(wrapper.emitted('openDiscoveredBase')?.[0]).toEqual(['/data/DrNykterstein_Games'])
  })

  it('downloads a large database and displays auto-wired Reference DB message', async () => {
    const wrapper = mount(StarterDatabasesView, {
      props: {
        initialSection: 'large-dbs',
        rolesStatus: sampleRoles,
        discoveredDatabases: sampleDatabases,
        dbName: 'My_Games',
        totalGames: 120,
      },
    })
    await flushPromises()

    await wrapper.find('[data-testid="hub-mega-download-lumbras-otb-2026"]').trigger('click')
    await flushPromises()

    expect((window as any).go.main.App.ImportMegaDatabase).toHaveBeenCalledWith(expect.objectContaining({
      sourceId: 'lumbras-otb-2026',
      setAsReference: true,
    }))
    expect(wrapper.find('[data-testid="hub-mega-success"]').text()).toContain('Wired automatically as your Opening Tree Reference DB')
    expect(wrapper.emitted('databasesChanged')).toHaveLength(1)
  })

  it('imports a local file via native dialog', async () => {
    const wrapper = mount(StarterDatabasesView, {
      props: {
        initialSection: 'local-files',
        rolesStatus: sampleRoles,
        discoveredDatabases: sampleDatabases,
        dbName: 'My_Games',
        totalGames: 120,
      },
    })
    await flushPromises()

    await wrapper.find('[data-testid="hub-pick-local-file-btn"]').trigger('click')
    await flushPromises()

    expect((window as any).go.main.App.ImportLocalFileWithDialog).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="hub-local-file-success"]').text()).toContain('club_games')
    expect(wrapper.emitted('databasesChanged')).toHaveLength(1)
  })
})
