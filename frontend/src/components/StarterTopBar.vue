<script setup lang="ts">
import { computed } from 'vue'
import {
  Home,
  Swords,
  GraduationCap,
  Database,
  Microscope,
  Sun,
  Moon,
  SlidersHorizontal,
  User
} from '@lucide/vue'

export type StarterTab = 'home' | 'play' | 'learn' | 'databases' | 'analyze'

const props = defineProps<{
  activeTab: StarterTab
  dbName?: string
  totalGames?: number
  currentUITheme?: string
  playerDisplayName?: string
}>()

const emit = defineEmits<{
  (e: 'selectTab', tab: StarterTab): void
  (e: 'switchToPro'): void
  (e: 'toggleDarkLight'): void
  (e: 'openGettingStarted'): void
}>()

const isLight = computed(() => props.currentUITheme === 'light' || props.currentUITheme === 'retro')

const tabs: { id: StarterTab; label: string; icon: any }[] = [
  { id: 'home', label: 'Home', icon: Home },
  { id: 'play', label: 'Play', icon: Swords },
  { id: 'learn', label: 'Learn', icon: GraduationCap },
  { id: 'databases', label: 'Databases', icon: Database },
  { id: 'analyze', label: 'Analyze', icon: Microscope },
]

function formatCount(n?: number): string {
  if (!n || n <= 0) return ''
  if (n >= 1000000) return `${(n / 1000000).toFixed(1)}M`
  if (n >= 1000) return `${(n / 1000).toFixed(1)}k`
  return String(n)
}
</script>

<template>
  <header class="starter-topbar relative z-30 bg-zinc-950 border-b border-zinc-800 px-3 sm:px-4 py-2 flex items-center justify-between gap-2 select-none shrink-0">
    <!-- Brand -->
    <div class="flex items-center gap-2 shrink-0">
      <button
        type="button"
        class="flex items-center gap-2 cursor-pointer"
        title="Return to Starter Home"
        @click="emit('selectTab', 'home')"
      >
        <div class="w-8 h-8 rounded-lg bg-emerald-600 flex items-center justify-center font-bold text-white shadow-sm text-base">
          ♘
        </div>
        <span class="font-extrabold text-base tracking-tight text-zinc-100">
          New<span class="text-emerald-400">Scid</span>
        </span>
      </button>
      <span class="hidden sm:inline-block px-1.5 py-0.5 rounded text-[10px] font-semibold bg-emerald-950/70 text-emerald-300 border border-emerald-500/30">
        Starter
      </span>
    </div>

    <!-- Primary 5-tab navigation -->
    <nav class="flex items-center gap-1 bg-zinc-900/90 border border-zinc-800 rounded-xl p-1 overflow-x-auto" aria-label="Starter navigation">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        type="button"
        :data-testid="`starter-tab-${tab.id}`"
        class="flex items-center gap-1.5 px-2.5 sm:px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors cursor-pointer whitespace-nowrap"
        :class="props.activeTab === tab.id
          ? 'bg-emerald-600 text-white shadow-sm'
          : 'text-zinc-300 hover:bg-zinc-800 hover:text-white'"
        @click="emit('selectTab', tab.id)"
      >
        <component :is="tab.icon" class="w-3.5 h-3.5 shrink-0" />
        <span>{{ tab.label }}</span>
      </button>
    </nav>

    <!-- Right utility cluster -->
    <div class="flex items-center gap-1.5 shrink-0">
      <button
        type="button"
        class="hidden md:flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-800 text-xs text-zinc-300 cursor-pointer transition-colors"
        title="Manage active database"
        @click="emit('selectTab', 'databases')"
      >
        <Database class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
        <span class="font-mono max-w-[140px] truncate">{{ props.dbName || 'No DB open' }}</span>
        <span v-if="formatCount(props.totalGames)" class="text-[10px] text-zinc-400">
          ({{ formatCount(props.totalGames) }})
        </span>
      </button>

      <button
        type="button"
        class="hidden xl:flex items-center gap-1 px-2 py-1.5 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-800 text-xs text-zinc-300 cursor-pointer transition-colors"
        :title="props.playerDisplayName ? `Player profile: ${props.playerDisplayName}` : 'Open setup wizard'"
        @click="emit('openGettingStarted')"
      >
        <User class="w-3.5 h-3.5 text-zinc-400" />
        <span class="max-w-[100px] truncate">{{ props.playerDisplayName || 'Profile' }}</span>
      </button>

      <button
        type="button"
        class="p-1.5 rounded-lg bg-zinc-900 hover:bg-zinc-800 text-zinc-300 border border-zinc-800 transition-colors cursor-pointer"
        :title="isLight ? 'Switch to Dark Mode' : 'Switch to Light Mode'"
        @click="emit('toggleDarkLight')"
      >
        <Sun v-if="isLight" class="w-4 h-4 text-amber-400" />
        <Moon v-else class="w-4 h-4 text-cyan-400" />
      </button>

      <button
        type="button"
        data-testid="switch-to-pro-btn"
        class="flex items-center gap-1.5 px-2.5 sm:px-3 py-1.5 rounded-lg bg-zinc-900 hover:bg-zinc-800 text-zinc-100 border border-zinc-700 hover:border-emerald-500/60 text-xs font-semibold transition-colors cursor-pointer whitespace-nowrap"
        title="Switch to the full multi-panel workstation with menus, dockable panes, and analysis tools"
        @click="emit('switchToPro')"
      >
        <SlidersHorizontal class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
        <span class="hidden sm:inline">Pro Workstation</span>
        <span class="sm:hidden">Pro</span>
      </button>
    </div>
  </header>
</template>
