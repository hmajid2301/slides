<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const markerId = `pool-arrow-${useId()}`
// Overview, print and export must tell the whole story without playing clicks.
const stage = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(props.step, 3)))
const workers = [150, 254]
const nodes = [
  { label: 'producer', x: 16, y: 202, width: 160, step: 0 },
  { label: 'jobs', x: 240, y: 202, width: 130, step: 0 },
  ...workers.map((y, i) => ({ label: `worker ${i + 1}`, x: 450, y, width: 190, step: 1 })),
  { label: 'results', x: 730, y: 202, width: 140, step: 2 },
  { label: 'collector', x: 960, y: 202, width: 190, step: 2 },
]
const edges = [
  { d: 'M176 202 H230', step: 0 },
  ...workers.map(y => ({ d: `M370 202 H410 V${y} H440`, step: 1 })),
  ...workers.map(y => ({ d: `M640 ${y} H680 V202 H720`, step: 2 })),
  { d: 'M870 202 H950', step: 2 },
]
const captions = [
  '0 · The producer hands off one file path. No growing job queue.',
  '1 · Workers parse different files on different cores.',
  '2 · Workers send per-file totals to one collector.',
  '3 · Stop handing out files, then wait for workers and close results.',
]
</script>

<template>
  <svg class="pool-diagram" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${markerId}-title ${markerId}-description`">
    <title :id="`${markerId}-title`">Bounded work, one report owner, explicit shutdown</title>
    <desc :id="`${markerId}-description`">{{ captions[stage] }} One producer sends file paths through jobs to the workers. Workers parse files and send per-file totals to one collector. Cancelling the context stops dispatch; the collector keeps receiving until the coordinator closes results. Two workers per batch, as in the runnable service.</desc>
    <defs>
      <marker :id="markerId" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto" markerUnits="userSpaceOnUse">
        <path d="M0 0 L8 4 L0 8" fill="none" stroke="currentColor" stroke-width="2" />
      </marker>
    </defs>

    <g v-for="(edge, i) in edges" :key="i" class="reveal" :class="{ shown: stage >= edge.step }" :aria-hidden="stage < edge.step">
      <path class="ink trace" :d="edge.d" pathLength="1" :marker-end="`url(#${markerId})`" />
    </g>

    <g v-for="node in nodes" :key="node.label" class="reveal" :class="{ shown: stage >= node.step }" :aria-hidden="stage < node.step">
      <rect class="node" :x="node.x" :y="node.y - 35" :width="node.width" height="70" rx="5" />
      <text class="node-label" :x="node.x + node.width / 2" :y="node.y + 9" text-anchor="middle">{{ node.label }}</text>
    </g>

    <!-- Work tokens change position only when the presenter advances a stage. -->
    <g v-if="stage < 3" class="tokens" aria-hidden="true">
      <g v-for="(y, i) in (stage === 1 ? workers : [202])" :key="i" :transform="`translate(${stage === 0 ? 305 : stage === 1 ? 545 : 1055}, ${stage === 1 ? y + 46 : 264})`">
        <rect x="-44" y="-13" width="88" height="26" rx="4" />
        <text y="6" text-anchor="middle">{{ stage === 2 ? 'totals' : ['001', '002'][i] }}</text>
      </g>
    </g>

    <g class="reveal stop" :class="{ shown: stage >= 3 }" :aria-hidden="stage < 3">
      <text x="590" y="24" text-anchor="middle">cancel</text>
      <rect class="ink" x="438" y="100" width="214" height="204" rx="8" stroke-dasharray="5 6" />
      <path class="ink trace" d="M96 52 H545 M96 52 V157 M305 52 V157 M545 52 V98" pathLength="1" />
      <g v-for="x in [96, 305, 545]" :key="x">
        <path class="ink" :d="`M${x - 5} ${x === 545 ? 92 : 151} l5 6 l5 -6`" />
      </g>
    </g>
  </svg>
</template>

<style scoped>
.pool-diagram { display: block; width: 100%; height: auto; color: var(--talk-ink, #24211d); font-family: inherit; overflow: visible; }
.ink { fill: none; stroke: currentColor; stroke-width: 2.5; stroke-linejoin: round; stroke-linecap: round; }
.node { fill: var(--talk-paper, #faf8f3); stroke: currentColor; stroke-width: 2.5; }
.node-label { fill: currentColor; font-size: 27px; font-weight: 600; }
.reveal { opacity: 0; transition: opacity .2s ease; }
.reveal.shown { opacity: 1; }
.trace { stroke-dasharray: 1; stroke-dashoffset: 1; transition: stroke-dashoffset .55s ease; }
.shown .trace { stroke-dashoffset: 0; }
.stop { color: var(--talk-accent, #a9432e); font-size: 23px; fill: currentColor; }
.tokens rect { fill: var(--talk-paper, #faf8f3); stroke: var(--talk-accent, #a9432e); stroke-width: 2; }
.tokens text { fill: var(--talk-accent, #a9432e); font-size: 20px; font-family: monospace; }
@media (prefers-reduced-motion: reduce) {
  .reveal, .trace { transition: none; }
}
@media print {
  .reveal { opacity: 1; }
  .trace { stroke-dashoffset: 0; transition: none; }
}
</style>
