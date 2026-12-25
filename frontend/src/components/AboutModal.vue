<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Info, X, GitCommit, Calendar, Cpu, CheckCircle, Heart, Copy, Check } from '@lucide/vue'
import { GetVersionInfo } from '../../wailsjs/go/main/App'
import pkg from '../../package.json'

defineEmits<{
  (e: 'close'): void
  (e: 'support'): void
}>()

const copied = ref(false)

const versionData = ref({
  version: pkg.version,
  gitCommit: 'unknown',
  buildDate: 'unknown',
  channel: 'stable',
  goVersion: 'go1.27',
  platform: 'linux/amd64',
  compiler: 'gc',
})

async function copySystemInfo() {
  const info = [
    `NewScid v${versionData.value.version} (${versionData.value.channel})`,
    `Commit: ${versionData.value.gitCommit}`,
    `Build Date: ${versionData.value.buildDate}`,
    `Runtime: ${versionData.value.platform} (${versionData.value.goVersion}, ${versionData.value.compiler})`,
  ].join('\n')
  try {
    await navigator.clipboard.writeText(info)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch (err) {
    console.error('Failed to copy system info:', err)
  }
}

onMounted(async () => {
  try {
    const info = await GetVersionInfo()
    if (info) {
      versionData.value = info
    }
  } catch (err) {
    console.error('Failed to load version info:', err)
  }
})
</script>

<template>
  <div
    class="fixed inset-0 bg-black/75 backdrop-blur-xs flex items-center justify-center z-50 p-4 animate-fade-in select-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="about-modal-title"
    @click.self="$emit('close')"
  >
    <div class="bg-zinc-900 border border-zinc-700/80 rounded-2xl w-full max-w-md shadow-2xl overflow-hidden flex flex-col">
      <!-- Header -->
      <div class="flex items-center justify-between px-5 py-3.5 bg-zinc-950 border-b border-zinc-800">
        <div class="flex items-center gap-2">
          <Info class="w-5 h-5 text-emerald-400" />
          <h2 id="about-modal-title" class="text-sm font-bold text-zinc-100">About NewScid</h2>
        </div>
        <button
          class="text-zinc-400 hover:text-white p-1 rounded-lg hover:bg-zinc-800 transition-colors cursor-pointer"
          aria-label="Close"
          title="Close (Esc)"
          @click="$emit('close')"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Body -->
      <div class="p-6 flex flex-col items-center text-center space-y-4">
        <!-- Logo / App Icon -->
        <div class="w-16 h-16 rounded-2xl bg-zinc-800 border border-zinc-700 flex items-center justify-center shadow-lg p-2">
          <img src="/appicon.png" alt="NewScid Logo" class="w-full h-full object-contain" />
        </div>

        <div>
          <h3 class="text-lg font-bold text-zinc-100">NewScid</h3>
          <p class="text-xs text-zinc-400 mt-0.5">Modern Chess Information Database</p>
          <div class="mt-2 inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/30 text-emerald-400 text-xs font-semibold">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
            <span>v{{ versionData.version }}</span>
            <span class="text-zinc-500 font-mono">({{ versionData.channel }})</span>
          </div>
        </div>

        <!-- Metadata Cards -->
        <div class="w-full bg-zinc-950 rounded-xl border border-zinc-800 p-3.5 space-y-2.5 text-xs text-left">
          <div class="flex items-center justify-between">
            <span class="text-zinc-400 flex items-center gap-1.5"><GitCommit class="w-3.5 h-3.5 text-zinc-500" /> Commit</span>
            <span class="font-mono text-zinc-200">{{ versionData.gitCommit }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-zinc-400 flex items-center gap-1.5"><Calendar class="w-3.5 h-3.5 text-zinc-500" /> Build Date</span>
            <span class="font-mono text-zinc-200">{{ versionData.buildDate }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-zinc-400 flex items-center gap-1.5"><Cpu class="w-3.5 h-3.5 text-zinc-500" /> Runtime</span>
            <span class="font-mono text-zinc-200">{{ versionData.platform }} ({{ versionData.goVersion }})</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-zinc-400 flex items-center gap-1.5"><CheckCircle class="w-3.5 h-3.5 text-emerald-500" /> Scid Compatibility</span>
            <span class="font-mono text-zinc-300">.si4, .sn4, .sg4, .pgn</span>
          </div>
        </div>

        <!-- License & Credits -->
        <div class="text-[11px] text-zinc-500 space-y-1">
          <p>Scid vs. PC rewrite powered by Wails v2, Go & Vue 3</p>
          <p>Licensed under GNU General Public License v3.0 (GPL-3.0)</p>
        </div>

        <div class="w-full flex gap-2">
          <button
            class="py-2 px-3 rounded-xl bg-zinc-800 hover:bg-zinc-700 border border-zinc-700 text-zinc-200 text-xs font-semibold transition-colors cursor-pointer flex items-center justify-center gap-1.5"
            title="Copy version and runtime details for bug reports"
            @click="copySystemInfo"
          >
            <Check v-if="copied" class="w-3.5 h-3.5 text-emerald-400" />
            <Copy v-else class="w-3.5 h-3.5 text-zinc-400" />
            <span>{{ copied ? 'Copied!' : 'Copy Info' }}</span>
          </button>
          <button
            class="flex-1 py-2 px-4 rounded-xl bg-rose-600/20 hover:bg-rose-600/30 border border-rose-500/40 text-rose-300 text-xs font-semibold transition-colors cursor-pointer flex items-center justify-center gap-1.5"
            @click="$emit('support')"
          >
            <Heart class="w-3.5 h-3.5 text-rose-400 fill-rose-400/30" />
            <span>Support ($5+)</span>
          </button>
          <button
            class="flex-1 py-2 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold transition-colors cursor-pointer"
            @click="$emit('close')"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
