<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// Common channel patterns, one panel per step: fan-out (0), fan-in (1), pipeline (2).
// Data tokens loop along each pattern while presenting; hidden in print and reduced motion.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 2 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `patterns-${useId()}`
const live = computed(() => !unref(isPrintMode) && ['slide', 'presenter'].includes(unref($renderContext)))
const stage = computed(() => live.value ? Math.max(0, Math.min(2, Math.trunc(props.step))) : 2)

const ROWS = [120, 200, 280]
// Paths the data tokens follow in each panel. Negative begins start tokens mid-flight, never parked at 0,0.
const flows = [
  ROWS.map((y, k) => ({ d: `M40 200 H190 L310 ${y}`, begin: -k * 0.7 })),
  ROWS.map((y, k) => ({ d: `M40 ${y} L170 200 H320`, begin: -k * 0.7 })),
  [0, 1, 2].map(k => ({ d: 'M30 200 H330', begin: -k * 0.9 })),
]
const panels = [
  { title: 'Fan-out', note: 'one sender, many workers', x: 20 },
  { title: 'Fan-in', note: 'many senders, one receiver', x: 410 },
  { title: 'Pipeline', note: 'stage → stage → stage', x: 800 },
]
</script>

<template>
  <svg class="channel-patterns" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Common channel patterns</title>
    <desc :id="`${id}-desc`">Fan-out: one goroutine sends into a channel read by many workers. Fan-in: many goroutines send into one channel read by one. Pipeline: goroutines connected stage to stage by channels.</desc>

    <g v-for="(p, i) in panels" :key="p.title" class="panel" :class="{ shown: stage >= i }" :aria-hidden="stage < i" :transform="`translate(${p.x} 0)`">
      <text class="title" x="180" y="60" text-anchor="middle">{{ p.title }}</text>

      <template v-if="i === 0">
        <circle class="g" cx="40" cy="200" r="22" />
        <rect class="pipe" x="80" y="184" width="110" height="32" rx="6" />
        <path v-for="y in ROWS" :key="y" class="line" :d="`M190 200 L286 ${y}`" />
        <circle v-for="y in ROWS" :key="`w${y}`" class="g worker" cx="310" :cy="y" r="22" />
      </template>

      <template v-else-if="i === 1">
        <circle v-for="y in ROWS" :key="`s${y}`" class="g" cx="40" :cy="y" r="22" />
        <path v-for="y in ROWS" :key="y" class="line" :d="`M62 ${y} L170 200`" />
        <rect class="pipe" x="170" y="184" width="110" height="32" rx="6" />
        <circle class="g worker" cx="320" cy="200" r="22" />
      </template>

      <template v-else>
        <circle class="g" cx="30" cy="200" r="22" />
        <rect class="pipe" x="58" y="184" width="94" height="32" rx="6" />
        <circle class="g" cx="180" cy="200" r="22" />
        <rect class="pipe" x="208" y="184" width="94" height="32" rx="6" />
        <circle class="g worker" cx="330" cy="200" r="22" />
      </template>

      <template v-if="live">
        <rect v-for="(f, k) in flows[i]" :key="`t${k}`" class="token" x="-9" y="-9" width="18" height="18" rx="3">
          <animateMotion :path="f.d" :dur="i === 2 ? '2.7s' : '2.1s'" :begin="`${f.begin}s`" repeatCount="indefinite" />
        </rect>
      </template>

      <text class="note" x="180" y="360" text-anchor="middle">{{ p.note }}</text>
    </g>

    <g class="legend" transform="translate(20 412)">
      <circle class="g" cx="12" cy="-8" r="10" />
      <text class="note small" x="32" y="-1">goroutine</text>
      <rect class="pipe" x="170" y="-18" width="40" height="20" rx="4" />
      <text class="note small" x="222" y="-1">channel</text>
    </g>
  </svg>
</template>

<style scoped>
.channel-patterns { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.title { font-size: 30px; font-weight: 700; fill: var(--talk-accent); }
.note { font-size: 22px; fill: var(--talk-muted); }
.note.small { font-size: 18px; }
.g { fill: var(--talk-ink); }
.g.worker { fill: var(--talk-accent); }
.pipe { fill: var(--talk-surface); stroke: var(--talk-ink); stroke-width: 3; }
.token { fill: var(--talk-accent); stroke: var(--talk-paper); stroke-width: 2; }
.line { stroke: var(--talk-muted); stroke-width: 2.5; fill: none; }
.panel { opacity: 0; transition: opacity .35s ease; }
.panel.shown { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .panel { transition: none; }
  .token { display: none; }
}
</style>
