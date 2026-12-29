<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  Database,
  FolderOpen,
  Download,
  Users,
  Search,
  Star,
  BookOpen,
  FileUp,
  PlusCircle,
  CheckCircle2,
  AlertCircle,
  Loader2,
  RefreshCw,
  ArrowRight,
  Wrench,
  Layers,
  UploadCloud,
  X
} from '@lucide/vue'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import type { DiscoveredDatabase } from './HeaderBar.vue'
import type { DatabaseRolesStatusView } from './DatabaseHubPanel.vue'
import {
  getMegaCatalog,
  importMegaDatabaseQuick,
  importPlayerGamesQuick,
  syncUserHomeGamesQuick,
  importLocalFileWithDialog,
  cancelActiveOperationSafe,
  type MegaSourceView,
  type MegaImportProgressView,
  type MegaImportResultView,
  type PlayerImportQuickResult,
  type DroppedFileResultView
} from '../utils/starterApi'

export type StarterDbSection = 'library' | 'players' | 'large-dbs' | 'local-files'

const props = defineProps<{
  initialSection?: StarterDbSection
  rolesStatus: DatabaseRolesStatusView | null
  discoveredDatabases: DiscoveredDatabase[]
  dbName?: string
  totalGames?: number
  lichessUsername?: string
  chessComUsername?: string
}>()

const emit = defineEmits<{
  (e: 'openDiscoveredBase', path: string): void
  (e: 'setDefaultDB', path: string): void
  (e: 'setReferenceDB', path: string, useForTree: boolean): void
  (e: 'openMyGames'): void
  (e: 'createDB'): void
  (e: 'importPGN'): void
  (e: 'openTwic'): void
  (e: 'openMegaCatalog'): void
  (e: 'openAdvancedHub'): void
  (e: 'openAcademy', tab?: 'career' | 'build-db' | 'editor'): void
  (e: 'resumeBoard'): void
  (e: 'databasesChanged', payload?: { openedPath?: string; summary?: string }): void
}>()

const activeSection = ref<StarterDbSection>(props.initialSection || 'library')

watch(() => props.initialSection, (next) => {
  if (next) {
    activeSection.value = next
  }
})

// Shared helpers
function normalizePath(p?: string): string {
  if (!p) return ''
  return p.replace(/\.(si4|sg4|sn4|pgn)$/i, '').trim()
}

function isDefaultPath(path: string): boolean {
  if (!props.rolesStatus?.defaultDbPath) return false
  return normalizePath(path) === normalizePath(props.rolesStatus.defaultDbPath)
}

function isActivePath(path: string): boolean {
  if (!props.rolesStatus?.activeDb?.basePath) return false
  return normalizePath(path) === normalizePath(props.rolesStatus.activeDb.basePath)
}

function isReferencePath(path: string): boolean {
  if (!props.rolesStatus?.referenceDbPath) return false
  return normalizePath(path) === normalizePath(props.rolesStatus.referenceDbPath)
}

function formatGameCount(count?: number): string {
  if (!count || count <= 0) return '0 games'
  if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M games`
  if (count >= 1000) return `${(count / 1000).toFixed(1)}k games`
  return `${count} ${count === 1 ? 'game' : 'games'}`
}

const hasSavedAccounts = computed(() => {
  return Boolean(props.lichessUsername?.trim() || props.chessComUsername?.trim())
})

// Tab 1: My Library
const librarySearch = ref('')
const filteredDatabases = computed(() => {
  const q = librarySearch.value.trim().toLowerCase()
  const list = props.discoveredDatabases || []
  if (!q) return list
  return list.filter(db => {
    const name = (db.name || '').toLowerCase()
    const cat = (db.category || '').toLowerCase()
    return name.includes(q) || cat.includes(q)
  })
})

// Tab 2: My Games & Any Player
const homeSyncMaxGames = ref(250)
const isSyncingHome = ref(false)
const homeSyncMessage = ref('')
const homeSyncError = ref('')

async function handleSyncMyGames() {
  if (isSyncingHome.value) return
  homeSyncError.value = ''
  homeSyncMessage.value = ''
  isSyncingHome.value = true
  try {
    const res = await syncUserHomeGamesQuick(Number(homeSyncMaxGames.value) || 250)
    homeSyncMessage.value = `Synced ${res.imported} new games to ${props.rolesStatus?.defaultDbName || 'My_Games'}${res.duplicatesSkipped > 0 ? ` (${res.duplicatesSkipped} duplicates skipped)` : ''}.`
    emit('databasesChanged', {
      openedPath: res.targetDbPath,
      summary: homeSyncMessage.value,
    })
  } catch (err: any) {
    homeSyncError.value = err?.message || String(err)
  } finally {
    isSyncingHome.value = false
  }
}

const playerPlatform = ref<'lichess' | 'chesscom'>(
  props.lichessUsername ? 'lichess' : props.chessComUsername ? 'chesscom' : 'lichess'
)
const playerUsername = ref('')
const playerMaxGames = ref(200)
const playerTargetMode = ref<'dedicated' | 'my_games' | 'active'>('dedicated')
const playerRatedOnly = ref(false)
const isImportingPlayer = ref(false)
const playerProgressMsg = ref('')
const playerImportError = ref('')
const playerImportResult = ref<PlayerImportQuickResult | null>(null)
const lastPlayerImportedName = ref('')

async function handleImportPlayer() {
  const user = playerUsername.value.trim()
  playerImportError.value = ''
  playerImportResult.value = null
  playerProgressMsg.value = ''

  if (!user) {
    playerImportError.value = `Enter a ${playerPlatform.value === 'lichess' ? 'Lichess' : 'Chess.com'} username.`
    return
  }

  if (playerTargetMode.value === 'active' && !props.dbName) {
    playerImportError.value = 'No database is currently open. Choose Dedicated player DB or open a database first.'
    return
  }

  let effectiveTargetMode: 'dedicated' | 'active' = 'dedicated'
  let dedicatedPath: string | undefined

  if (playerTargetMode.value === 'active') {
    effectiveTargetMode = 'active'
  } else if (playerTargetMode.value === 'my_games') {
    effectiveTargetMode = 'dedicated'
    if (props.rolesStatus?.defaultDbPath) {
      dedicatedPath = props.rolesStatus.defaultDbPath
    }
  }

  isImportingPlayer.value = true
  try {
    const res = await importPlayerGamesQuick({
      playerName: user,
      lichessUsername: playerPlatform.value === 'lichess' ? user : '',
      chessComUsername: playerPlatform.value === 'chesscom' ? user : '',
      targetMode: effectiveTargetMode,
      dedicatedPath,
      maxGames: Number(playerMaxGames.value),
      ratedOnly: playerRatedOnly.value,
      autoDeduplicate: true,
      createProfile: false,
    })
    playerImportResult.value = res
    lastPlayerImportedName.value = user
    emit('databasesChanged', {
      openedPath: res.targetDbPath,
      summary: `Imported ${res.imported} games for ${res.profileName || user}.`,
    })
  } catch (err: any) {
    playerImportError.value = err?.message || String(err)
  } finally {
    isImportingPlayer.value = false
    playerProgressMsg.value = ''
  }
}

// Tab 3: Large & Master Databases
const catalog = ref<MegaSourceView[]>([])
const catalogLoading = ref(false)
const onlyLatest = ref(true)
const providerFilter = ref<'all' | 'LumbrasGigaBase' | 'Lichess'>('all')
const megaMaxGames = ref(25000)
const megaMinElo = ref(0)
const autoSetReference = ref(true)

const isDownloadingMega = ref(false)
const activeMegaSourceId = ref('')
const megaProgress = ref<MegaImportProgressView | null>(null)
const megaResult = ref<MegaImportResultView | null>(null)
const megaError = ref('')

function isSourceLatest(s: MegaSourceView): boolean {
  if (s.isLatest === true) return true
  if (s.isLatest === false) return false
  if (typeof s.year === 'number') return s.year >= 2026
  return !s.id.includes('2025') && !s.id.includes('2020-2024')
}

const filteredCatalog = computed(() => {
  let list = catalog.value
  if (onlyLatest.value) {
    const latest = list.filter(isSourceLatest)
    if (latest.length > 0) list = latest
  }
  if (providerFilter.value === 'LumbrasGigaBase') {
    list = list.filter(s => s.provider === 'LumbrasGigaBase')
  } else if (providerFilter.value === 'Lichess') {
    list = list.filter(s => s.provider.startsWith('Lichess'))
  }
  return list
})

async function loadCatalog() {
  catalogLoading.value = true
  try {
    catalog.value = await getMegaCatalog()
  } catch (err) {
    console.error('Failed to load mega catalog:', err)
  } finally {
    catalogLoading.value = false
  }
}

async function handleDownloadMega(src: MegaSourceView) {
  if (isDownloadingMega.value) return
  megaError.value = ''
  megaResult.value = null
  megaProgress.value = null
  isDownloadingMega.value = true
  activeMegaSourceId.value = src.id
  try {
    const dbSlug = src.id.replace(/-/g, '_')
    const res = await importMegaDatabaseQuick({
      sourceId: src.id,
      maxGames: Number(megaMaxGames.value),
      minElo: Number(megaMinElo.value),
      createNewDatabase: dbSlug,
      setAsReference: autoSetReference.value,
    })
    megaResult.value = res
    emit('databasesChanged', {
      openedPath: res.databasePath,
      summary: res.cancelled
        ? `Download cancelled. Saved ${res.gamesImported} games.`
        : `Imported ${res.gamesImported} games from ${res.sourceName}.`,
    })
  } catch (err: any) {
    megaError.value = err?.message || String(err)
  } finally {
    isDownloadingMega.value = false
    activeMegaSourceId.value = ''
  }
}

async function handleCancelMega() {
  try {
    await cancelActiveOperationSafe()
  } catch {
    // Ignore cancel errors
  }
}

// Tab 4: Local Files & Archives
const fileInputRef = ref<HTMLInputElement | null>(null)
const isPickingLocalFile = ref(false)
const localFileResult = ref<DroppedFileResultView | null>(null)
const localFileError = ref('')

async function handlePickLocalFile() {
  localFileError.value = ''
  localFileResult.value = null
  isPickingLocalFile.value = true
  try {
    const res = await importLocalFileWithDialog()
    if (res) {
      localFileResult.value = res
      emit('databasesChanged', {
        openedPath: res.action === 'imported_book' ? undefined : res.path,
        summary: res.summary,
      })
    }
  } catch (err: any) {
    const msg = err?.message || String(err)
    if (msg.toLowerCase().includes('desktop')) {
      fileInputRef.value?.click()
    } else {
      localFileError.value = msg
    }
  } finally {
    isPickingLocalFile.value = false
  }
}

function handleBrowserFileSelected(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (file.name.toLowerCase().endsWith('.pgn')) {
    emit('importPGN')
  } else {
    localFileError.value = 'In browser mode, select a .pgn file (use the desktop app for .si4, .pgn.zst, .7z, .zip, and .bin).'
  }
}

const unsubscribers: (() => void)[] = []

onMounted(() => {
  loadCatalog()

  try {
    const unsubMega = EventsOn('megadb:progress', (data: MegaImportProgressView) => {
      if (data) megaProgress.value = data
    })
    if (typeof unsubMega === 'function') unsubscribers.push(unsubMega)
  } catch {
    // Ignore in test environment
  }

  try {
    const unsubOnline = EventsOn('online:fetch-progress', (data: any) => {
      if (data?.message) playerProgressMsg.value = String(data.message)
    })
    if (typeof unsubOnline === 'function') unsubscribers.push(unsubOnline)
  } catch {
    // Ignore in test environment
  }
})

onUnmounted(() => {
  for (const unsub of unsubscribers) {
    try {
      unsub()
    } catch {
      // Ignore cleanup errors
    }
  }
})
</script>

<template>
  <main class="starter-databases flex-1 overflow-y-auto min-h-0 bg-zinc-950/95 px-4 sm:px-6 lg:px-8 py-6">
    <div class="max-w-6xl mx-auto space-y-5">
      <!-- Header -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h1 class="text-xl sm:text-2xl font-bold text-zinc-100 tracking-tight">Databases &amp; Import Hub</h1>
          <p class="text-xs sm:text-sm text-zinc-400">
            Manage installed databases, sync your games or any player's games, download master archives, or import local files.
          </p>
        </div>
        <button
          type="button"
          class="self-start sm:self-auto px-3.5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
          @click="emit('resumeBoard')"
        >
          <span>Open Board</span>
          <ArrowRight class="w-3.5 h-3.5" />
        </button>
      </div>

      <!-- Top Roles Overview Strip -->
      <section class="grid grid-cols-1 md:grid-cols-3 gap-3">
        <!-- Personal DB -->
        <div class="rounded-2xl border border-zinc-800 bg-zinc-900/75 p-4 flex flex-col justify-between gap-3">
          <div class="space-y-1">
            <div class="flex items-center gap-1.5 text-[11px] font-bold uppercase tracking-wider text-amber-400">
              <Star class="w-3.5 h-3.5" />
              <span>Personal Games DB</span>
            </div>
            <div class="text-sm font-mono font-bold text-zinc-100 truncate">
              {{ props.rolesStatus?.defaultDbName || 'My_Games' }}
            </div>
            <p class="text-xs text-zinc-400">Editable database for your own games and annotations.</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-lg bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-xs font-semibold text-zinc-200 cursor-pointer transition-colors"
              @click="emit('openMyGames')"
            >
              Open
            </button>
            <button
              v-if="hasSavedAccounts"
              type="button"
              data-testid="hub-strip-sync-btn"
              :disabled="isSyncingHome"
              class="px-2.5 py-1.5 rounded-lg bg-amber-600 hover:bg-amber-500 disabled:opacity-60 text-xs font-semibold text-white flex items-center gap-1 cursor-pointer transition-colors"
              @click="handleSyncMyGames"
            >
              <Loader2 v-if="isSyncingHome" class="w-3 h-3 animate-spin" />
              <RefreshCw v-else class="w-3 h-3" />
              <span>Sync My Games</span>
            </button>
          </div>
        </div>

        <!-- Reference DB -->
        <div class="rounded-2xl border border-zinc-800 bg-zinc-900/75 p-4 flex flex-col justify-between gap-3">
          <div class="space-y-1">
            <div class="flex items-center gap-1.5 text-[11px] font-bold uppercase tracking-wider text-cyan-400">
              <BookOpen class="w-3.5 h-3.5" />
              <span>Opening Tree Reference DB</span>
            </div>
            <div class="text-sm font-mono font-bold text-zinc-100 truncate">
              {{ props.rolesStatus?.referenceDbName || 'Not set yet' }}
              <span v-if="props.rolesStatus?.referenceDb?.numGames" class="text-xs font-normal text-zinc-400">
                ({{ formatGameCount(props.rolesStatus.referenceDb.numGames) }})
              </span>
            </div>
            <p class="text-xs text-zinc-400">Queried automatically by the Opening Tree while you study.</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <button
              v-if="!props.rolesStatus?.referenceDbName"
              type="button"
              data-testid="hub-pick-master-btn"
              class="px-2.5 py-1.5 rounded-lg bg-cyan-600 hover:bg-cyan-500 text-xs font-semibold text-white cursor-pointer transition-colors"
              @click="activeSection = 'large-dbs'"
            >
              Pick a Master DB
            </button>
            <button
              v-else-if="props.rolesStatus?.referenceDbPath"
              type="button"
              class="px-2.5 py-1.5 rounded-lg bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-xs font-semibold text-zinc-200 cursor-pointer transition-colors"
              @click="emit('openDiscoveredBase', props.rolesStatus.referenceDbPath)"
            >
              Open Reference
            </button>
          </div>
        </div>

        <!-- Active DB -->
        <div class="rounded-2xl border border-zinc-800 bg-zinc-900/75 p-4 flex flex-col justify-between gap-3">
          <div class="space-y-1">
            <div class="flex items-center gap-1.5 text-[11px] font-bold uppercase tracking-wider text-emerald-400">
              <Database class="w-3.5 h-3.5" />
              <span>Active Workspace DB</span>
            </div>
            <div class="text-sm font-mono font-bold text-zinc-100 truncate">
              {{ props.dbName || 'No database open' }}
              <span v-if="props.dbName" class="text-xs font-normal text-zinc-400">
                ({{ formatGameCount(props.totalGames) }})
              </span>
            </div>
            <p class="text-xs text-zinc-400">Currently shown in the Game Browser and on the board.</p>
          </div>
          <div>
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-lg bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-xs font-semibold text-zinc-200 cursor-pointer transition-colors"
              @click="emit('resumeBoard')"
            >
              Open Board
            </button>
          </div>
        </div>
      </section>

      <!-- Section Tabs -->
      <nav class="flex flex-wrap items-center gap-1.5 border-b border-zinc-800 pb-2" aria-label="Database hub sections">
        <button
          type="button"
          data-testid="hub-tab-library"
          class="px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
          :class="activeSection === 'library' ? 'bg-emerald-600 text-white' : 'bg-zinc-900 text-zinc-300 hover:bg-zinc-800'"
          @click="activeSection = 'library'"
        >
          <Database class="w-3.5 h-3.5" />
          <span>My Library</span>
          <span class="text-[10px] opacity-80">({{ props.discoveredDatabases.length }})</span>
        </button>

        <button
          type="button"
          data-testid="hub-tab-players"
          class="px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
          :class="activeSection === 'players' ? 'bg-cyan-600 text-white' : 'bg-zinc-900 text-zinc-300 hover:bg-zinc-800'"
          @click="activeSection = 'players'"
        >
          <Users class="w-3.5 h-3.5" />
          <span>My Games &amp; Any Player</span>
        </button>

        <button
          type="button"
          data-testid="hub-tab-large-dbs"
          class="px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
          :class="activeSection === 'large-dbs' ? 'bg-blue-600 text-white' : 'bg-zinc-900 text-zinc-300 hover:bg-zinc-800'"
          @click="activeSection = 'large-dbs'"
        >
          <Download class="w-3.5 h-3.5" />
          <span>Large Databases</span>
        </button>

        <button
          type="button"
          data-testid="hub-tab-local-files"
          class="px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
          :class="activeSection === 'local-files' ? 'bg-amber-600 text-white' : 'bg-zinc-900 text-zinc-300 hover:bg-zinc-800'"
          @click="activeSection = 'local-files'"
        >
          <FolderOpen class="w-3.5 h-3.5" />
          <span>Local Files</span>
        </button>
      </nav>

      <!-- TAB 1: MY LIBRARY -->
      <section v-if="activeSection === 'library'" class="space-y-4">
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative flex-1 min-w-[220px]">
            <Search class="w-4 h-4 text-zinc-500 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              v-model="librarySearch"
              type="text"
              data-testid="db-hub-search"
              placeholder="Filter databases by name or category..."
              class="w-full pl-9 pr-3 py-2 rounded-xl bg-zinc-900 border border-zinc-800 text-xs text-zinc-100 placeholder-zinc-500 focus:outline-none focus:ring-1 focus:ring-emerald-500"
            />
          </div>
          <button
            type="button"
            class="px-3 py-2 rounded-xl bg-zinc-900 hover:bg-zinc-800 border border-zinc-800 text-xs font-semibold text-zinc-200 flex items-center gap-1.5 cursor-pointer"
            @click="emit('createDB')"
          >
            <PlusCircle class="w-3.5 h-3.5 text-emerald-400" />
            <span>New DB</span>
          </button>
        </div>

        <div v-if="filteredDatabases.length === 0" class="rounded-2xl border border-dashed border-zinc-800 bg-zinc-900/40 p-8 text-center space-y-3">
          <p class="text-sm text-zinc-300">No databases match yet.</p>
          <div class="flex flex-wrap items-center justify-center gap-2">
            <button
              type="button"
              class="px-3 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white text-xs font-semibold cursor-pointer"
              @click="activeSection = 'large-dbs'"
            >
              Download Large Databases
            </button>
            <button
              type="button"
              class="px-3 py-1.5 rounded-lg bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-semibold cursor-pointer"
              @click="activeSection = 'players'"
            >
              Import Player Games
            </button>
            <button
              type="button"
              class="px-3 py-1.5 rounded-lg bg-zinc-800 hover:bg-zinc-700 text-zinc-100 text-xs font-semibold cursor-pointer"
              @click="activeSection = 'local-files'"
            >
              Open Local File
            </button>
          </div>
        </div>

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-3">
          <article
            v-for="db in filteredDatabases"
            :key="db.basePath"
            :data-testid="`hub-db-row-${db.name}`"
            class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-4 flex flex-col justify-between gap-3"
          >
            <div class="space-y-1">
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0">
                  <h3 class="text-sm font-bold text-zinc-100 truncate">{{ db.name }}</h3>
                  <p class="text-[11px] text-zinc-400 truncate">
                    {{ db.category || 'Database' }} · {{ formatGameCount(db.numGames) }}
                    <span v-if="db.sizeStr"> · {{ db.sizeStr }}</span>
                  </p>
                </div>
                <div class="flex flex-wrap items-center gap-1 shrink-0">
                  <span v-if="isActivePath(db.basePath)" class="px-1.5 py-0.5 rounded bg-emerald-500/20 text-emerald-300 border border-emerald-500/40 text-[10px] font-semibold">
                    Active
                  </span>
                  <span v-if="isDefaultPath(db.basePath)" class="px-1.5 py-0.5 rounded bg-amber-500/20 text-amber-300 border border-amber-500/40 text-[10px] font-semibold">
                    Personal
                  </span>
                  <span v-if="isReferencePath(db.basePath)" class="px-1.5 py-0.5 rounded bg-cyan-500/20 text-cyan-300 border border-cyan-500/40 text-[10px] font-semibold">
                    Reference
                  </span>
                </div>
              </div>
              <p v-if="db.description" class="text-xs text-zinc-500 line-clamp-1">{{ db.description }}</p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                :data-testid="`hub-db-open-${db.name}`"
                class="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold cursor-pointer transition-colors"
                @click="emit('openDiscoveredBase', db.basePath)"
              >
                Open
              </button>
              <button
                type="button"
                :data-testid="`hub-db-set-ref-${db.name}`"
                :disabled="isReferencePath(db.basePath)"
                class="px-2.5 py-1.5 rounded-lg bg-zinc-950 hover:bg-zinc-800 disabled:opacity-50 border border-zinc-700 text-cyan-300 text-xs font-semibold cursor-pointer transition-colors"
                @click="emit('setReferenceDB', db.basePath, true)"
              >
                {{ isReferencePath(db.basePath) ? 'Reference DB' : 'Set Reference' }}
              </button>
              <button
                type="button"
                :data-testid="`hub-db-set-default-${db.name}`"
                :disabled="isDefaultPath(db.basePath)"
                class="px-2.5 py-1.5 rounded-lg bg-zinc-950 hover:bg-zinc-800 disabled:opacity-50 border border-zinc-700 text-amber-300 text-xs font-semibold cursor-pointer transition-colors"
                @click="emit('setDefaultDB', db.basePath)"
              >
                {{ isDefaultPath(db.basePath) ? 'Personal DB' : 'Set Personal' }}
              </button>
            </div>
          </article>
        </div>
      </section>

      <!-- TAB 2: MY GAMES & ANY PLAYER -->
      <section v-if="activeSection === 'players'" class="space-y-4">
        <div
          v-if="hasSavedAccounts"
          class="rounded-2xl border border-amber-500/30 bg-amber-950/20 p-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3"
        >
          <div class="space-y-0.5">
            <h2 class="text-sm font-bold text-zinc-100">Sync My Saved Accounts</h2>
            <p class="text-xs text-zinc-400">
              Configured:
              <span v-if="props.lichessUsername" class="font-mono text-zinc-200">Lichess: {{ props.lichessUsername }}</span>
              <span v-if="props.lichessUsername && props.chessComUsername"> · </span>
              <span v-if="props.chessComUsername" class="font-mono text-zinc-200">Chess.com: {{ props.chessComUsername }}</span>
            </p>
          </div>
          <div class="flex flex-wrap items-center gap-2 shrink-0">
            <select
              v-model.number="homeSyncMaxGames"
              class="px-2.5 py-1.5 rounded-lg bg-zinc-950 border border-zinc-800 text-xs text-zinc-200"
            >
              <option :value="100">100 games</option>
              <option :value="250">250 games</option>
              <option :value="500">500 games</option>
              <option :value="1000">1000 games</option>
            </select>
            <button
              type="button"
              data-testid="hub-sync-my-games-btn"
              :disabled="isSyncingHome"
              class="px-3.5 py-1.5 rounded-lg bg-amber-600 hover:bg-amber-500 disabled:opacity-60 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer"
              @click="handleSyncMyGames"
            >
              <Loader2 v-if="isSyncingHome" class="w-3.5 h-3.5 animate-spin" />
              <RefreshCw v-else class="w-3.5 h-3.5" />
              <span>Sync to My_Games</span>
            </button>
          </div>
        </div>

        <div v-if="homeSyncError" class="rounded-xl bg-rose-950/50 border border-rose-500/40 px-3 py-2 text-xs text-rose-200 flex items-center gap-2">
          <AlertCircle class="w-4 h-4 text-rose-400 shrink-0" />
          <span>{{ homeSyncError }}</span>
        </div>
        <div v-if="homeSyncMessage" data-testid="hub-sync-success" class="rounded-xl bg-emerald-950/40 border border-emerald-500/40 px-3 py-2 text-xs text-emerald-100 flex items-center gap-2">
          <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0" />
          <span>{{ homeSyncMessage }}</span>
        </div>

        <form class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-5 space-y-4" @submit.prevent="handleImportPlayer">
          <div>
            <h2 class="text-base font-bold text-zinc-100">Import Any Player</h2>
            <p class="text-xs text-zinc-400">
              Download recent games for your own account, a club opponent, or any Lichess or Chess.com username. Duplicates already in the target database are skipped automatically.
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <div class="inline-flex rounded-lg bg-zinc-950 border border-zinc-800 p-0.5">
              <button
                type="button"
                data-testid="hub-player-lichess-btn"
                class="px-3 py-1.5 rounded-md text-xs font-semibold cursor-pointer transition-colors"
                :class="playerPlatform === 'lichess' ? 'bg-cyan-600 text-white' : 'text-zinc-400 hover:text-zinc-200'"
                @click="playerPlatform = 'lichess'"
              >
                Lichess
              </button>
              <button
                type="button"
                data-testid="hub-player-chesscom-btn"
                class="px-3 py-1.5 rounded-md text-xs font-semibold cursor-pointer transition-colors"
                :class="playerPlatform === 'chesscom' ? 'bg-cyan-600 text-white' : 'text-zinc-400 hover:text-zinc-200'"
                @click="playerPlatform = 'chesscom'"
              >
                Chess.com
              </button>
            </div>

            <input
              v-model="playerUsername"
              type="text"
              data-testid="hub-player-username"
              :placeholder="playerPlatform === 'lichess' ? 'Lichess username' : 'Chess.com username'"
              class="flex-1 min-w-[200px] px-3 py-2 rounded-lg bg-zinc-950 border border-zinc-700 text-xs text-zinc-100 placeholder-zinc-500 focus:outline-none focus:ring-1 focus:ring-cyan-500"
            />
          </div>

          <div class="flex flex-wrap items-center gap-3">
            <label class="flex items-center gap-1.5 text-xs text-zinc-300">
              <span>Max games:</span>
              <select
                v-model.number="playerMaxGames"
                class="px-2.5 py-1.5 rounded-lg bg-zinc-950 border border-zinc-800 text-xs text-zinc-200"
              >
                <option :value="50">50</option>
                <option :value="200">200</option>
                <option :value="500">500</option>
                <option :value="1000">1000</option>
                <option :value="0">All</option>
              </select>
            </label>

            <label class="flex items-center gap-1.5 text-xs text-zinc-300">
              <span>Save to:</span>
              <select
                v-model="playerTargetMode"
                class="px-2.5 py-1.5 rounded-lg bg-zinc-950 border border-zinc-800 text-xs text-zinc-200"
              >
                <option value="dedicated">Dedicated player DB</option>
                <option value="my_games">My_Games (Personal DB)</option>
                <option value="active">Active DB{{ props.dbName ? ` (${props.dbName})` : '' }}</option>
              </select>
            </label>

            <label class="inline-flex items-center gap-1.5 text-xs text-zinc-300 cursor-pointer">
              <input v-model="playerRatedOnly" type="checkbox" class="rounded border-zinc-700 bg-zinc-950 text-cyan-500" />
              <span>Rated games only</span>
            </label>

            <button
              type="submit"
              data-testid="hub-player-submit"
              :disabled="isImportingPlayer"
              class="ml-auto px-4 py-2 rounded-lg bg-cyan-600 hover:bg-cyan-500 disabled:opacity-60 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer"
            >
              <Loader2 v-if="isImportingPlayer" class="w-3.5 h-3.5 animate-spin" />
              <Download v-else class="w-3.5 h-3.5" />
              <span>{{ isImportingPlayer ? 'Importing...' : 'Import Games' }}</span>
            </button>
          </div>

          <div v-if="playerProgressMsg" class="text-xs text-cyan-300">{{ playerProgressMsg }}</div>

          <div v-if="playerImportError" data-testid="hub-player-error" class="rounded-xl bg-rose-950/50 border border-rose-500/40 px-3 py-2 text-xs text-rose-200 flex items-center gap-2">
            <AlertCircle class="w-4 h-4 text-rose-400 shrink-0" />
            <span>{{ playerImportError }}</span>
          </div>

          <div v-if="playerImportResult" data-testid="hub-player-success" class="rounded-xl bg-emerald-950/40 border border-emerald-500/40 p-3 text-xs text-emerald-100 space-y-2">
            <div class="flex items-start gap-2">
              <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
              <span>
                Imported <strong>{{ playerImportResult.imported }}</strong> games for <strong>{{ playerImportResult.profileName || lastPlayerImportedName }}</strong>
                <span v-if="playerImportResult.duplicatesSkipped > 0"> ({{ playerImportResult.duplicatesSkipped }} duplicates skipped)</span>.
              </span>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button
                v-if="playerImportResult.targetDbPath"
                type="button"
                data-testid="hub-player-open-db-btn"
                class="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold cursor-pointer"
                @click="emit('openDiscoveredBase', playerImportResult.targetDbPath!)"
              >
                Open Imported DB
              </button>
              <button
                type="button"
                class="px-2.5 py-1 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-700 text-zinc-200 font-semibold cursor-pointer"
                @click="emit('openAcademy', 'build-db')"
              >
                Build Opponent Bot
              </button>
            </div>
          </div>
        </form>
      </section>

      <!-- TAB 3: LARGE & MASTER DATABASES -->
      <section v-if="activeSection === 'large-dbs'" class="space-y-4">
        <div class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-4 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <label class="inline-flex items-center gap-1.5 text-xs text-zinc-200 cursor-pointer mr-2">
              <input v-model="onlyLatest" type="checkbox" class="rounded border-zinc-700 bg-zinc-950 text-blue-500" />
              <span>Latest / 2026</span>
            </label>
            <button
              v-for="prov in [{ id: 'all', label: 'All' }, { id: 'LumbrasGigaBase', label: 'Lumbra\'s GigaBase' }, { id: 'Lichess', label: 'Lichess' }]"
              :key="prov.id"
              type="button"
              class="px-2.5 py-1 rounded-lg text-xs font-semibold cursor-pointer transition-colors"
              :class="providerFilter === prov.id ? 'bg-blue-600 text-white' : 'bg-zinc-950 text-zinc-400 hover:text-zinc-200 border border-zinc-800'"
              @click="providerFilter = prov.id as any"
            >
              {{ prov.label }}
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-3 text-xs text-zinc-300">
            <label class="flex items-center gap-1.5">
              <span>Limit:</span>
              <select v-model.number="megaMaxGames" class="px-2 py-1 rounded-lg bg-zinc-950 border border-zinc-800 text-xs text-zinc-200">
                <option :value="10000">10,000</option>
                <option :value="25000">25,000</option>
                <option :value="100000">100,000</option>
                <option :value="0">All games</option>
              </select>
            </label>
            <label class="flex items-center gap-1.5">
              <span>Min Elo:</span>
              <select v-model.number="megaMinElo" class="px-2 py-1 rounded-lg bg-zinc-950 border border-zinc-800 text-xs text-zinc-200">
                <option :value="0">Any</option>
                <option :value="2000">2000+</option>
                <option :value="2200">2200+</option>
                <option :value="2400">2400+</option>
              </select>
            </label>
            <label class="inline-flex items-center gap-1.5 cursor-pointer">
              <input v-model="autoSetReference" data-testid="hub-mega-auto-ref" type="checkbox" class="rounded border-zinc-700 bg-zinc-950 text-cyan-500" />
              <span>Set as Opening Tree Reference DB automatically</span>
            </label>
          </div>
        </div>

        <!-- Live Progress -->
        <div
          v-if="isDownloadingMega"
          class="rounded-2xl border border-blue-500/40 bg-blue-950/30 p-4 space-y-2"
        >
          <div class="flex items-center justify-between gap-2 text-xs text-blue-100">
            <div class="flex items-center gap-2 min-w-0">
              <Loader2 class="w-4 h-4 text-blue-400 animate-spin shrink-0" />
              <span class="font-semibold truncate">{{ megaProgress?.message || 'Downloading and importing...' }}</span>
            </div>
            <button
              type="button"
              class="px-2.5 py-1 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-700 text-zinc-200 font-semibold flex items-center gap-1 cursor-pointer shrink-0"
              @click="handleCancelMega"
            >
              <X class="w-3 h-3" />
              <span>Cancel</span>
            </button>
          </div>
          <div class="w-full h-2 rounded-full bg-zinc-950 overflow-hidden">
            <div
              class="h-full bg-blue-500 transition-all duration-200"
              :style="{ width: `${Math.max(4, Math.min(100, megaProgress?.percent || 5))}%` }"
            />
          </div>
          <div class="text-[11px] text-zinc-400 font-mono">
            Scanned: {{ megaProgress?.gamesScanned || 0 }} · Imported: {{ megaProgress?.gamesImported || 0 }}
          </div>
        </div>

        <div v-if="megaError" class="rounded-xl bg-rose-950/50 border border-rose-500/40 px-3 py-2 text-xs text-rose-200 flex items-center gap-2">
          <AlertCircle class="w-4 h-4 text-rose-400 shrink-0" />
          <span>{{ megaError }}</span>
        </div>

        <div v-if="megaResult" data-testid="hub-mega-success" class="rounded-xl bg-emerald-950/40 border border-emerald-500/40 p-3.5 text-xs text-emerald-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
          <div class="flex items-start gap-2">
            <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
            <span>
              Imported <strong>{{ megaResult.gamesImported }}</strong> games from <strong>{{ megaResult.sourceName }}</strong>.
              <span v-if="megaResult.autoWiredAsReference"> Wired automatically as your Opening Tree Reference DB.</span>
            </span>
          </div>
          <button
            type="button"
            class="self-start sm:self-auto px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold cursor-pointer shrink-0"
            @click="emit('resumeBoard')"
          >
            Open Board
          </button>
        </div>

        <div v-if="catalogLoading" class="py-8 text-center text-sm text-zinc-400">Loading catalog...</div>

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-3">
          <article
            v-for="src in filteredCatalog"
            :key="src.id"
            class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-4 flex flex-col justify-between gap-3"
          >
            <div class="space-y-1.5">
              <div class="flex items-start justify-between gap-2">
                <h3 class="text-sm font-bold text-zinc-100">{{ src.name }}</h3>
                <span class="px-2 py-0.5 rounded bg-zinc-950 border border-zinc-800 text-[10px] font-semibold text-zinc-300 shrink-0">
                  {{ src.category }}
                </span>
              </div>
              <p class="text-xs text-zinc-400">{{ src.description }}</p>
              <div class="flex flex-wrap items-center gap-3 text-[11px] font-mono text-zinc-500">
                <span>{{ src.sizeEstimate }}</span>
                <span>{{ src.gamesEstimate }}</span>
              </div>
            </div>

            <div>
              <button
                type="button"
                :data-testid="`hub-mega-download-${src.id}`"
                :disabled="isDownloadingMega"
                class="px-3.5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-60 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
                @click="handleDownloadMega(src)"
              >
                <Loader2 v-if="isDownloadingMega && activeMegaSourceId === src.id" class="w-3.5 h-3.5 animate-spin" />
                <Download v-else class="w-3.5 h-3.5" />
                <span>Download &amp; Import</span>
              </button>
            </div>
          </article>
        </div>

        <div class="flex flex-wrap items-center gap-2 pt-2">
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-800 text-xs font-semibold text-zinc-200 flex items-center gap-1.5 cursor-pointer"
            @click="emit('openTwic')"
          >
            <Download class="w-3.5 h-3.5 text-blue-400" />
            <span>Weekly TWIC Issues</span>
          </button>
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-800 text-xs font-semibold text-zinc-200 flex items-center gap-1.5 cursor-pointer"
            @click="emit('openMegaCatalog')"
          >
            <Layers class="w-3.5 h-3.5 text-cyan-400" />
            <span>Advanced Catalog &amp; Consolidate DBs</span>
          </button>
        </div>
      </section>

      <!-- TAB 4: LOCAL FILES & ARCHIVES -->
      <section v-if="activeSection === 'local-files'" class="space-y-4">
        <div class="rounded-2xl border border-dashed border-zinc-700 bg-zinc-900/60 p-6 flex flex-col items-center text-center gap-3">
          <div class="w-12 h-12 rounded-2xl bg-amber-500/15 border border-amber-500/30 flex items-center justify-center text-amber-400">
            <UploadCloud class="w-6 h-6" />
          </div>
          <div class="space-y-1">
            <h2 class="text-base font-bold text-zinc-100">Open or Import a Local File</h2>
            <p class="text-xs text-zinc-400 max-w-lg">
              Supports Scid databases (<code>.si4</code>), PGN files (<code>.pgn</code>), compressed archives (<code>.pgn.zst</code>, <code>.7z</code>, <code>.zip</code>), and Polyglot opening books (<code>.bin</code>). You can also drag and drop files anywhere onto the window.
            </p>
          </div>
          <button
            type="button"
            data-testid="hub-pick-local-file-btn"
            :disabled="isPickingLocalFile"
            class="px-4 py-2.5 rounded-xl bg-amber-600 hover:bg-amber-500 disabled:opacity-60 text-white text-sm font-semibold flex items-center gap-2 cursor-pointer transition-colors"
            @click="handlePickLocalFile"
          >
            <Loader2 v-if="isPickingLocalFile" class="w-4 h-4 animate-spin" />
            <FolderOpen v-else class="w-4 h-4" />
            <span>Choose Local File (.si4, .pgn, .pgn.zst, .7z, .zip, .bin)</span>
          </button>
          <input ref="fileInputRef" type="file" accept=".pgn" class="hidden" @change="handleBrowserFileSelected" />
        </div>

        <div v-if="localFileError" class="rounded-xl bg-rose-950/50 border border-rose-500/40 px-3 py-2 text-xs text-rose-200 flex items-center gap-2">
          <AlertCircle class="w-4 h-4 text-rose-400 shrink-0" />
          <span>{{ localFileError }}</span>
        </div>

        <div v-if="localFileResult" data-testid="hub-local-file-success" class="rounded-xl bg-emerald-950/40 border border-emerald-500/40 p-3 text-xs text-emerald-100 flex items-center justify-between gap-2">
          <div class="flex items-start gap-2">
            <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
            <span>{{ localFileResult.summary }}</span>
          </div>
          <button
            v-if="localFileResult.action !== 'imported_book'"
            type="button"
            class="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold cursor-pointer shrink-0"
            @click="emit('resumeBoard')"
          >
            Open Board
          </button>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <button
            type="button"
            class="rounded-2xl border border-zinc-800 bg-zinc-900/70 hover:bg-zinc-800/80 p-4 text-left space-y-1 cursor-pointer transition-colors"
            @click="emit('createDB')"
          >
            <PlusCircle class="w-5 h-5 text-emerald-400" />
            <div class="text-sm font-bold text-zinc-100">Create New Empty DB</div>
            <p class="text-xs text-zinc-400">Start a fresh Scid database for a tournament or study.</p>
          </button>

          <button
            type="button"
            class="rounded-2xl border border-zinc-800 bg-zinc-900/70 hover:bg-zinc-800/80 p-4 text-left space-y-1 cursor-pointer transition-colors"
            @click="emit('importPGN')"
          >
            <FileUp class="w-5 h-5 text-amber-400" />
            <div class="text-sm font-bold text-zinc-100">Paste PGN Text</div>
            <p class="text-xs text-zinc-400">Paste a single game or move list straight from your clipboard.</p>
          </button>

          <button
            type="button"
            class="rounded-2xl border border-zinc-800 bg-zinc-900/70 hover:bg-zinc-800/80 p-4 text-left space-y-1 cursor-pointer transition-colors"
            @click="emit('openAdvancedHub')"
          >
            <Wrench class="w-5 h-5 text-cyan-400" />
            <div class="text-sm font-bold text-zinc-100">Advanced Database Roles</div>
            <p class="text-xs text-zinc-400">Open the full workstation role manager and maintenance tools.</p>
          </button>
        </div>
      </section>
    </div>
  </main>
</template>
