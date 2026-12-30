<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, onMounted, onUnmounted, ref, unref, useId } from 'vue'

// One system that keeps breaking. Each beat is a slide; step 0 sets the scene, step 1 shows what breaks.
// 0 happy path · 1 Python loop · 3 Celery · 4 Go port · 5 go per event · 6 one consumer · 7 pool · 8 deploy · 9 drained
// plain: just the architecture, no chart, numbers or caption.
// Beats 7 and 9 count the WaitGroup: 7 starts a worker per step (wg 1→4), 9 finishes one per step (wg 4→0).
const props = withDefaults(defineProps<{ beat: number, step?: number, plain?: boolean }>(), { step: 1, plain: false })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `system-${useId()}`
const live = computed(() => !unref(isPrintMode) && ['slide', 'presenter'].includes(unref($renderContext)))
// Overview, print and export show the broken state.
const broken = computed(() => !live.value || props.step >= 1)
const b = computed(() => props.beat)

const service = computed(() => b.value === 0 ? 'service' : b.value === 3 ? 'web' : b.value <= 3 ? 'Python' : 'Go')
const hasQueue = computed(() => b.value >= 6)
const workers = computed(() => b.value === 6 ? [202] : b.value >= 7 ? [130, 178, 226, 274] : [])
const piling = computed(() => broken.value && [1, 4, 6].includes(b.value))
const sequential = computed(() => [1, 4].includes(b.value))
const flood = [118, 146, 174, 202, 230, 258, 286].map((y, i) => ({ y, delay: `${(i * 0.17).toFixed(2)}s` }))

const captions: Record<number, string> = {
  1: 'Requests wait', 3: 'Two clusters', 4: 'One at a time', 5: 'Half lost',
  6: 'Queue full', 7: 'Nothing lost', 8: 'Lost on deploy?', 9: 'Drained',
}
// WaitGroup count for the pool beats; steps 1-4 add or finish one worker each.
const wgSteps = computed(() => live.value ? Math.max(0, Math.min(4, Math.trunc(props.step))) : 4)
const wg = computed(() => b.value === 7 ? wgSteps.value : b.value === 8 ? 4 : b.value === 9 ? 4 - wgSteps.value : 0)
// Beat 7: the queue fills while no worker runs, then drains as each one starts.
const queued = computed(() => b.value === 7 ? [6, 5, 4, 2, 1][wg.value]
  : ({ 6: broken.value ? 6 : 2, 8: broken.value ? 4 : 1, 9: 0 } as Record<number, number>)[b.value] ?? 0)
const counting = computed(() => [7, 9].includes(b.value))
const settled = computed(() => !counting.value || wgSteps.value === 4)
const workerOn = (i: number) => b.value !== 7 || i < wg.value
const workerDone = (i: number) => b.value === 9 && i < wgSteps.value
const caption = computed(() => broken.value && settled.value ? captions[b.value] ?? '' : '')
// Work completing: each running worker finishes a job per token loop (1.6 s).
const uploaded = ref(0)
let tick: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  if (live.value && (b.value === 7 || b.value === 8))
    tick = setInterval(() => { uploaded.value += wg.value * 0.1 / 1.6 }, 100)
})
onUnmounted(() => clearInterval(tick))
// Measured by examples/archiver/demo.py (see demo-output.txt).
const stats: Record<number, string> = {
  1: '18 req/s · p99 1.0 s', 4: '34 req/s · p99 0.5 s', 5: '259 req/s · 51% lost',
  6: '9 req/s · p99 7.0 s', 7: '114 req/s · 0% lost',
}
const stat = computed(() => broken.value && settled.value ? stats[b.value] ?? '' : '')
// Malwarebytes' three attempts, in order.
const attempts: Record<number, string> = { 5: 'attempt 1', 6: 'attempt 2', 7: 'attempt 3' }

// Illustrative p99 shape per beat, in a 260×150 box: low is good.
const lines: Record<number, number[]> = {
  0: [.15, .15, .15, .15, .15, .15], 1: [.15, .45, .8, .85, .85, .85], 3: [.15, .25, .3, .3, .3, .3],
  4: [.15, .4, .7, .75, .75, .75], 5: [.15, .15, .12, .12, .12, .12], 6: [.15, .2, .35, .55, .75, .95],
  7: [.15, .15, .15, .15, .15, .15], 8: [.15, .15, .15, .15, .15, .15], 9: [.15, .15, .15, .15, .15, .15],
}
const chart = computed(() => {
  const ys = broken.value || [0, 7, 9].includes(b.value) ? lines[b.value] : lines[0]
  return ys.map((y, i) => `${i * 52},${150 - y * 150}`).join(' ')
})
const descriptions: Record<number, string> = {
  0: 'Clients send batches of events. The service scrubs each event and writes it to S3.',
  1: 'The Python service scrubs and uploads one event at a time. Requests pile up; latency is high.',
  3: 'Celery: the web service puts tasks on a broker; a second cluster of workers uploads to S3.',
  4: 'The Go port still handles one event at a time. Requests still pile up.',
  5: 'One goroutine per event floods S3, which answers 503 SlowDown. Clients still get 200 OK; about half the events are lost.',
  6: 'A queue with one consumer. The queue fills, the handler blocks, latency climbs.',
  7: 'Four workers read the same queue. Latency is flat.',
  8: 'A deploy sends SIGTERM while events are still queued.',
  9: 'The queue is closed, the workers finish what is queued, then the service exits.',
}
</script>

<template>
  <svg class="system-diagram" :data-beat="b" :viewBox="plain ? '0 70 880 280' : '0 0 1180 420'" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Clients, service, S3</title>
    <desc :id="`${id}-desc`">{{ descriptions[b] }}</desc>
    <defs>
      <marker :id="id" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto" markerUnits="userSpaceOnUse">
        <path d="M0 0 L8 4 L0 8" fill="none" stroke="currentColor" stroke-width="2" />
      </marker>
    </defs>

    <!-- clients -->
    <rect class="box" x="20" y="170" width="140" height="64" rx="5" />
    <text class="label small" x="90" y="211" text-anchor="middle">clients</text>
    <path class="ink" d="M160 202 H212" :marker-end="`url(#${id})`" />
    <g class="pile" :class="{ shown: piling }" aria-hidden="true">
      <rect v-for="i in 5" :key="i" x="172" :y="96 + i * 12" width="30" height="8" rx="2" :style="{ transitionDelay: `${i * 0.12}s` }" />
      <text class="detail" x="187" y="92" text-anchor="middle">waiting</text>
    </g>

    <!-- service -->
    <rect class="box service" x="220" y="132" width="240" height="140" rx="8" :class="{ alarm: b === 8 && broken }" />
    <text class="label" x="340" y="186" text-anchor="middle">{{ service }}</text>
    <g v-if="sequential" class="steps" :class="{ busy: broken }">
      <rect class="step scrub" x="246" y="214" width="88" height="34" rx="4" />
      <text class="step-text" x="290" y="237" text-anchor="middle">scrub</text>
      <rect class="step upload" x="346" y="214" width="88" height="34" rx="4" />
      <text class="step-text" x="390" y="237" text-anchor="middle">upload</text>
    </g>
    <text v-else-if="b !== 3" class="detail" x="340" y="236" text-anchor="middle">scrub + upload</text>
    <text v-else class="detail" x="340" y="236" text-anchor="middle">enqueue task</text>

    <!-- happy path / sequential: one arrow to S3 -->
    <g v-if="b <= 1 || b === 4">
      <path class="ink" d="M460 202 H722" :marker-end="`url(#${id})`" />
      <g class="token-run" aria-hidden="true">
        <rect class="token" x="470" y="190" width="40" height="24" rx="4" />
      </g>
      <text class="request" x="591" y="186" text-anchor="middle">one event at a time</text>
    </g>

    <!-- Celery: broker + second deployment -->
    <g v-if="b === 3" class="grow" :class="{ shown: broken }">
      <path class="ink" d="M460 202 H492" :marker-end="`url(#${id})`" />
      <rect class="box" x="500" y="176" width="110" height="52" rx="5" />
      <text class="label small" x="555" y="210" text-anchor="middle">broker</text>
      <rect class="cluster" x="620" y="110" width="104" height="196" rx="8" />
      <text class="detail" x="672" y="330" text-anchor="middle">2nd deploy</text>
      <g v-for="y in [130, 186, 242]" :key="y">
        <path class="ink thin" :d="`M610 202 L630 ${y + 22}`" />
        <rect class="box" x="630" :y="y" width="84" height="44" rx="4" />
        <text class="tiny" x="672" :y="y + 28" text-anchor="middle">worker</text>
        <path class="ink thin" :d="`M714 ${y + 22} L728 202`" />
      </g>
    </g>

    <!-- go per event: unbounded fan-out -->
    <g v-if="b === 5">
      <g v-for="(f, i) in flood" :key="f.y" class="fan" :class="{ shown: broken || i === 3 }">
        <path class="ink thin" :d="`M460 202 L722 ${f.y}`" />
        <rect class="token flood-token" x="466" y="194" width="22" height="16" rx="3"
          :style="{ '--dx': '234px', '--dy': `${f.y - 202}px`, animationDelay: f.delay }" />
      </g>
      <text class="request" x="591" y="96" text-anchor="middle">a goroutine per event</text>
      <g class="grow" :class="{ shown: broken }">
        <path class="ink ok" d="M220 224 H168" :marker-end="`url(#${id})`" />
        <text class="request" x="90" y="266" text-anchor="middle">200 OK</text>
      </g>
      <g class="errors" :class="{ shown: broken }" aria-hidden="true">
        <text v-for="(x, i) in [520, 600, 680]" :key="x" class="err" :x="x" y="350" :style="{ animationDelay: `${i * 0.5}s` }">err</text>
      </g>
    </g>

    <!-- queue between service and S3 -->
    <g v-if="hasQueue">
      <path class="ink" d="M460 202 H492" :marker-end="`url(#${id})`" />
      <rect class="box queue" :class="{ closed: b === 9 }" x="500" y="176" width="140" height="52" rx="5" />
      <rect v-for="i in 6" :key="i" class="slot" :class="{ full: i > 6 - queued }" :x="484 + i * 22" y="186" width="16" height="32" rx="2"
        :style="{ transitionDelay: `${(i - 1) * 0.15}s` }" />
      <text class="detail" x="570" y="160" text-anchor="middle">{{ b === 9 ? 'closed' : 'jobs' }}</text>
      <g v-for="(y, i) in workers" :key="y" class="worker" :class="{ done: workerDone(i), off: !workerOn(i) }"
        :style="{ transitionDelay: counting ? '0s' : `${i * 0.35}s` }">
        <path class="ink thin" :d="`M640 202 L652 ${y}`" />
        <circle cx="676" :cy="y" r="22" />
        <text class="tiny" x="676" :y="y + 6" text-anchor="middle">{{ workerDone(i) ? '✓' : workers.length > 1 ? `w${i + 1}` : 'w' }}</text>
        <path class="ink thin" :d="`M698 ${y} L722 202`" />
        <rect v-if="live && b >= 7 && workerOn(i) && !workerDone(i) && b !== 9" class="token job" x="-7" y="-6" width="14" height="12" rx="2">
          <animateMotion :path="`M640 202 L654 ${y} L698 ${y} L722 202`" dur="1.6s" :begin="`${-i * 0.4}s`" repeatCount="indefinite" />
        </rect>
      </g>
      <!-- data coming in: batches from clients, through the handler, into the queue -->
      <template v-if="live && (b === 7 || b === 8)">
        <rect v-for="k in 3" :key="`in${k}`" class="token job" x="-9" y="-7" width="18" height="14" rx="3">
          <animateMotion path="M160 202 H500" dur="1.8s" :begin="`${-(k - 1) * 0.6}s`" repeatCount="indefinite" />
        </rect>
      </template>
      <text v-if="b >= 7" class="wg" x="676" y="330" text-anchor="middle">wg = {{ wg }}</text>
      <text v-if="live && (b === 7 || b === 8)" class="done-count" x="790" y="270" text-anchor="middle">✓ {{ Math.floor(uploaded) }} uploaded</text>
      <text v-if="b === 9 && wg === 0" class="request" x="676" y="356" text-anchor="middle">Wait() returns</text>
      <text v-if="b === 6" class="request" x="676" y="252" text-anchor="middle">one</text>
    </g>

    <!-- SIGTERM -->
    <g class="grow bolt" :class="{ shown: b === 8 && broken }" aria-hidden="true">
      <path d="M350 40 L322 92 H346 L328 130 L378 72 H352 L372 40 Z" />
      <text class="request hot" x="390" y="76">SIGTERM</text>
    </g>

    <!-- S3 -->
    <rect class="box s3" :class="{ throttled: b === 5 && broken }" x="730" y="162" width="120" height="80" rx="6" />
    <text class="label small" x="790" :y="b === 5 && broken ? 200 : 211" text-anchor="middle">S3</text>
    <text v-if="b === 5 && broken" class="request hot" x="790" y="228" text-anchor="middle">503</text>

    <!-- latency chart -->
    <g v-if="!plain">
      <text class="heading" x="900" y="120">p99 latency</text>
      <g transform="translate(900 140)">
        <path class="axis" d="M0 0 V150 H260" />
        <polyline class="latency" :class="{ bad: broken && [1, 4, 6].includes(b) }" :points="chart" />
      </g>
      <text class="tiny muted" x="1160" y="318" text-anchor="end">illustrative</text>
      <text class="stat" x="900" y="356">{{ stat }}</text>
      <text v-if="attempts[b]" class="heading" x="20" y="40">{{ attempts[b] }}</text>
      <text class="caption" x="20" y="396">{{ caption }}</text>
    </g>
  </svg>
</template>

<style scoped>
.system-diagram { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.box { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; transition: stroke .3s ease, fill .3s ease; }
.service { stroke: var(--talk-accent); stroke-width: 3; }
.ink { fill: none; stroke: currentColor; stroke-width: 2.5; stroke-linecap: round; }
.thin { stroke-width: 1.6; opacity: .7; }
.label { font-size: 30px; font-weight: 700; }
.small { font-size: 24px; }
.tiny { font-size: 16px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.muted { fill: var(--talk-muted); }
.detail { font-size: 19px; fill: var(--talk-muted); }
.heading { font-size: 18px; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; letter-spacing: .06em; text-transform: uppercase; }
.request { font-size: 20px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; fill: var(--talk-accent); }
.hot { font-weight: 700; }
.caption { font-size: 40px; font-weight: 700; fill: var(--talk-accent); }
.stat { font-size: 22px; font-weight: 600; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.ok { stroke: var(--talk-accent); }

.token { fill: var(--talk-accent); }
.token-run rect { animation: run 1.8s linear infinite; }
@keyframes run { from { transform: translateX(0); } 70% { transform: translateX(200px); opacity: 1; } to { transform: translateX(200px); opacity: 0; } }

.steps .step { fill: var(--talk-paper); stroke: var(--talk-border); stroke-width: 2; }
.step-text { font-size: 17px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.steps.busy .scrub { animation: blink 1.8s steps(1) infinite; }
.steps.busy .upload { animation: blink 1.8s steps(1) infinite; animation-delay: .9s; }
@keyframes blink { 0% { fill: var(--talk-accent-soft); stroke: var(--talk-accent); } 50% { fill: var(--talk-paper); stroke: var(--talk-border); } }

.pile rect { fill: var(--talk-accent); opacity: 0; transition: opacity .3s ease; }
.pile text { opacity: 0; transition: opacity .3s ease; }
.pile.shown rect, .pile.shown text { opacity: 1; }

.grow { opacity: 0; transition: opacity .45s ease; }
.grow.shown { opacity: 1; }
.cluster { fill: none; stroke: var(--talk-accent); stroke-width: 2; stroke-dasharray: 6 6; }

.fan { opacity: 0; transition: opacity .3s ease; }
.fan.shown { opacity: 1; }
.flood-token { animation: fly 1.2s linear infinite; }
@keyframes fly { from { transform: translate(0, 0); } to { transform: translate(var(--dx), var(--dy)); } }
.errors { opacity: 0; transition: opacity .3s ease; }
.errors.shown { opacity: 1; }
.err { font-size: 20px; font-weight: 700; fill: var(--talk-accent); font-family: 'MonoLisa', 'JetBrains Mono', monospace; animation: fall 1.5s ease-in infinite; }
@keyframes fall { from { transform: translateY(-24px); opacity: 1; } to { transform: translateY(36px); opacity: 0; } }
.s3.throttled, .service.alarm { stroke: var(--talk-accent); stroke-width: 4; fill: var(--talk-accent-soft); }

.slot { fill: var(--talk-paper); stroke: var(--talk-border); stroke-width: 1.5; transition: fill .3s ease, stroke .3s ease; }
.slot.full { fill: var(--talk-accent); stroke: var(--talk-accent); }
.queue.closed { stroke-dasharray: 6 5; }
.worker circle { fill: var(--talk-surface); stroke: var(--talk-accent); stroke-width: 2.5; transition: opacity .4s ease, fill .4s ease; }
.worker.done circle { fill: var(--talk-paper); stroke: var(--talk-border); }
.worker.done { opacity: .55; transition: opacity .4s ease; }
.worker { transition: opacity .4s ease; }
.worker.off { opacity: 0; }
.wg { font-size: 22px; font-weight: 700; fill: var(--talk-accent); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.job { fill: var(--talk-accent); }
.done-count { font-size: 18px; font-weight: 700; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.bolt path { fill: var(--talk-accent); }

.axis { fill: none; stroke: var(--talk-border); stroke-width: 1.5; }
.latency { fill: none; stroke: var(--talk-ink); stroke-width: 3.5; stroke-linejoin: round; stroke-linecap: round; transition: stroke .3s ease; }
.latency.bad { stroke: var(--talk-accent); }
.latency { transition: stroke .3s ease; }

@media (prefers-reduced-motion: reduce) {
  .token-run rect, .flood-token, .err, .steps.busy .scrub, .steps.busy .upload { animation: none; }
  .job { display: none; }
  .box, .pile rect, .grow, .fan, .slot, .worker circle { transition: none; }
}
@media print {
  .token-run rect, .flood-token, .err, .steps .step { animation: none !important; }
}
</style>
