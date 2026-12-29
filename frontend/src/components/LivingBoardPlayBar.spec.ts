import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import LivingBoardPlayBar from './LivingBoardPlayBar.vue'

const samplePersonality = {
  id: 'rookie-sam',
  name: 'Rookie Sam',
  title: 'Club Novice',
  tier: 1,
  isBoss: false,
  elo: 1050,
  avatarColor: '#10b981',
  avatarSymbol: 'S',
  styleTag: 'Friendly',
  bio: 'Plays simple developing moves.',
  source: 'builtin',
  sliders: {
    aggression: 40,
    tradeTendency: 50,
    tacticalSharpness: 35,
    positionalSolidity: 45,
    blunderRate: 25,
  },
}

const baseProps = {
  activeCareerOpponent: null,
  lastPlayedOpponent: { personality: samplePersonality, playerColor: 'white' as const },
  careerStatusText: '',
  careerBotThinking: false,
  careerCoachReport: null,
  careerResultUpdate: null,
  spyModeEnabled: false,
  heatmapEnabled: false,
  blunderGuardEnabled: true,
  pendingBlunderWarning: null,
  hintInfo: null,
  hintLoading: false,
  canTakeback: false,
  canReviewGame: true,
  reviewLoading: false,
}

describe('LivingBoardPlayBar.vue', () => {
  beforeEach(() => {
    ;(window as any).go = {
      main: {
        App: {
          GetAcademyOverview: vi.fn().mockResolvedValue({
            profile: {},
            tiers: [],
            personalities: [samplePersonality],
            lessons: [],
          }),
        },
      },
    }
  })

  it('loads personalities and starts a match with chosen color', async () => {
    const wrapper = mount(LivingBoardPlayBar, { props: baseProps })
    await flushPromises()

    await wrapper.find('[data-testid="living-color-black"]').trigger('click')
    await wrapper.find('[data-testid="living-start-match-btn"]').trigger('click')

    expect(wrapper.emitted('startCareerGame')?.[0]).toEqual([samplePersonality, 'black'])
  })

  it('emits Hint, Spy, Control, Guard, and Review Game controls', async () => {
    const wrapper = mount(LivingBoardPlayBar, { props: baseProps })
    await flushPromises()

    await wrapper.find('[data-testid="living-hint-btn"]').trigger('click')
    expect(wrapper.emitted('requestHint')).toHaveLength(1)

    await wrapper.find('[data-testid="living-spy-btn"]').trigger('click')
    expect(wrapper.emitted('toggleSpy')).toHaveLength(1)

    await wrapper.find('[data-testid="living-heatmap-btn"]').trigger('click')
    expect(wrapper.emitted('toggleHeatmap')).toHaveLength(1)

    await wrapper.find('[data-testid="living-blunder-guard-btn"]').trigger('click')
    expect(wrapper.emitted('toggleBlunderGuard')).toHaveLength(1)

    await wrapper.find('[data-testid="living-review-game-btn"]').trigger('click')
    expect(wrapper.emitted('reviewCurrentGame')).toHaveLength(1)
  })

  it('renders Hint and interactive Blunder Guard warning with Take Back / Keep actions', async () => {
    const wrapper = mount(LivingBoardPlayBar, {
      props: {
        ...baseProps,
        activeCareerOpponent: { personality: samplePersonality, playerColor: 'white' },
        canTakeback: true,
        hintInfo: {
          uci: 'e2e4',
          san: 'e4',
          from: 'e2',
          to: 'e4',
          source: 'coach',
          reason: 'Coach suggestion: e4 improves piece activity and board control.',
        },
        pendingBlunderWarning: {
          message: 'Wait: that move drops 3.2 pawns.',
          revertPly: 3,
          resumeBot: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="living-active-match-bar"]').text()).toContain('Rookie Sam')
    expect(wrapper.find('[data-testid="living-hint-banner"]').text()).toContain('e4')
    expect(wrapper.find('[data-testid="living-blunder-warning"]').text()).toContain('3.2 pawns')

    await wrapper.find('[data-testid="living-blunder-takeback-btn"]').trigger('click')
    expect(wrapper.emitted('takeback')).toHaveLength(1)

    await wrapper.find('[data-testid="living-blunder-keep-btn"]').trigger('click')
    expect(wrapper.emitted('acceptBlunderMove')).toHaveLength(1)
  })

  it('renders Coach Review card with lesson, Save to My_Games, and Rematch actions', async () => {
    const wrapper = mount(LivingBoardPlayBar, {
      props: {
        ...baseProps,
        careerCoachReport: {
          headline: 'Solid opening, dropped a tactic on move 14.',
          openingNote: 'Developed pieces quickly.',
          middlegameNote: 'Missed an undefended knight.',
          endgameNote: '',
          keyMistakes: ['Move 14 left the knight on c6 hanging.'],
          strengths: ['Castled early.'],
          recommendedLessons: ['lesson-forks-1'],
        },
        careerResultUpdate: {
          oldRating: 1000,
          newRating: 1012,
          ratingDelta: 12,
          promoted: false,
          newTier: 1,
          profile: {} as any,
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="living-coach-report"]').text()).toContain('Solid opening')
    expect(wrapper.find('[data-testid="living-coach-report"]').text()).toContain('+12')

    await wrapper.find('[data-testid="living-save-my-games-btn"]').trigger('click')
    expect(wrapper.emitted('saveCurrentGameToPersonalDB')).toHaveLength(1)

    await wrapper.find('[data-testid="living-rematch-btn"]').trigger('click')
    expect(wrapper.emitted('rematch')).toHaveLength(1)

    await wrapper.find('[data-testid="living-lesson-btn-lesson-forks-1"]').trigger('click')
    expect(wrapper.emitted('openAcademy')?.[0]).toEqual(['career', 'lesson-forks-1'])
  })
})
