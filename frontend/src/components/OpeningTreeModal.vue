<script setup lang="ts">
import { BookOpen, X, ChevronsLeft, ChevronLeft } from '@lucide/vue'
import OpeningTree, { type TreeData } from './OpeningTree.vue'

defineProps<{
  isOpen: boolean
  fen?: string
  treeData: TreeData | null
  loading?: boolean
  dbOpen?: boolean
  dbName?: string
  ecoCode?: string
  openingName?: string
  discoveredDatabases?: Array<{ name: string; basePath: string; numGames: number; category?: string }>
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'playMove', uci: string): void
  (e: 'refresh'): void
  (e: 'openDb'): void
  (e: 'openDiscoveredDb', path: string): void
  (e: 'goFirst'): void
  (e: 'goPrev'): void
}>()
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 backdrop-blur-xs p-4"
    role="dialog"
    aria-modal="true"
    aria-label="Opening Tree and Repertoire Explorer"
    @click.self="emit('close')"
  >
    <div
      class="bg-zinc-900 border border-zinc-700/80 rounded-2xl shadow-2xl w-full max-w-4xl max-h-[85vh] h-[640px] flex flex-col overflow-hidden text-zinc-200"
      @keydown.esc="emit('close')"
    >
      <!-- Modal Header -->
      <div class="px-5 py-3.5 bg-zinc-950 border-b border-zinc-800 flex items-center justify-between select-none shrink-0">
        <div class="flex items-center gap-3 min-w-0">
          <div class="p-2 rounded-xl bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
            <BookOpen class="w-5 h-5" />
          </div>
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <h2 class="text-base font-bold text-white tracking-tight">Opening Tree &amp; Repertoire Explorer</h2>
              <span class="px-1.5 py-0.5 rounded text-[10px] font-mono bg-zinc-800 text-zinc-400 font-semibold border border-zinc-700/60">F3</span>
            </div>
            <div class="flex items-center gap-2 mt-0.5 text-xs text-zinc-400">
              <span v-if="ecoCode" class="font-mono text-emerald-400 font-bold bg-emerald-950/60 px-1.5 py-0.2 rounded border border-emerald-800/40">
                {{ ecoCode }}
              </span>
              <span v-if="openingName" class="text-zinc-300 font-medium truncate max-w-md">
                {{ openingName }}
              </span>
              <span class="text-zinc-500">• {{ dbOpen ? `Base: ${dbName || 'Open Base'}` : 'Master Repertoire Tree' }}</span>
            </div>
          </div>
        </div>

        <!-- Quick Navigation & Close -->
        <div class="flex items-center gap-1.5 shrink-0">
          <button
            class="px-2.5 py-1.5 rounded-lg bg-zinc-800/80 hover:bg-zinc-700 text-xs text-zinc-300 font-medium flex items-center gap-1.5 transition-colors cursor-pointer"
            title="Jump to Game Start / Root Position"
            @click="emit('goFirst')"
          >
            <ChevronsLeft class="w-3.5 h-3.5" />
            <span>Start</span>
          </button>
          <button
            class="px-2.5 py-1.5 rounded-lg bg-zinc-800/80 hover:bg-zinc-700 text-xs text-zinc-300 font-medium flex items-center gap-1.5 transition-colors cursor-pointer"
            title="Step Back 1 Move"
            @click="emit('goPrev')"
          >
            <ChevronLeft class="w-3.5 h-3.5" />
            <span>Back</span>
          </button>
          <button
            class="p-1.5 rounded-lg text-zinc-400 hover:text-white hover:bg-zinc-800 transition-colors cursor-pointer ml-1"
            aria-label="Close"
            title="Close (Esc)"
            @click="emit('close')"
          >
            <X class="w-5 h-5" />
          </button>
        </div>
      </div>

      <!-- Shared OpeningTree Body -->
      <div class="flex-1 min-h-0 flex flex-col">
        <OpeningTree
          :in-modal="true"
          :fen="fen"
          :tree-data="treeData"
          :loading="loading"
          :db-open="dbOpen"
          :db-name="dbName"
          :eco-code="ecoCode"
          :opening-name="openingName"
          :discovered-databases="discoveredDatabases"
          @play-move="(uci) => emit('playMove', uci)"
          @refresh="emit('refresh')"
          @open-db="emit('openDb')"
          @open-discovered-db="(p) => emit('openDiscoveredDb', p)"
          @go-first="emit('goFirst')"
          @go-prev="emit('goPrev')"
        />
      </div>
    </div>
  </div>
</template>
