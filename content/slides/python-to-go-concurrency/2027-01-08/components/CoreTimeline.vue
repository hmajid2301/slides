<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// Python threads (one scrub at a time, the GIL) vs Go workers (scrubs side by side).
// threads/pool · step 0: uploads only, step 1: scrubs and cores.
// both · step 0: threads, step 1: Go workers underneath, same scale.
type Mode = 'threads' | 'pool'
const props = withDefaults(defineProps<{ mode: Mode | 'both', step?: number }>(), { step: 1 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `cores-${useId()}`
const stage = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 1 : Math.max(0, Math.min(1, Math.trunc(props.step))))

const LANES = 4
const ROUNDS = 3
const SCRUB = 60
const WAIT = 150
const X0 = 180

type Block = { kind: 'scrub' | 'wait' | 'blocked', lane: number, start: number, end: number }
// Illustrative schedule. With the GIL a scrub starts only when no other scrub runs; uploads overlap freely.
function schedule(mode: Mode): Block[] {
  const out: Block[] = []
  const ready = Array.from({ length: LANES }, () => 0)
  const rounds = Array.from({ length: LANES }, () => 0)
  let gilFree = 0
  for (let n = 0; n < LANES * ROUNDS; n++) {
    let lane = -1
    for (let i = 0; i < LANES; i++)
      if (rounds[i] < ROUNDS && (lane < 0 || ready[i] < ready[lane])) lane = i
    const start = mode === 'threads' ? Math.max(ready[lane], gilFree) : ready[lane]
    if (start > ready[lane]) out.push({ kind: 'blocked', lane, start: ready[lane], end: start })
    out.push({ kind: 'scrub', lane, start, end: start + SCRUB })
    out.push({ kind: 'wait', lane, start: start + SCRUB, end: start + SCRUB + WAIT })
    gilFree = start + SCRUB
    ready[lane] = start + SCRUB + WAIT
    rounds[lane]++
  }
  return out
}

const both = computed(() => props.mode === 'both')
// Each panel: which schedule, where it sits, lane height, and when it appears.
const panels = computed(() => both.value
  ? [
      { mode: 'threads' as Mode, y: 48, lane: 32, from: 0, title: 'Python threads' },
      { mode: 'pool' as Mode, y: 240, lane: 32, from: 1, title: 'Go workers' },
    ]
  : [{ mode: props.mode as Mode, y: 80, lane: 62, from: 0, title: '' }])
const view = computed(() => panels.value.map((p) => {
  const blocks = schedule(p.mode)
  return {
    ...p,
    blocks,
    finish: Math.max(...blocks.map(b => b.end)),
    name: p.mode === 'threads' ? 'thread' : 'worker',
    lit: p.mode === 'threads' ? 1 : LANES,
    shown: stage.value >= p.from,
  }
}))
const height = (p: { lane: number }) => p.lane * 0.65
const description = computed(() => both.value
  ? 'Top: four Python threads, one scrub at a time. Bottom: four Go workers, scrubs side by side, finishing sooner.'
  : props.mode === 'threads'
    ? 'Four Python threads. Uploads overlap, but only one thread scrubs at a time; the others wait for the GIL. One core busy.'
    : 'Four Go workers. Scrubs run side by side on different cores while other uploads wait on S3.')
</script>

<template>
  <svg class="core-timeline" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Scrub and upload over time</title>
    <desc :id="`${id}-desc`">{{ description }}</desc>

    <g v-for="p in view" :key="p.mode" class="panel" :class="{ shown: p.shown }" :aria-hidden="!p.shown">
      <text v-if="p.title" class="title" x="20" :y="p.y - 14">{{ p.title }}</text>
      <g v-for="lane in LANES" :key="lane">
        <text class="label" :class="{ compact: both }" x="20" :y="p.y + (lane - 1) * p.lane + height(p) * .72">{{ p.name }} {{ lane }}</text>
        <path class="axis" :d="`M${X0} ${p.y + (lane - 1) * p.lane + height(p)} H1160`" />
      </g>
      <g v-for="(blk, i) in p.blocks" :key="i" class="block" :class="[blk.kind, { shown: blk.kind === 'wait' || both || stage >= 1 }]">
        <rect :x="X0 + blk.start" :y="p.y + blk.lane * p.lane + (blk.kind === 'blocked' ? height(p) / 2 - 4 : 0)"
          :width="blk.end - blk.start" :height="blk.kind === 'blocked' ? 8 : height(p)" rx="3" />
      </g>
      <path class="finish" :class="{ shown: both || stage >= 1 }" :d="`M${X0 + p.finish} ${p.y - 6} V${p.y + LANES * p.lane}`" />
      <g class="cores" :class="{ shown: both || stage >= 1 }" :transform="both ? `translate(1046 ${p.y - 14})` : 'translate(20 352)'">
        <text v-if="!both" class="label">cores</text>
        <circle v-for="c in LANES" :key="c" :cx="(both ? 0 : 140) + (c - 1) * 34" cy="-6" r="11" class="core" :class="{ on: c <= p.lit }" />
      </g>
    </g>

    <g class="legend" :class="{ shown: both || stage >= 1 }" :transform="both ? 'translate(20 404)' : 'translate(470 352)'">
      <rect class="key scrub-key" x="0" y="-18" width="28" height="18" rx="3" />
      <text class="detail" x="38" y="-3">scrub (CPU)</text>
      <rect class="key wait-key" x="200" y="-18" width="28" height="18" rx="3" />
      <text class="detail" x="238" y="-3">wait for S3</text>
      <template v-if="mode !== 'pool'">
        <rect class="key blocked-key" x="400" y="-13" width="28" height="8" rx="2" />
        <text class="detail" x="438" y="-3">wait for the GIL</text>
      </template>
    </g>
    <text class="detail" x="1160" y="404" text-anchor="end">time →</text>
  </svg>
</template>

<style scoped>
.core-timeline { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.title { font-size: 24px; font-weight: 700; fill: var(--talk-accent); }
.label { font-size: 24px; font-weight: 600; }
.label.compact { font-size: 19px; }
.detail { font-size: 20px; fill: var(--talk-muted); }
.axis { fill: none; stroke: var(--talk-border); stroke-width: 1.5; }
.panel, .block, .finish, .cores, .legend { opacity: 0; transition: opacity .35s ease; }
.panel.shown, .block.shown, .finish.shown, .cores.shown, .legend.shown { opacity: 1; }
.wait rect, .wait-key { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 1.5; }
.scrub rect, .scrub-key { fill: var(--talk-accent); }
.blocked rect, .blocked-key { fill: none; stroke: var(--talk-accent); stroke-width: 1.5; stroke-dasharray: 4 4; }
.finish { stroke: var(--talk-ink); stroke-width: 2; stroke-dasharray: 2 6; }
.core { fill: var(--talk-paper); stroke: var(--talk-border); stroke-width: 2; }
.core.on { fill: var(--talk-accent); stroke: var(--talk-accent); }
@media (prefers-reduced-motion: reduce), print {
  .panel, .block, .finish, .cores, .legend { transition: none; }
}
</style>
