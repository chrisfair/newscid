<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Heart, X, ExternalLink, CheckCircle, ShieldCheck, Sparkles } from '@lucide/vue'
import {
  GetSupportStatus,
  RecordUserSupport,
  DismissSupportNag,
  OpenSupportLink,
  SyncRemoteSupportStatus,
  PurchaseMicrosoftStoreUnlock,
} from '../../wailsjs/go/main/App'

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'updated', supported: boolean): void
}>()

interface SupportState {
  supported: boolean
  isLifetime?: boolean
  isAuthor: boolean
  isWindows?: boolean
  isPackagedApp?: boolean
  isStorePurchase?: boolean
  canPurchaseInApp?: boolean
  storePriceUsd?: number
  storeVerificationNote?: string
  remoteSynced?: boolean
  supporterHandle?: string
  authorId?: string
  deviceSignature?: string
  supporterTier?: string
  supportedAt?: number
  dismissCount: number
  lastDismissedAt?: number
  stripeUrl: string
  minAmountUsd: number
  shouldShowNag: boolean
}

const status = ref<SupportState>({
  supported: false,
  isAuthor: false,
  authorId: '',
  deviceSignature: '',
  supporterTier: '',
  supportedAt: 0,
  dismissCount: 0,
  lastDismissedAt: 0,
  stripeUrl: 'https://buy.stripe.com/cNidR2e262cEeiOdpCefC01',
  minAmountUsd: 5,
  shouldShowNag: true,
})

const selectedAmount = ref<number>(5)
const customAmount = ref<number>(5)
const useCustomAmount = ref<boolean>(false)
const referenceInput = ref<string>('')
const stripeOpened = ref<boolean>(false)
const confirmMessage = ref<string>('')
const storeBusy = ref<boolean>(false)
const syncBusy = ref<boolean>(false)

const presetAmounts = [
  { amount: 1, label: '$1', desc: 'Pawn • 3 Days' },
  { amount: 5, label: '$5', desc: 'Knight • 1 Month' },
  { amount: 10, label: '$10', desc: 'Rook • 3 Months' },
  { amount: 35, label: '$35', desc: 'Queen • 1 Year' },
  { amount: 350, label: '$350', desc: 'King • Lifetime' },
]

const effectiveAmount = computed(() => {
  if (useCustomAmount.value) {
    return Math.max(5, Number(customAmount.value) || 5)
  }
  return Math.max(status.value.minAmountUsd || 1, selectedAmount.value)
})

function selectPreset(amt: number) {
  useCustomAmount.value = false
  selectedAmount.value = amt
}

function enableCustom() {
  useCustomAmount.value = true
  if (customAmount.value < 5) {
    customAmount.value = 5
  }
}

onMounted(async () => {
  try {
    const res = await GetSupportStatus()
    if (res) {
      status.value = res
    }
  } catch (err) {
    console.error('Failed to load support status:', err)
  }
})

async function handleOpenStripe() {
  stripeOpened.value = true
  try {
    const targetUrl = await OpenSupportLink(effectiveAmount.value)
    const refreshed = await GetSupportStatus()
    if (refreshed) {
      status.value = refreshed
    } else {
      status.value.supported = true
      status.value.shouldShowNag = false
    }
    confirmMessage.value = 'Thank you for supporting NewScid! Your supporter cooldown is now active.'
    emit('updated', true)
    return targetUrl
  } catch {
    if (typeof window !== 'undefined' && status.value.stripeUrl) {
      window.open(status.value.stripeUrl, '_blank', 'noopener,noreferrer')
    }
  }
}

async function handleConfirmSupport() {
  try {
    const tierLabel = `$${effectiveAmount.value} Support`
    const updated = await RecordUserSupport(tierLabel, referenceInput.value)
    if (updated) {
      status.value = updated
    } else {
      status.value.supported = true
      status.value.shouldShowNag = false
    }
    confirmMessage.value = 'Thank you for supporting NewScid! Your supporter cooldown is now active.'
    emit('updated', true)
  } catch (err) {
    console.error('Failed to record support:', err)
  }
}

async function handleMicrosoftStorePurchase() {
  if (storeBusy.value) return
  storeBusy.value = true
  try {
    const res = await PurchaseMicrosoftStoreUnlock()
    const refreshed = await GetSupportStatus()
    if (refreshed) {
      status.value = refreshed
    }
    if (res?.purchased) {
      confirmMessage.value = res.message || 'Microsoft Store $9.99 Permanent Unlock activated!'
      emit('updated', true)
    } else {
      confirmMessage.value = res?.message || 'Microsoft Store purchase was not completed.'
    }
  } catch (err) {
    console.error('Microsoft Store purchase failed:', err)
    confirmMessage.value = 'Microsoft Store checkout could not be opened.'
  } finally {
    storeBusy.value = false
  }
}

async function handleSyncSharedDB() {
  const handle = referenceInput.value.trim()
  if (!handle || syncBusy.value) return
  syncBusy.value = true
  try {
    const updated = (await SyncRemoteSupportStatus(handle)) as unknown as SupportState
    if (updated) {
      status.value = updated
      if (updated.supported) {
        confirmMessage.value = `Supporter status restored for ${updated.supporterHandle || handle}.`
        emit('updated', true)
      } else {
        confirmMessage.value = `No prior contribution record found for "${handle}".`
      }
    }
  } catch (err) {
    console.error('Failed to sync shared supporter DB:', err)
    confirmMessage.value = 'Could not reach the shared supporter database right now.'
  } finally {
    syncBusy.value = false
  }
}

async function handleDismiss() {
  try {
    if (!status.value.supported && !status.value.isAuthor) {
      await DismissSupportNag()
    }
  } catch (err) {
    console.error('Failed to dismiss support prompt:', err)
  } finally {
    emit('close')
  }
}
</script>

<template>
  <div
    class="fixed inset-0 bg-black/85 backdrop-blur-sm flex items-center justify-center z-70 p-4 animate-fade-in select-none"
    @click.self="handleDismiss"
  >
    <div class="bg-zinc-900 border border-zinc-700 rounded-2xl w-full max-w-lg shadow-2xl overflow-hidden flex flex-col">
      <!-- Header -->
      <div class="flex items-center justify-between px-5 py-3.5 bg-zinc-950 border-b border-zinc-800">
        <div class="flex items-center gap-2.5">
          <div class="w-7 h-7 rounded-lg bg-rose-500/15 border border-rose-500/30 flex items-center justify-center">
            <Heart class="w-4 h-4 text-rose-400 fill-rose-400/30" />
          </div>
          <div>
            <h2 class="text-sm font-bold text-zinc-100">Support NewScid</h2>
            <p class="text-[11px] text-zinc-400">Voluntary Author Support &bull; Non-Obligatory</p>
          </div>
        </div>
        <button
          data-testid="support-close-btn"
          class="text-zinc-400 hover:text-white p-1 rounded-lg hover:bg-zinc-800 transition-colors cursor-pointer"
          title="Dismiss (24h Cooldown)"
          @click="handleDismiss"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Body -->
      <div class="p-5 space-y-4 text-xs text-zinc-300">
        <!-- Author, Store Purchase, or Active Supporter Banner -->
        <div
          v-if="status.isAuthor"
          data-testid="author-verified-banner"
          class="p-3.5 rounded-xl bg-emerald-950/70 border border-emerald-500/40 flex items-start gap-3 text-emerald-200"
        >
          <ShieldCheck class="w-5 h-5 text-emerald-400 shrink-0 mt-0.5" />
          <div class="space-y-1">
            <div class="font-bold text-emerald-300">Author Machine Verified — Startup Prompt Disabled</div>
            <p class="text-[11px] text-emerald-200/80">
              Authenticated via linked Chess.com &amp; Lichess.org IDs
              <span class="font-mono text-emerald-300">({{ status.authorId }})</span>.
            </p>
          </div>
        </div>

        <div
          v-else-if="status.isStorePurchase"
          data-testid="store-verified-banner"
          class="p-3.5 rounded-xl bg-emerald-950/70 border border-emerald-500/40 flex items-start gap-3 text-emerald-200"
        >
          <ShieldCheck class="w-5 h-5 text-emerald-400 shrink-0 mt-0.5" />
          <div class="space-y-1">
            <div class="font-bold text-emerald-300">Microsoft Store Permanent License Verified</div>
            <p class="text-[11px] text-emerald-200/80">
              100% permanent access unlocked via Microsoft Store ($9.99). Startup reminders are permanently disabled.
            </p>
          </div>
        </div>

        <div
          v-else-if="status.supported"
          data-testid="supporter-active-banner"
          class="p-3.5 rounded-xl bg-emerald-950/70 border border-emerald-500/40 flex items-start gap-3 text-emerald-200"
        >
          <CheckCircle class="w-5 h-5 text-emerald-400 shrink-0 mt-0.5" />
          <div class="space-y-1">
            <div class="font-bold text-emerald-300">Thank You for Supporting NewScid!</div>
            <p class="text-[11px] text-emerald-200/80">
              Supporter status active ({{ status.supporterTier || '$5+ Support' }}). Reminder cooldown is active on this computer.
            </p>
          </div>
        </div>

        <!-- Pitch / Explanation -->
        <div class="bg-zinc-950 border border-zinc-800 rounded-xl p-3.5 space-y-2 leading-relaxed">
          <p class="text-zinc-200 font-medium">
            Enjoying NewScid? Consider supporting the author with a voluntary contribution (<span class="text-emerald-400 font-bold">$5 or higher</span> recommended).
          </p>
          <p class="text-zinc-400 text-[11px]">
            Your support directly funds continued open-source development, database tools, and training features. Supporting is completely optional—dismissing hides this reminder for 24 hours with all features unlocked, or choose a tier below for a longer reminder-free pass!
          </p>
        </div>

        <!-- Amount Selector (5 classic chess piece tiers + custom in 3x2 grid) -->
        <div class="space-y-2">
          <label class="block text-[11px] font-semibold uppercase tracking-wider text-zinc-400">
            Choose Support Tier &amp; Reminder Cooldown
          </label>
          <div class="grid grid-cols-3 gap-2">
            <button
              v-for="preset in presetAmounts"
              :key="preset.amount"
              type="button"
              :data-testid="`tier-${preset.amount}`"
              class="py-2.5 px-2 rounded-xl border text-center transition-all cursor-pointer flex flex-col items-center justify-center gap-0.5"
              :class="!useCustomAmount && selectedAmount === preset.amount
                ? 'bg-emerald-600/20 border-emerald-500 text-white shadow-sm'
                : 'bg-zinc-950 border-zinc-800 text-zinc-400 hover:border-zinc-700 hover:text-zinc-200'"
              @click="selectPreset(preset.amount)"
            >
              <span class="text-sm font-bold text-zinc-100">{{ preset.label }}</span>
              <span class="text-[10px] text-zinc-400">{{ preset.desc }}</span>
            </button>

            <button
              type="button"
              data-testid="tier-custom"
              class="py-2.5 px-2 rounded-xl border text-center transition-all cursor-pointer flex flex-col items-center justify-center gap-0.5"
              :class="useCustomAmount
                ? 'bg-emerald-600/20 border-emerald-500 text-white shadow-sm'
                : 'bg-zinc-950 border-zinc-800 text-zinc-400 hover:border-zinc-700 hover:text-zinc-200'"
              @click="enableCustom"
            >
              <span class="text-sm font-bold text-zinc-100">Custom</span>
              <span class="text-[10px] text-zinc-400">$5 or more</span>
            </button>
          </div>

          <div v-if="useCustomAmount" class="pt-1 flex items-center gap-2">
            <span class="text-xs font-bold text-zinc-400">USD $</span>
            <input
              v-model.number="customAmount"
              data-testid="custom-amount-input"
              type="number"
              min="5"
              step="1"
              class="w-32 bg-zinc-950 border border-zinc-700 rounded-lg px-3 py-1.5 text-xs text-zinc-100 focus:outline-hidden focus:border-emerald-500"
            />
            <span class="text-[11px] text-zinc-500">(Minimum $5)</span>
          </div>
        </div>

        <!-- Microsoft Store $9.99 Permanent Unlock (Windows Store Edition) -->
        <div v-if="status.isPackagedApp && !status.isStorePurchase" class="pt-1 space-y-2">
          <button
            type="button"
            data-testid="msstore-purchase-btn"
            :disabled="storeBusy"
            class="w-full py-2.5 px-4 rounded-xl bg-sky-600 hover:bg-sky-500 disabled:opacity-60 text-white font-bold text-xs flex items-center justify-center gap-2 shadow-lg transition-colors cursor-pointer"
            @click="handleMicrosoftStorePurchase"
          >
            <ShieldCheck class="w-4 h-4" />
            <span>{{ storeBusy ? 'Opening Microsoft Store...' : 'Unlock Permanent Edition — $9.99 (Microsoft Store)' }}</span>
          </button>
          <p class="text-[10px] text-zinc-400 text-center">
            One-time Microsoft Store purchase permanently removes reminders on all your Windows devices.
          </p>
        </div>

        <!-- Primary Stripe Checkout Link Button (Compiled / Linux / macOS builds) -->
        <div v-else-if="!status.isStorePurchase" class="pt-1">
          <button
            type="button"
            data-testid="stripe-support-btn"
            class="w-full py-2.5 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-bold text-xs flex items-center justify-center gap-2 shadow-lg transition-colors cursor-pointer"
            @click="handleOpenStripe"
          >
            <Heart class="w-4 h-4 fill-current" />
            <span>Support via Stripe (${{ effectiveAmount }}+)</span>
            <ExternalLink class="w-3.5 h-3.5 opacity-80" />
          </button>
          <p class="text-[10px] text-zinc-400 text-center mt-2">
            Need help or have a question? Email <a href="mailto:fair-computing-support@googlegroups.com" class="text-sky-400 hover:underline">fair-computing-support@googlegroups.com</a>.
          </p>
        </div>

        <!-- Supporter / Author Verification to disable Nag Screen -->
        <div
          v-if="!status.supported"
          class="bg-zinc-950/90 border border-zinc-800 rounded-xl p-3.5 space-y-2.5"
        >
          <div class="flex items-center justify-between">
            <span class="text-[11px] font-semibold text-zinc-300 flex items-center gap-1.5">
              <Sparkles class="w-3.5 h-3.5 text-amber-400" />
              <span>Already Donated? Disable Startup Reminder</span>
            </span>
          </div>
          <div class="flex gap-2">
            <input
              v-model="referenceInput"
              data-testid="support-reference-input"
              type="text"
              placeholder="Optional: Stripe receipt email or supporter handle"
              class="flex-1 bg-zinc-900 border border-zinc-700 rounded-lg px-2.5 py-1.5 text-xs text-zinc-100 placeholder-zinc-500 focus:outline-hidden focus:border-emerald-500"
            />
            <button
              type="button"
              data-testid="sync-shared-support-btn"
              :disabled="!referenceInput.trim() || syncBusy"
              class="px-3 py-1.5 rounded-lg bg-zinc-800 hover:bg-sky-700 disabled:opacity-50 text-zinc-200 hover:text-white border border-zinc-700 text-xs font-semibold transition-colors cursor-pointer whitespace-nowrap"
              title="Restore status from shared FairPlay Radar / NewScid supporter database"
              @click="handleSyncSharedDB"
            >
              {{ syncBusy ? 'Checking...' : 'Restore' }}
            </button>
            <button
              type="button"
              data-testid="confirm-support-btn"
              class="px-3.5 py-1.5 rounded-lg bg-zinc-800 hover:bg-emerald-700 text-zinc-200 hover:text-white border border-zinc-700 text-xs font-semibold transition-colors cursor-pointer whitespace-nowrap"
              @click="handleConfirmSupport"
            >
              I've Supported
            </button>
          </div>
        </div>

        <p v-if="confirmMessage" data-testid="confirm-support-msg" class="text-emerald-400 text-xs font-semibold text-center">
          {{ confirmMessage }}
        </p>

        <!-- Footer / Non-obligatory Dismiss -->
        <div class="flex items-center justify-between pt-2 border-t border-zinc-800/80">
          <span class="text-[11px] text-zinc-500">
            100% non-obligatory &bull; All features unlocked
          </span>
          <button
            type="button"
            data-testid="dismiss-support-btn"
            class="px-4 py-1.5 rounded-lg bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white text-xs font-medium transition-colors cursor-pointer"
            @click="handleDismiss"
          >
            {{ status.supported ? 'Close' : 'Maybe Later' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
