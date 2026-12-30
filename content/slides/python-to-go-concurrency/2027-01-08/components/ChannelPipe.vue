<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// What a channel does, before the code.
// step 0: handler holds three events. step 1: it sends them into jobs. step 2: a worker receives the first.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 2 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `pipe-${useId()}`
const stage = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 2 : Math.max(0, Math.min(2, Math.trunc(props.step))))

// Slot centres, receiving end first.
const SLOTS = [760, 660, 560, 460]
const tokens = computed(() => [1, 2, 3].map((n) => {
  const s = stage.value
  if (s === 0) return { n, x: 150, y: 150 + (n - 1) * 62 }
  if (s === 1) return { n, x: SLOTS[n - 1], y: 212 }
  return n === 1 ? { n, x: 1030, y: 212 } : { n, x: SLOTS[n - 2], y: 212 }
}))
const caption = computed(() => ['', 'send: jobs <- e', 'receive: first in, first out'][stage.value])
</script>

<template>
  <svg class="channel-pipe" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">A channel between two goroutines</title>
    <desc :id="`${id}-desc`">The handler sends events into the jobs channel; a worker receives them from the other end in order.</desc>

    <rect class="box" x="40" y="110" width="220" height="210" rx="10" />
    <text class="label" x="150" y="96" text-anchor="middle">handler</text>

    <path class="pipe" d="M300 180 H820 M300 244 H820" />
    <path v-for="x in SLOTS" :key="x" class="slot" :d="`M${x - 50} 186 V238`" />
    <text class="code" x="560" y="140" text-anchor="middle">jobs</text>
    <path class="flow" d="M300 300 H820" :marker-end="`url(#${id}-arrow)`" />

    <rect class="box" x="920" y="110" width="220" height="210" rx="10" />
    <text class="label" x="1030" y="96" text-anchor="middle">worker</text>

    <g v-for="t in tokens" :key="t.n" class="token" :class="{ busy: stage === 2 && t.n === 1 }" :style="{ transform: `translate(${t.x}px, ${t.y}px)` }">
      <rect x="-38" y="-22" width="76" height="44" rx="6" />
      <text y="8" text-anchor="middle">e{{ t.n }}</text>
    </g>

    <text class="caption" x="560" y="380" text-anchor="middle">{{ caption }}</text>

    <defs>
      <marker :id="`${id}-arrow`" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="8" markerHeight="8" orient="auto">
        <path d="M0 0 L10 5 L0 10 z" class="arrow-head" />
      </marker>
    </defs>
  </svg>
</template>

<style scoped>
.channel-pipe { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.label { font-size: 28px; font-weight: 700; }
.code { font-size: 28px; font-weight: 700; fill: var(--talk-accent); font-family: var(--slidev-code-font-family, monospace); }
.caption { font-size: 26px; font-weight: 700; fill: var(--talk-accent); font-family: var(--slidev-code-font-family, monospace); }
.box { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; }
.pipe { stroke: var(--talk-ink); stroke-width: 4; fill: none; }
.slot { stroke: var(--talk-border); stroke-width: 2; }
.flow { stroke: var(--talk-muted); stroke-width: 2; stroke-dasharray: 6 6; fill: none; }
.arrow-head { fill: var(--talk-muted); }
.token { transition: transform .6s ease; }
.token rect { fill: var(--talk-accent); }
.token.busy rect { fill: var(--talk-ink); }
.token text { font-size: 22px; font-weight: 800; fill: var(--talk-paper); font-family: var(--slidev-code-font-family, monospace); }
@media (prefers-reduced-motion: reduce), print {
  .token { transition: none; }
}
</style>
