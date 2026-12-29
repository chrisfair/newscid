<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Lightbulb,
  Eye,
  Grid2x2,
  ShieldAlert,
  Undo2,
  Play,
  Users,
  Sparkles,
  Loader2,
  Save,
  RotateCcw,
  X,
  CheckCircle2,
  AlertTriangle
} from '@lucide/vue'
import {
  getAcademyOverview,
  type AcademyPersonality,
  type CoachReport,
  type GameResultUpdate,
  type CoachHintInfo
} from '../utils/academyApi'

const props = defineProps<{
  activeCareerOpponent: { personality: AcademyPersonality; playerColor: 'white' | 'black' } | null
  lastPlayedOpponent?: { personality: AcademyPersonality; playerColor: 'white' | 'black' } | null
  careerStatusText: string
  careerBotThinking: boolean
  careerCoachReport: CoachReport | null
  careerResultUpdate: GameResultUpdate | null
  spyModeEnabled: boolean
  spyThreatReason?: string
  heatmapEnabled: boolean
  blunderGuardEnabled: boolean
  pendingBlunderWarning: { message: string; revertPly: number; resumeBot: boolean } | null
  hintInfo: CoachHintInfo | null
  hintLoading: boolean
  canTakeback: boolean
  canReviewGame: boolean
  reviewLoading: boolean
  gameSavedMessage?: string
  savingGame?: boolean
}>()

const emit = defineEmits<{
  (e: 'startCareerGame', personality: AcademyPersonality, color: 'white' | 'black'): void
  (e: 'openAcademy', tab?: 'career' | 'build-db' | 'editor', lessonId?: string): void
  (e: 'requestHint'): void
  (e: 'clearHint'): void
  (e: 'toggleSpy'): void
  (e: 'toggleHeatmap'): void
  (e: 'toggleBlunderGuard'): void
  (e: 'takeback'): void
  (e: 'acceptBlunderMove'): void
  (e: 'finishCareerGame', outcome: 'win' | 'draw' | 'loss'): void
  (e: 'reviewCurrentGame'): void
  (e: 'dismissCoachReport'): void
  (e: 'saveCurrentGameToPersonalDB'): void
  (e: 'rematch'): void
}>()

const personalities = ref<AcademyPersonality[]>([])
const selectedPersonalityId = ref('')
const selectedColor = ref<'white' | 'black'>('white')

const selectedPersonality = computed(() => {
  return personalities.value.find(p => p.id === selectedPersonalityId.value) || personalities.value[0] || null
})

onMounted(async () => {
  try {
    const ov = await getAcademyOverview()
    if (ov?.personalities && ov.personalities.length > 0) {
      personalities.value = ov.personalities
      const starter =
        ov.personalities.find(p => p.elo >= 900 && p.elo <= 1300) ||
        ov.personalities[0]
      selectedPersonalityId.value = starter.id
    }
  } catch {
    // Optional when mocked or offline
  }
})

function handleStartMatch() {
  if (!selectedPersonality.value) {
    emit('openAcademy', 'career')
    return
  }
  emit('startCareerGame', selectedPersonality.value, selectedColor.value)
}
</script>

<template>
  <div class="living-board-bar w-full mt-1.5 space-y-1.5 text-xs">
    <!-- 1. In-Board Opponent Picker OR Active Match Bar -->
    <div
      v-if="!props.activeCareerOpponent"
      class="flex flex-wrap items-center gap-1.5 px-2.5 py-1.5 rounded-xl bg-zinc-900/90 border border-zinc-800"
    >
      <select
        v-if="personalities.length > 0"
        v-model="selectedPersonalityId"
        data-testid="living-opponent-select"
        class="flex-1 min-w-[160px] px-2 py-1 rounded-lg bg-zinc-950 border border-zinc-700 text-zinc-100 text-[11px] focus:outline-none focus:ring-1 focus:ring-amber-500"
      >
        <option v-for="p in personalities" :key="p.id" :value="p.id">
          {{ p.name }} ({{ p.elo }} · {{ p.styleTag }})
        </option>
      </select>

      <div class="inline-flex rounded-lg bg-zinc-950 border border-zinc-800 p-0.5 shrink-0">
        <button
          type="button"
          data-testid="living-color-white"
          class="px-2 py-0.5 rounded text-[11px] font-semibold cursor-pointer transition-colors"
          :class="selectedColor === 'white' ? 'bg-zinc-200 text-zinc-900' : 'text-zinc-400 hover:text-zinc-200'"
          @click="selectedColor = 'white'"
        >
          White
        </button>
        <button
          type="button"
          data-testid="living-color-black"
          class="px-2 py-0.5 rounded text-[11px] font-semibold cursor-pointer transition-colors"
          :class="selectedColor === 'black' ? 'bg-zinc-700 text-white' : 'text-zinc-400 hover:text-zinc-200'"
          @click="selectedColor = 'black'"
        >
          Black
        </button>
      </div>

      <button
        type="button"
        data-testid="living-start-match-btn"
        class="px-2.5 py-1 rounded-lg bg-amber-600 hover:bg-amber-500 text-white text-[11px] font-semibold flex items-center gap-1 cursor-pointer transition-colors shrink-0"
        @click="handleStartMatch"
      >
        <Play class="w-3 h-3" />
        <span>Play</span>
      </button>

      <button
        type="button"
        data-testid="living-open-academy-btn"
        class="px-2 py-1 rounded-lg bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-zinc-300 text-[11px] font-medium flex items-center gap-1 cursor-pointer transition-colors shrink-0"
        title="Browse all Academy personalities and lessons"
        @click="emit('openAcademy', 'career')"
      >
        <Users class="w-3 h-3 text-amber-400" />
        <span class="hidden sm:inline">All</span>
      </button>
    </div>

    <div
      v-else
      data-testid="living-active-match-bar"
      class="px-2.5 py-1.5 rounded-xl bg-amber-950/45 border border-amber-500/50 flex flex-wrap items-center justify-between gap-2"
    >
      <div class="flex items-center gap-2 min-w-0">
        <span
          class="w-6 h-6 rounded flex items-center justify-center text-sm font-bold text-white shrink-0"
          :style="{ backgroundColor: props.activeCareerOpponent.personality.avatarColor }"
        >
          {{ props.activeCareerOpponent.personality.avatarSymbol }}
        </span>
        <div class="truncate text-[11px]">
          <span class="font-bold text-amber-200">
            {{ props.activeCareerOpponent.personality.name }} ({{ props.activeCareerOpponent.personality.elo }})
          </span>
          <span class="text-zinc-300 ml-1.5">{{ props.careerBotThinking ? 'Thinking...' : props.careerStatusText }}</span>
        </div>
      </div>

      <div class="flex items-center gap-1 shrink-0">
        <button
          type="button"
          data-testid="living-takeback-btn"
          :disabled="!props.canTakeback || props.careerBotThinking"
          class="px-2 py-1 rounded-lg bg-zinc-900 hover:bg-zinc-800 disabled:opacity-45 border border-zinc-700 text-zinc-200 text-[11px] font-semibold flex items-center gap-1 cursor-pointer"
          @click="emit('takeback')"
        >
          <Undo2 class="w-3 h-3" />
          <span>Takeback</span>
        </button>
        <button
          type="button"
          class="px-2 py-1 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-700 text-zinc-200 text-[11px] font-semibold cursor-pointer"
          @click="emit('finishCareerGame', 'draw')"
        >
          Draw
        </button>
        <button
          type="button"
          data-testid="living-resign-review-btn"
          class="px-2 py-1 rounded-lg bg-rose-900/75 hover:bg-rose-800 text-rose-100 text-[11px] font-semibold cursor-pointer"
          @click="emit('finishCareerGame', 'loss')"
        >
          Resign &amp; Review
        </button>
      </div>
    </div>

    <!-- 2. Board Vision & Coach Assist Toolbar -->
    <div class="flex flex-wrap items-center justify-between gap-1.5 px-2 py-1.5 rounded-xl bg-zinc-900/90 border border-zinc-800 text-[11px]">
      <div class="flex flex-wrap items-center gap-1">
        <button
          type="button"
          data-testid="living-hint-btn"
          :disabled="props.hintLoading"
          class="px-2 py-0.5 rounded-lg border font-semibold flex items-center gap-1 cursor-pointer transition-colors"
          :class="props.hintInfo
            ? 'bg-emerald-950/70 border-emerald-500/60 text-emerald-200'
            : 'bg-zinc-950 border-zinc-700 text-zinc-300 hover:text-emerald-200'"
          title="Show a suggested move arrow and short reason"
          @click="emit('requestHint')"
        >
          <Loader2 v-if="props.hintLoading" class="w-3 h-3 animate-spin" />
          <Lightbulb v-else class="w-3 h-3 text-emerald-400" />
          <span>Hint</span>
        </button>

        <button
          type="button"
          data-testid="living-spy-btn"
          class="px-2 py-0.5 rounded-lg border font-semibold flex items-center gap-1 cursor-pointer transition-colors"
          :class="props.spyModeEnabled
            ? 'bg-rose-950/70 border-rose-500/60 text-rose-200'
            : 'bg-zinc-950 border-zinc-700 text-zinc-400 hover:text-zinc-200'"
          title="Show a dashed red arrow of your opponent's strongest threat"
          @click="emit('toggleSpy')"
        >
          <Eye class="w-3 h-3" />
          <span>Spy</span>
        </button>

        <button
          type="button"
          data-testid="living-heatmap-btn"
          class="px-2 py-0.5 rounded-lg border font-semibold flex items-center gap-1 cursor-pointer transition-colors"
          :class="props.heatmapEnabled
            ? 'bg-emerald-950/70 border-emerald-500/60 text-emerald-200'
            : 'bg-zinc-950 border-zinc-700 text-zinc-400 hover:text-zinc-200'"
          title="Highlight square control and undefended pieces"
          @click="emit('toggleHeatmap')"
        >
          <Grid2x2 class="w-3 h-3" />
          <span>Control</span>
        </button>

        <button
          type="button"
          data-testid="living-blunder-guard-btn"
          class="px-2 py-0.5 rounded-lg border font-semibold flex items-center gap-1 cursor-pointer transition-colors"
          :class="props.blunderGuardEnabled
            ? 'bg-amber-950/70 border-amber-500/60 text-amber-200'
            : 'bg-zinc-950 border-zinc-700 text-zinc-400 hover:text-zinc-200'"
          title="Pause after a major blunder so you can take the move back"
          @click="emit('toggleBlunderGuard')"
        >
          <ShieldAlert class="w-3 h-3" />
          <span>Guard</span>
        </button>

        <button
          v-if="!props.activeCareerOpponent && props.canTakeback"
          type="button"
          data-testid="living-free-takeback-btn"
          class="px-2 py-0.5 rounded-lg bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-zinc-300 font-semibold flex items-center gap-1 cursor-pointer"
          @click="emit('takeback')"
        >
          <Undo2 class="w-3 h-3" />
          <span>Undo</span>
        </button>
      </div>

      <button
        v-if="!props.activeCareerOpponent && props.canReviewGame"
        type="button"
        data-testid="living-review-game-btn"
        :disabled="props.reviewLoading"
        class="px-2.5 py-0.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-semibold flex items-center gap-1 cursor-pointer transition-colors"
        @click="emit('reviewCurrentGame')"
      >
        <Loader2 v-if="props.reviewLoading" class="w-3 h-3 animate-spin" />
        <Sparkles v-else class="w-3 h-3" />
        <span>Review Game</span>
      </button>
    </div>

    <!-- 3. Hint Banner -->
    <div
      v-if="props.hintInfo"
      data-testid="living-hint-banner"
      class="px-2.5 py-1.5 rounded-xl bg-emerald-950/45 border border-emerald-500/45 text-[11px] text-emerald-100 flex items-center justify-between gap-2"
    >
      <div class="flex items-center gap-1.5 min-w-0">
        <Lightbulb class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
        <span class="truncate">{{ props.hintInfo.reason }}</span>
      </div>
      <button
        type="button"
        class="text-zinc-400 hover:text-white cursor-pointer shrink-0"
        @click="emit('clearHint')"
      >
        <X class="w-3.5 h-3.5" />
      </button>
    </div>

    <!-- 4. Spy Threat Note -->
    <div
      v-if="props.spyModeEnabled && props.spyThreatReason"
      class="px-2.5 py-1 rounded-lg bg-rose-950/40 border border-rose-500/35 text-[11px] text-rose-200 truncate"
      :title="props.spyThreatReason"
    >
      Threat: {{ props.spyThreatReason }}
    </div>

    <!-- 5. Interactive Blunder Guard Warning Banner -->
    <div
      v-if="props.pendingBlunderWarning"
      data-testid="living-blunder-warning"
      class="px-3 py-2 rounded-xl bg-amber-950/60 border border-amber-500/60 text-xs text-amber-100 flex flex-wrap items-center justify-between gap-2"
    >
      <div class="flex items-center gap-2 min-w-0">
        <AlertTriangle class="w-4 h-4 text-amber-400 shrink-0" />
        <span class="text-[11px] font-medium">{{ props.pendingBlunderWarning.message }}</span>
      </div>
      <div class="flex items-center gap-1.5 shrink-0">
        <button
          type="button"
          data-testid="living-blunder-takeback-btn"
          class="px-2.5 py-1 rounded-lg bg-amber-500 hover:bg-amber-400 text-zinc-950 text-[11px] font-bold cursor-pointer"
          @click="emit('takeback')"
        >
          Take Back Move
        </button>
        <button
          type="button"
          data-testid="living-blunder-keep-btn"
          class="px-2 py-1 rounded-lg bg-zinc-900 hover:bg-zinc-800 border border-zinc-700 text-zinc-200 text-[11px] font-semibold cursor-pointer"
          @click="emit('acceptBlunderMove')"
        >
          Keep Move
        </button>
      </div>
    </div>

    <!-- 6. 1-Click Post-Game Coach Review Card -->
    <div
      v-if="props.careerCoachReport"
      data-testid="living-coach-report"
      class="p-3 rounded-xl bg-zinc-900/95 border border-emerald-500/45 text-xs space-y-2"
    >
      <div class="flex items-center justify-between gap-2">
        <div class="font-bold text-emerald-300 flex flex-wrap items-center gap-2">
          <span>Coach Review</span>
          <span v-if="props.careerResultUpdate" class="font-mono text-amber-300 text-[11px]">
            Elo {{ props.careerResultUpdate.newRating }} ({{ props.careerResultUpdate.ratingDelta >= 0 ? '+' : '' }}{{ props.careerResultUpdate.ratingDelta }})
          </span>
        </div>
        <button
          type="button"
          class="text-zinc-400 hover:text-zinc-200 text-[11px] cursor-pointer"
          @click="emit('dismissCoachReport')"
        >
          Dismiss
        </button>
      </div>

      <div v-if="props.careerResultUpdate?.examMessage" class="text-[11px] text-amber-300 font-semibold">
        {{ props.careerResultUpdate.examMessage }}
      </div>

      <div class="text-zinc-100 font-medium text-[12px]">{{ props.careerCoachReport.headline }}</div>

      <div class="space-y-1 text-[11px] text-zinc-400">
        <div v-if="props.careerCoachReport.openingNote">
          <span class="text-zinc-200 font-semibold">Opening:</span> {{ props.careerCoachReport.openingNote }}
        </div>
        <div v-if="props.careerCoachReport.middlegameNote">
          <span class="text-zinc-200 font-semibold">Middlegame:</span> {{ props.careerCoachReport.middlegameNote }}
        </div>
        <div v-if="props.careerCoachReport.endgameNote">
          <span class="text-zinc-200 font-semibold">Endgame:</span> {{ props.careerCoachReport.endgameNote }}
        </div>
      </div>

      <ul v-if="props.careerCoachReport.keyMistakes?.length" class="list-disc pl-4 text-[11px] text-rose-200/90 space-y-0.5">
        <li v-for="(m, idx) in props.careerCoachReport.keyMistakes.slice(0, 3)" :key="idx">{{ m }}</li>
      </ul>

      <ul v-if="props.careerCoachReport.strengths?.length" class="list-disc pl-4 text-[11px] text-emerald-200/90 space-y-0.5">
        <li v-for="(s, idx) in props.careerCoachReport.strengths.slice(0, 2)" :key="idx">{{ s }}</li>
      </ul>

      <div v-if="props.gameSavedMessage" class="flex items-center gap-1.5 text-[11px] text-emerald-300">
        <CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
        <span>{{ props.gameSavedMessage }}</span>
      </div>

      <div class="flex flex-wrap items-center gap-1.5 pt-1">
        <button
          type="button"
          data-testid="living-save-my-games-btn"
          :disabled="props.savingGame"
          class="px-2.5 py-1 rounded-lg bg-zinc-950 hover:bg-zinc-800 border border-zinc-700 text-zinc-100 text-[11px] font-semibold flex items-center gap-1 cursor-pointer"
          @click="emit('saveCurrentGameToPersonalDB')"
        >
          <Loader2 v-if="props.savingGame" class="w-3 h-3 animate-spin" />
          <Save v-else class="w-3 h-3 text-amber-400" />
          <span>Save to My_Games</span>
        </button>

        <button
          v-if="props.lastPlayedOpponent"
          type="button"
          data-testid="living-rematch-btn"
          class="px-2.5 py-1 rounded-lg bg-amber-600 hover:bg-amber-500 text-white text-[11px] font-semibold flex items-center gap-1 cursor-pointer"
          @click="emit('rematch')"
        >
          <RotateCcw class="w-3 h-3" />
          <span>Rematch</span>
        </button>

        <button
          v-for="lid in (props.careerCoachReport.recommendedLessons || []).slice(0, 2)"
          :key="lid"
          type="button"
          :data-testid="`living-lesson-btn-${lid}`"
          class="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-[11px] font-semibold cursor-pointer"
          @click="emit('openAcademy', 'career', lid)"
        >
          Open Lesson
        </button>
      </div>
    </div>
  </div>
</template>
