<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, onBeforeUnmount, ref, unref, useId, watch } from 'vue'

const props = withDefaults(defineProps<{ step?: number }>(), { step: 4 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `arch-${useId()}`
const live = computed(() => !unref(isPrintMode) && ['slide', 'presenter'].includes(unref($renderContext)))
// Overview, print and export show the finished picture.
// 0 Airflow · 1 run job · 2 transfer log files · 3 parse one file at a time · 4 totals back
const stage = computed(() => live.value ? Math.max(0, Math.min(props.step, 4)) : 4)

const service = { x: 700, y: 164 }
const files = ['001', '002', '003', '004', '005', '006'].map((name, i) => ({ name, y: 52 + i * 60 }))
const report = [
  ['001', 'ok', '10,000'], ['002', 'ok', '10,000'], ['003', 'rejected', 'line 812'],
  ['004', 'ok', '10,000'], ['005', 'ok', '10,000'], ['006', 'ok', '10,000'],
]
const curve = (y: number) => `M${service.x} ${service.y} C840 ${service.y} 840 ${y} 982 ${y}`
// Point on the same cubic Bézier as curve(y); t=0 at the service, t=1 at the endpoint.
function pointAt(y: number, t: number) {
  const u = 1 - t
  const [x0, x1, x2, x3] = [service.x, 840, 840, 982]
  const [y0, y1, y2, y3] = [service.y, service.y, y, y]
  return {
    x: u ** 3 * x0 + 3 * u * u * t * x1 + 3 * u * t * t * x2 + t ** 3 * x3,
    y: u ** 3 * y0 + 3 * u * u * t * y1 + 3 * u * t * t * y2 + t ** 3 * y3,
  }
}

// One file at a time: read it, parse every line, add to the totals, next file.
const OUT = 0.7
const BACK = 0.7
const PAUSE = 0.35
const PER = OUT + BACK + PAUSE
const TOTAL = PER * files.length
const elapsed = ref(TOTAL)
let frame = 0
const reduceMotion = typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches

function play() {
  cancelAnimationFrame(frame)
  const start = performance.now()
  const tick = (now: number) => {
    elapsed.value = Math.min(TOTAL, (now - start) / 1000)
    if (elapsed.value < TOTAL) frame = requestAnimationFrame(tick)
  }
  elapsed.value = 0
  frame = requestAnimationFrame(tick)
}

watch(stage, (now, before) => {
  cancelAnimationFrame(frame)
  if (now < 3) elapsed.value = 0
  // Animate only when the presenter clicks forward into the fetch step.
  else if (now === 3 && before === 2 && !reduceMotion) play()
  else elapsed.value = TOTAL
}, { immediate: true })
onBeforeUnmount(() => cancelAnimationFrame(frame))

const current = computed(() => elapsed.value >= TOTAL ? files.length : Math.floor(elapsed.value / PER))
const done = (i: number) => stage.value >= 3 && (i < current.value || elapsed.value >= TOTAL && i < files.length)
const active = (i: number) => stage.value === 3 && i === current.value && elapsed.value < TOTAL
const token = computed(() => {
  const i = current.value
  if (!active(i)) return null
  const local = elapsed.value - i * PER
  if (local < OUT) return { ...pointAt(files[i].y, local / OUT), label: 'read' }
  if (local < OUT + BACK) return { ...pointAt(files[i].y, 1 - (local - OUT) / BACK), label: 'parse' }
  return null
})

const captions = [
  'Airflow runs the end-of-day jobs.',
  'It starts our aggregation job.',
  'Yesterday\u2019s money transfers: 200 JSON Lines files.',
  'The job reads and parses each file, one at a time, adding to the totals.',
  'The job hands back totals per corridor. File 003 is rejected.',
]
</script>

<template>
  <svg class="arch-diagram" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Transfer log files, aggregation job, totals</title>
    <desc :id="`${id}-desc`">{{ captions[stage] }}</desc>
    <defs>
      <marker :id="id" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto" markerUnits="userSpaceOnUse">
        <path d="M0 0 L8 4 L0 8" fill="none" stroke="currentColor" stroke-width="2" />
      </marker>
    </defs>

    <rect class="box" x="20" y="136" width="190" height="56" rx="5" />
    <text class="label small-label" x="115" y="172" text-anchor="middle">Airflow</text>

    <g class="reveal" :class="{ shown: stage >= 1 }" :aria-hidden="stage < 1">
      <path class="ink trace" d="M210 154 H432" pathLength="1" :marker-end="`url(#${id})`" />
      <text class="request" x="321" y="140" text-anchor="middle">run job</text>
      <rect class="box service" x="440" y="110" width="260" height="108" rx="8" />
      <text class="label" x="570" y="158" text-anchor="middle">aggregate</text>
      <text class="detail" x="570" y="190" text-anchor="middle">end-of-day job</text>
    </g>

    <g class="reveal" :class="{ shown: stage >= 2 }" :aria-hidden="stage < 2">
      <text class="heading" x="1160" y="22" text-anchor="end">transfer logs</text>
      <g v-for="(s, i) in files" :key="s.name" class="endpoint" :class="{ active: active(i), done: done(i) }">
        <rect class="box" x="990" :y="s.y - 22" width="170" height="44" rx="5" />
        <text class="file" x="1075" :y="s.y + 7" text-anchor="middle">part-{{ s.name }}.jsonl</text>
      </g>
    </g>

    <!-- Only the current request is highlighted; finished ones stay as faint lines. -->
    <g class="reveal" :class="{ shown: stage >= 3 }" :aria-hidden="stage < 3">
      <path
        v-for="(s, i) in files" :key="s.name" class="call"
        :class="{ active: active(i), done: done(i) }" :d="curve(s.y)" :marker-end="`url(#${id})`"
      />
      <g v-if="token" class="token" :transform="`translate(${token.x} ${token.y})`">
        <rect x="-34" y="-14" width="68" height="28" rx="4" />
        <text y="6" text-anchor="middle">{{ token.label }}</text>
      </g>
      <text class="request" x="750" y="404">one file at a time</text>
      <text class="detail" x="1160" y="404" text-anchor="end">… 194 more</text>

      <rect class="box" x="420" y="236" width="300" height="182" rx="8" />
      <text class="heading" x="438" y="264">per file</text>
      <g v-for="([name, status, detail], i) in report" :key="name" class="row-wrap" :class="{ shown: done(i) }">
        <text class="row" :class="{ rejected: status === 'rejected' }" x="438" :y="292 + i * 23">
          <tspan font-weight="700">{{ name }}</tspan>
          <tspan x="484">{{ status }}</tspan>
          <tspan class="muted" x="592">{{ detail }}</tspan>
        </text>
      </g>
    </g>

    <g class="reveal" :class="{ shown: stage >= 4 }" :aria-hidden="stage < 4">
      <path class="ink trace reply" d="M432 186 H218" pathLength="1" :marker-end="`url(#${id})`" />
      <text class="request" x="321" y="216" text-anchor="middle">totals</text>
    </g>
  </svg>
</template>

<style scoped>
.arch-diagram { display: block; width: 100%; height: 400px; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.box { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; }
.service { stroke: var(--talk-accent); stroke-width: 3; }
.ink { fill: none; stroke: currentColor; stroke-width: 2.5; stroke-linecap: round; }
.reply { stroke: var(--talk-accent); }
.heading { font-size: 20px; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; letter-spacing: .06em; text-transform: uppercase; }
.file { font-size: 17px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.request { font-size: 22px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; fill: var(--talk-accent); }
.label { font-size: 30px; font-weight: 700; }
.small-label { font-size: 24px; }
.detail { font-size: 20px; fill: var(--talk-muted); }

.call { fill: none; stroke: var(--talk-muted); stroke-width: 2; opacity: 0; transition: opacity .2s ease, stroke .2s ease; }
.call.done { opacity: .45; }
.call.active { opacity: 1; stroke: var(--talk-accent); stroke-width: 3; }
.endpoint .box { transition: stroke .2s ease, fill .2s ease; }
.endpoint.active .box { stroke: var(--talk-accent); stroke-width: 3; }
.endpoint.done .box { stroke: var(--talk-accent); fill: var(--talk-accent-soft); }
.token rect { fill: var(--talk-accent); }
.token text { fill: var(--talk-paper); font-size: 16px; font-weight: 700; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }

.row { font-size: 18px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.row .muted { fill: var(--talk-muted); }
.row.rejected { fill: var(--talk-accent); }
.row-wrap { opacity: 0; transition: opacity .35s ease; }
.row-wrap.shown { opacity: 1; }

.reveal { opacity: 0; transition: opacity .45s ease; }
.reveal.shown { opacity: 1; }
.trace { stroke-dasharray: 1; stroke-dashoffset: 1; transition: stroke-dashoffset .9s ease; }
.shown .trace { stroke-dashoffset: 0; }
@media (prefers-reduced-motion: reduce) {
  .reveal, .trace, .call, .endpoint .box, .row-wrap { transition: none !important; }
}
@media print {
  .reveal, .row-wrap { opacity: 1; }
  .trace { stroke-dashoffset: 0; transition: none; }
}
</style>
