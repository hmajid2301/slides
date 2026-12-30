<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// A rolling deploy: each old pod gets SIGTERM, stops getting traffic, drains its queue, exits.
// 0 two v1 · 1 v2 starts · 2 first v1 gets SIGTERM, queue still full (the question)
// 3 it drains · 4 it exits, replaced; second v1 drains · 5 all v2
// The opening slide stops at 2; the payoff slide passes step + 2.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 5 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `roll-${useId()}`
const live = computed(() => !unref(isPrintMode) && ['slide', 'presenter'].includes(unref($renderContext)))
const stage = computed(() => live.value ? Math.max(0, Math.min(5, Math.trunc(props.step))) : Math.trunc(props.step) <= 2 ? 2 : 5)

type Pod = { ver: string, state: 'serving' | 'sigterm' | 'draining' | 'exited' | 'empty', queue: number }
const S = (ver: string, queue: number): Pod => ({ ver, state: 'serving', queue })
const T = (ver: string): Pod => ({ ver, state: 'sigterm', queue: 3 })
const D = (ver: string): Pod => ({ ver, state: 'draining', queue: 0 })
const X = (ver: string): Pod => ({ ver, state: 'exited', queue: 0 })
const E: Pod = { ver: '', state: 'empty', queue: 0 }
const frames: Pod[][] = [
  [S('v1', 3), S('v1', 3), E],
  [S('v1', 3), S('v1', 3), S('v2', 1)],
  [T('v1'), S('v1', 3), S('v2', 2)],
  [D('v1'), S('v1', 3), S('v2', 2)],
  [S('v2', 1), D('v1'), S('v2', 2)],
  [S('v2', 2), X('v1'), S('v2', 2)],
]
const pods = computed(() => frames[stage.value])
const PX = [470, 740, 1010]
const caption = computed(() => [
  'Two v1 pods take traffic',
  'v2 starts; traffic is shared',
  'v1 gets SIGTERM. What about its queue?',
  'No new requests; it drains its queue',
  'Drained, it exits; the next v1 does the same',
  'All v2. No event lost',
][stage.value])
const status = (p: Pod) => ({ serving: 'serving', sigterm: 'SIGTERM', draining: 'SIGTERM \u00b7 draining', exited: 'exited \u2713', empty: '' })[p.state]
</script>

<template>
  <svg class="rolling" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Rolling deploy</title>
    <desc :id="`${id}-desc`">{{ caption }}.</desc>

    <rect class="box" x="30" y="160" width="190" height="90" rx="10" />
    <text class="label" x="125" y="200" text-anchor="middle">load</text>
    <text class="label" x="125" y="230" text-anchor="middle">balancer</text>

    <g v-for="(p, i) in pods" :key="i">
      <path v-if="p.state === 'serving'" class="traffic" :class="{ animated: live }" :d="`M220 190 C300 60 ${PX[i] - 80} 50 ${PX[i]} 124`" />
      <g class="pod" :class="p.state" :transform="`translate(${PX[i]} 130)`">
        <rect x="-115" y="0" width="230" height="150" rx="12" />
        <text class="ver" x="0" y="42" text-anchor="middle">{{ p.ver }}</text>
        <g v-if="p.state !== 'empty'">
          <rect v-for="k in 4" :key="k" class="slot" :class="{ full: k > 4 - p.queue }" :x="-82 + (k - 1) * 42" y="62" width="34" height="30" rx="4"
            :style="{ transitionDelay: p.state === 'draining' ? `${(k - 1) * 0.45}s` : '0s' }" />
          <text class="status" x="0" y="128" text-anchor="middle">{{ status(p) }}</text>
        </g>
      </g>
    </g>

    <text class="caption" x="590" y="370" text-anchor="middle">{{ caption }}</text>
  </svg>
</template>

<style scoped>
.rolling { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.box { fill: var(--talk-surface); stroke: var(--talk-ink); stroke-width: 2.5; }
.label { font-size: 24px; font-weight: 700; }
.caption { font-size: 28px; font-weight: 700; fill: var(--talk-accent); }
.traffic { fill: none; stroke: var(--talk-muted); stroke-width: 3; stroke-dasharray: 10 8; }
.traffic.animated { animation: flow 1s linear infinite; }
@keyframes flow { to { stroke-dashoffset: -18; } }
.pod > rect { fill: var(--talk-surface); stroke: var(--talk-ink); stroke-width: 2.5; transition: stroke .35s ease, opacity .35s ease; }
.pod.empty > rect { fill: none; stroke: var(--talk-border); stroke-dasharray: 8 6; }
.pod.draining > rect, .pod.sigterm > rect { stroke: var(--talk-accent); stroke-width: 3.5; }
.pod.exited { opacity: .45; }
.pod.exited > rect { stroke-dasharray: 8 6; }
.ver { font-size: 30px; font-weight: 800; font-family: var(--slidev-code-font-family, monospace); }
.status { font-size: 19px; font-weight: 700; fill: var(--talk-muted); }
.pod.draining .status, .pod.sigterm .status { fill: var(--talk-accent); }
.slot { fill: var(--talk-paper); stroke: var(--talk-border); stroke-width: 1.5; transition: fill .3s ease, stroke .3s ease; }
.slot.full { fill: var(--talk-accent); stroke: var(--talk-accent); }
@media (prefers-reduced-motion: reduce), print {
  .traffic.animated { animation: none; }
  .slot, .pod > rect { transition: none; }
}
</style>
