<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  Swords,
  GraduationCap,
  Download,
  Database,
  FolderOpen,
  FileUp,
  Globe,
  Bot,
  Target,
  BookOpen,
  ShieldAlert,
  Sparkles,
  UploadCloud,
  CheckCircle2,
  AlertCircle,
  Loader2,
  ArrowRight,
  SlidersHorizontal
} from '@lucide/vue'
import type { DiscoveredDatabase } from './HeaderBar.vue'
import { importPlayerGamesQuick, type PlayerImportQuickResult } from '../utils/starterApi'

const props = defineProps<{
  dbName?: string
  totalGames?: number
  playerDisplayName?: string
  lichessUsername?: string
  chessComUsername?: string
  onboardingCompleted?: boolean
  discoveredDatabases: DiscoveredDatabase[]
  engineName?: string
  usingBuiltInCoach?: boolean
  classicDbPath?: string
}>()

const emit = defineEmits<{
  (e: 'resumeBoard'): void
  (e: 'openMyGames'): void
  (e: 'openGettingStarted'): void
  (e: 'openAcademy', tab?: 'career' | 'build-db' | 'editor'): void
  (e: 'playVsEngine'): void
  (e: 'openPortal', platform?: 'lichess' | 'chesscom'): void
  (e: 'tacticsTrainer'): void
  (e: 'endgameTrainer'): void
  (e: 'openingTrainer'): void
  (e: 'blunderVault'): void
  (e: 'openMegaCatalog'): void
  (e: 'openTwic'): void
  (e: 'openLocalDB'): void
  (e: 'importPGN'): void
  (e: 'openDatabaseHub'): void
  (e: 'openDiscoveredBase', path: string): void
  (e: 'playerGamesImported', payload: {
    username: string
    platform: 'lichess' | 'chesscom'
    targetDbPath?: string
    imported: number
  }): void
  (e: 'switchToPro'): void
}>()

const importPlatform = ref<'lichess' | 'chesscom'>(
  props.lichessUsername ? 'lichess' : props.chessComUsername ? 'chesscom' : 'lichess'
)
const importUsername = ref(
  importPlatform.value === 'lichess'
    ? (props.lichessUsername || '')
    : (props.chessComUsername || '')
)
const importMaxGames = ref(200)
const importTargetMode = ref<'dedicated' | 'active'>('dedicated')
const isImporting = ref(false)
const importError = ref('')
const importResult = ref<PlayerImportQuickResult | null>(null)
const lastImportedUsername = ref('')

watch(importPlatform, (next) => {
  if (!importUsername.value.trim()) {
    importUsername.value = next === 'lichess' ? (props.lichessUsername || '') : (props.chessComUsername || '')
  }
})

const recentDatabases = computed(() => {
  return (props.discoveredDatabases || []).slice(0, 6)
})

const resolvedClassicPath = computed(() => {
  if (props.classicDbPath) return props.classicDbPath
  const found = (props.discoveredDatabases || []).find(d => d.name === 'Classic_Master_Games')
  return found?.basePath || ''
})

function formatGameCount(count?: number): string {
  if (!count || count <= 0) return '0 games'
  if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M games`
  if (count >= 1000) return `${(count / 1000).toFixed(1)}k games`
  return `${count} ${count === 1 ? 'game' : 'games'}`
}

async function handleQuickImport() {
  const user = importUsername.value.trim()
  importError.value = ''
  importResult.value = null

  if (!user) {
    importError.value = `Enter a ${importPlatform.value === 'lichess' ? 'Lichess' : 'Chess.com'} username first.`
    return
  }

  if (importTargetMode.value === 'active' && !props.dbName) {
    importError.value = 'No database is currently open. Switch to Dedicated player DB or open a database first.'
    return
  }

  isImporting.value = true
  try {
    const res = await importPlayerGamesQuick({
      playerName: user,
      lichessUsername: importPlatform.value === 'lichess' ? user : '',
      chessComUsername: importPlatform.value === 'chesscom' ? user : '',
      targetMode: importTargetMode.value,
      maxGames: Number(importMaxGames.value) || 200,
      autoDeduplicate: true,
      createProfile: false,
    })
    importResult.value = res
    lastImportedUsername.value = user
    emit('playerGamesImported', {
      username: user,
      platform: importPlatform.value,
      targetDbPath: res.targetDbPath,
      imported: res.imported,
    })
  } catch (err: any) {
    importError.value = err?.message || String(err)
  } finally {
    isImporting.value = false
  }
}
</script>

<template>
  <main class="starter-home flex-1 overflow-y-auto min-h-0 bg-zinc-950/95 px-4 sm:px-6 lg:px-8 py-6">
    <div class="max-w-6xl mx-auto space-y-6">
      <!-- Welcome / Continue Bar -->
      <section class="rounded-2xl border border-zinc-800 bg-zinc-900/80 p-5 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
        <div class="space-y-1.5 min-w-0">
          <h1 class="text-xl sm:text-2xl font-bold text-zinc-100 tracking-tight">
            {{ props.playerDisplayName ? `Welcome back, ${props.playerDisplayName}` : 'Welcome to NewScid' }}
          </h1>
          <p class="text-sm text-zinc-400">
            Play rated personalities, work through lessons, download master databases, or pull in games from Lichess and Chess.com.
          </p>
          <div class="flex flex-wrap items-center gap-2 pt-1 text-xs">
            <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-zinc-950 border border-zinc-800 text-zinc-300 font-mono">
              <Database class="w-3.5 h-3.5 text-emerald-400" />
              <span v-if="props.dbName">Active: {{ props.dbName }} ({{ formatGameCount(props.totalGames) }})</span>
              <span v-else>No database open yet</span>
            </span>
            <span
              v-if="props.engineName"
              data-testid="home-engine-status"
              class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-emerald-950/50 border border-emerald-500/35 text-emerald-200 font-medium"
            >
              Engine: {{ props.engineName }}
            </span>
            <span
              v-else-if="props.usingBuiltInCoach"
              data-testid="home-engine-status"
              class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-cyan-950/50 border border-cyan-500/35 text-cyan-200 font-medium"
            >
              Built-in Coach active (offline ready)
            </span>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <button
            type="button"
            data-testid="home-resume-board-btn"
            class="px-3.5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
            @click="emit('resumeBoard')"
          >
            <span>Open Board</span>
            <ArrowRight class="w-3.5 h-3.5" />
          </button>

          <button
            v-if="resolvedClassicPath"
            type="button"
            data-testid="home-browse-classic-btn"
            class="px-3.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-zinc-200 text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
            @click="emit('openDiscoveredBase', resolvedClassicPath)"
          >
            <BookOpen class="w-3.5 h-3.5 text-cyan-400" />
            <span>Browse Classic Games</span>
          </button>

          <button
            type="button"
            data-testid="home-open-my-games-btn"
            class="px-3.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-zinc-200 text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
            @click="emit('openMyGames')"
          >
            <FolderOpen class="w-3.5 h-3.5 text-amber-400" />
            <span>Open My_Games</span>
          </button>

          <button
            v-if="!props.onboardingCompleted"
            type="button"
            data-testid="home-setup-wizard-btn"
            class="px-3.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-emerald-500/40 text-emerald-300 text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
            @click="emit('openGettingStarted')"
          >
            <Sparkles class="w-3.5 h-3.5" />
            <span>Quick Setup Wizard</span>
          </button>
        </div>
      </section>

      <!-- 2x2 Main Activity Grid -->
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <!-- Card 1: Play a Game -->
        <article class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-5 flex flex-col justify-between gap-4">
          <div class="space-y-2">
            <div class="flex items-center gap-2.5">
              <div class="w-9 h-9 rounded-xl bg-amber-500/15 border border-amber-500/30 flex items-center justify-center text-amber-400 shrink-0">
                <Swords class="w-5 h-5" />
              </div>
              <div>
                <h2 class="text-base font-bold text-zinc-100">Play a Game</h2>
                <p class="text-xs text-zinc-400">Face calibrated personalities from beginner through master, an engine, or someone from your database.</p>
              </div>
            </div>
          </div>

          <div class="space-y-2.5">
            <button
              type="button"
              data-testid="home-play-academy-btn"
              class="w-full px-4 py-2.5 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-sm font-semibold flex items-center justify-between cursor-pointer transition-colors"
              @click="emit('openAcademy', 'career')"
            >
              <span>Play Academy Personalities (6 Tiers)</span>
              <ArrowRight class="w-4 h-4" />
            </button>

            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
              <button
                type="button"
                data-testid="home-play-engine-btn"
                class="px-3 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-colors"
                @click="emit('playVsEngine')"
              >
                <Bot class="w-3.5 h-3.5 text-emerald-400" />
                <span>Play Engine</span>
              </button>
              <button
                type="button"
                data-testid="home-build-opponent-btn"
                class="px-3 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-colors"
                @click="emit('openAcademy', 'build-db')"
              >
                <Database class="w-3.5 h-3.5 text-cyan-400" />
                <span>Bot from DB</span>
              </button>
              <button
                type="button"
                data-testid="home-play-online-btn"
                class="px-3 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-colors"
                @click="emit('openPortal', 'lichess')"
              >
                <Globe class="w-3.5 h-3.5 text-blue-400" />
                <span>Play Online</span>
              </button>
            </div>
          </div>
        </article>

        <!-- Card 2: Learn & Train -->
        <article class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-5 flex flex-col justify-between gap-4">
          <div class="space-y-2">
            <div class="flex items-center gap-2.5">
              <div class="w-9 h-9 rounded-xl bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center text-emerald-400 shrink-0">
                <GraduationCap class="w-5 h-5" />
              </div>
              <div>
                <h2 class="text-base font-bold text-zinc-100">Learn &amp; Train</h2>
                <p class="text-xs text-zinc-400">Guided lessons, tactics puzzles, endgames, opening drills, and review of your own mistakes.</p>
              </div>
            </div>
          </div>

          <div class="space-y-2.5">
            <button
              type="button"
              data-testid="home-learn-academy-btn"
              class="w-full px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-sm font-semibold flex items-center justify-between cursor-pointer transition-colors"
              @click="emit('openAcademy', 'career')"
            >
              <span>Open Chess Academy Lessons</span>
              <ArrowRight class="w-4 h-4" />
            </button>

            <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
              <button
                type="button"
                data-testid="home-tactics-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-colors"
                @click="emit('tacticsTrainer')"
              >
                <Target class="w-3.5 h-3.5 text-amber-400" />
                <span>Tactics</span>
              </button>
              <button
                type="button"
                data-testid="home-endgame-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-colors"
                @click="emit('endgameTrainer')"
              >
                <Sparkles class="w-3.5 h-3.5 text-purple-400" />
                <span>Endgames</span>
              </button>
              <button
                type="button"
                data-testid="home-openings-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-colors"
                @click="emit('openingTrainer')"
              >
                <BookOpen class="w-3.5 h-3.5 text-cyan-400" />
                <span>Openings</span>
              </button>
              <button
                type="button"
                data-testid="home-blunders-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-colors"
                @click="emit('blunderVault')"
              >
                <ShieldAlert class="w-3.5 h-3.5 text-rose-400" />
                <span>Blunders</span>
              </button>
            </div>
          </div>
        </article>

        <!-- Card 3: Inline Quick Player Import -->
        <article class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-5 flex flex-col justify-between gap-4">
          <div class="flex items-center gap-2.5">
            <div class="w-9 h-9 rounded-xl bg-cyan-500/15 border border-cyan-500/30 flex items-center justify-center text-cyan-400 shrink-0">
              <Download class="w-5 h-5" />
            </div>
            <div>
              <h2 class="text-base font-bold text-zinc-100">Import My Games or Any Player</h2>
              <p class="text-xs text-zinc-400">Pull recent games for your own account, a club opponent, or any Lichess / Chess.com username.</p>
            </div>
          </div>

          <form class="space-y-3" @submit.prevent="handleQuickImport">
            <div class="flex flex-wrap items-center gap-2">
              <div class="inline-flex rounded-lg bg-zinc-950 border border-zinc-800 p-0.5">
                <button
                  type="button"
                  data-testid="quick-import-lichess-btn"
                  class="px-2.5 py-1 rounded-md text-xs font-semibold cursor-pointer transition-colors"
                  :class="importPlatform === 'lichess' ? 'bg-cyan-600 text-white' : 'text-zinc-400 hover:text-zinc-200'"
                  @click="importPlatform = 'lichess'"
                >
                  Lichess
                </button>
                <button
                  type="button"
                  data-testid="quick-import-chesscom-btn"
                  class="px-2.5 py-1 rounded-md text-xs font-semibold cursor-pointer transition-colors"
                  :class="importPlatform === 'chesscom' ? 'bg-cyan-600 text-white' : 'text-zinc-400 hover:text-zinc-200'"
                  @click="importPlatform = 'chesscom'"
                >
                  Chess.com
                </button>
              </div>

              <input
                v-model="importUsername"
                type="text"
                data-testid="quick-import-username"
                :placeholder="importPlatform === 'lichess' ? 'Lichess username (e.g. DrNykterstein)' : 'Chess.com username (e.g. Hikaru)'"
                class="flex-1 min-w-[170px] px-3 py-1.5 rounded-lg bg-zinc-950 border border-zinc-700 text-xs text-zinc-100 placeholder-zinc-500 focus:outline-none focus:ring-1 focus:ring-cyan-500"
              />
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <select
                v-model.number="importMaxGames"
                data-testid="quick-import-max-games"
                class="px-2.5 py-1.5 rounded-lg bg-zinc-950 border border-zinc-800 text-xs text-zinc-200 focus:outline-none focus:ring-1 focus:ring-cyan-500"
              >
                <option :value="50">50 games</option>
                <option :value="200">200 games</option>
                <option :value="500">500 games</option>
                <option :value="1000">1000 games</option>
              </select>

              <select
                v-model="importTargetMode"
                data-testid="quick-import-target-mode"
                class="px-2.5 py-1.5 rounded-lg bg-zinc-950 border border-zinc-800 text-xs text-zinc-200 focus:outline-none focus:ring-1 focus:ring-cyan-500"
              >
                <option value="dedicated">Dedicated player DB</option>
                <option value="active">Active DB{{ props.dbName ? ` (${props.dbName})` : '' }}</option>
              </select>

              <button
                type="submit"
                data-testid="quick-import-submit"
                :disabled="isImporting"
                class="ml-auto px-3.5 py-1.5 rounded-lg bg-cyan-600 hover:bg-cyan-500 disabled:opacity-60 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-colors"
              >
                <Loader2 v-if="isImporting" class="w-3.5 h-3.5 animate-spin" />
                <Download v-else class="w-3.5 h-3.5" />
                <span>{{ isImporting ? 'Importing...' : 'Import Games' }}</span>
              </button>
            </div>
          </form>

          <div
            v-if="importError"
            data-testid="quick-import-error"
            class="rounded-xl bg-rose-950/50 border border-rose-500/40 px-3 py-2 text-xs text-rose-200 flex items-start gap-2"
          >
            <AlertCircle class="w-4 h-4 text-rose-400 shrink-0 mt-0.5" />
            <span>{{ importError }}</span>
          </div>

          <div
            v-if="importResult"
            data-testid="quick-import-success"
            class="rounded-xl bg-emerald-950/40 border border-emerald-500/40 px-3 py-2.5 text-xs text-emerald-100 space-y-2"
          >
            <div class="flex items-start gap-2">
              <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
              <span>
                Imported <strong>{{ importResult.imported }}</strong> games for <strong>{{ importResult.profileName || lastImportedUsername }}</strong>
                <span v-if="importResult.duplicatesSkipped > 0"> ({{ importResult.duplicatesSkipped }} duplicates skipped)</span>.
              </span>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button
                v-if="importResult.targetDbPath"
                type="button"
                data-testid="quick-import-open-db-btn"
                class="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold cursor-pointer transition-colors"
                @click="emit('openDiscoveredBase', importResult.targetDbPath!)"
              >
                Open Imported DB
              </button>
              <button
                type="button"
                data-testid="quick-import-build-bot-btn"
                class="px-2.5 py-1 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-700 text-zinc-200 font-semibold cursor-pointer transition-colors"
                @click="emit('openAcademy', 'build-db')"
              >
                Build Opponent Bot
              </button>
            </div>
          </div>
        </article>

        <!-- Card 4: Master Databases & Local Files -->
        <article class="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-5 flex flex-col justify-between gap-4">
          <div class="flex items-center gap-2.5">
            <div class="w-9 h-9 rounded-xl bg-blue-500/15 border border-blue-500/30 flex items-center justify-center text-blue-400 shrink-0">
              <Database class="w-5 h-5" />
            </div>
            <div>
              <h2 class="text-base font-bold text-zinc-100">Master Databases &amp; Local Files</h2>
              <p class="text-xs text-zinc-400">Grab large master archives, weekly TWIC issues, or open databases already on your disk.</p>
            </div>
          </div>

          <div class="space-y-2.5">
            <button
              type="button"
              data-testid="home-mega-catalog-btn"
              class="w-full px-4 py-2.5 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-sm font-semibold flex items-center justify-between cursor-pointer transition-colors"
              @click="emit('openMegaCatalog')"
            >
              <span>Download Master / Mega Databases</span>
              <ArrowRight class="w-4 h-4" />
            </button>

            <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
              <button
                type="button"
                data-testid="home-twic-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1 cursor-pointer transition-colors"
                @click="emit('openTwic')"
              >
                <Download class="w-3.5 h-3.5 text-blue-400" />
                <span>TWIC</span>
              </button>
              <button
                type="button"
                data-testid="home-open-local-db-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1 cursor-pointer transition-colors"
                @click="emit('openLocalDB')"
              >
                <FolderOpen class="w-3.5 h-3.5 text-emerald-400" />
                <span>Open DB</span>
              </button>
              <button
                type="button"
                data-testid="home-import-pgn-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1 cursor-pointer transition-colors"
                @click="emit('importPGN')"
              >
                <FileUp class="w-3.5 h-3.5 text-amber-400" />
                <span>Import PGN</span>
              </button>
              <button
                type="button"
                data-testid="home-db-hub-btn"
                class="px-2.5 py-2 rounded-xl bg-zinc-950 hover:bg-zinc-800 border border-zinc-800 text-zinc-200 text-xs font-medium flex items-center justify-center gap-1 cursor-pointer transition-colors"
                @click="emit('openDatabaseHub')"
              >
                <Database class="w-3.5 h-3.5 text-cyan-400" />
                <span>DB Roles</span>
              </button>
            </div>

            <div class="rounded-xl border border-dashed border-zinc-700 bg-zinc-950/60 px-3 py-2 text-[11px] text-zinc-400 flex items-center gap-2">
              <UploadCloud class="w-4 h-4 text-zinc-400 shrink-0" />
              <span>Drag and drop <code>.si4</code>, <code>.pgn</code>, <code>.pgn.zst</code>, <code>.7z</code>, <code>.zip</code>, or <code>.bin</code> files anywhere onto this window to open or import them.</span>
            </div>
          </div>
        </article>
      </section>

      <!-- Installed Databases Strip -->
      <section v-if="recentDatabases.length > 0" class="space-y-2.5">
        <div class="flex items-center justify-between">
          <h3 class="text-xs font-bold uppercase tracking-wider text-zinc-400">Installed Databases</h3>
          <button
            type="button"
            class="text-xs text-emerald-400 hover:text-emerald-300 cursor-pointer"
            @click="emit('openDatabaseHub')"
          >
            Manage all
          </button>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5">
          <button
            v-for="db in recentDatabases"
            :key="db.basePath"
            type="button"
            :data-testid="`home-db-card-${db.name}`"
            class="text-left rounded-xl border border-zinc-800 bg-zinc-900/70 hover:bg-zinc-800/80 hover:border-emerald-500/40 px-3.5 py-2.5 transition-colors cursor-pointer"
            @click="emit('openDiscoveredBase', db.basePath)"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="font-semibold text-sm text-zinc-100 truncate">{{ db.name }}</span>
              <span class="text-[11px] font-mono text-zinc-400 shrink-0">{{ formatGameCount(db.numGames) }}</span>
            </div>
            <div class="text-[11px] text-zinc-500 truncate mt-0.5">{{ db.category || 'Database' }}</div>
          </button>
        </div>
      </section>

      <!-- Footer switch hint -->
      <footer class="pt-1 pb-2 flex items-center justify-center">
        <button
          type="button"
          class="inline-flex items-center gap-1.5 text-xs text-zinc-500 hover:text-zinc-300 cursor-pointer transition-colors"
          @click="emit('switchToPro')"
        >
          <SlidersHorizontal class="w-3.5 h-3.5" />
          <span>Need menus, engine graphs, and dockable panes? Switch to Pro Workstation anytime.</span>
        </button>
      </footer>
    </div>
  </main>
</template>
