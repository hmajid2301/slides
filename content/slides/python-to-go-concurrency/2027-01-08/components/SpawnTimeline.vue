<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// The main goroutine spawning one goroutine per event, one per click (steps 0-3).
const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `spawn-${useId()}`
const stage = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(3, Math.trunc(props.step))))

const X0 = 330
const MAIN_Y = 50
const H = 44
const children = [1, 2, 3].map(n => ({ n, x: 380 + n * 130, y: MAIN_Y + n * 90 }))
</script>

<template>
  <svg class="spawn-timeline" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">The main goroutine starting others</title>
    <desc :id="`${id}-desc`">The main goroutine runs. Each go archive(e) starts another goroutine; all of them run at the same time.</desc>

    <text class="label" x="40" :y="MAIN_Y + 32">main</text>
    <rect class="main" :x="X0" :y="MAIN_Y" :width="1140 - X0" :height="H" rx="6" />

    <g v-for="c in children" :key="c.n" class="spawned" :class="{ shown: stage >= c.n }" :aria-hidden="stage < c.n">
      <path class="arrow" :d="`M${c.x} ${MAIN_Y + H} V${c.y + H / 2 - 16} Q${c.x} ${c.y + H / 2} ${c.x + 16} ${c.y + H / 2} H${c.x + 36}`" :marker-end="`url(#${id}-arrow)`" />
      <text class="code" x="40" :y="c.y + 30">go archive(e{{ c.n }})</text>
      <rect class="child" :x="c.x + 40" :y="c.y" :width="1140 - c.x - 40" :height="H" rx="6" />
    </g>

    <text class="detail" x="1140" y="410" text-anchor="end">time →</text>

    <defs>
      <marker :id="`${id}-arrow`" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
        <path d="M0 0 L10 5 L0 10 z" class="arrow-head" />
      </marker>
    </defs>
  </svg>
</template>

<style scoped>
.spawn-timeline { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.label { font-size: 28px; font-weight: 700; }
.code { font-size: 26px; font-weight: 700; fill: var(--talk-accent); font-family: var(--slidev-code-font-family, monospace); }
.detail { font-size: 20px; fill: var(--talk-muted); }
.main { fill: var(--talk-ink); }
.child { fill: var(--talk-accent); }
.arrow { fill: none; stroke: var(--talk-accent); stroke-width: 3; }
.arrow-head { fill: var(--talk-accent); }
.spawned { opacity: 0; transition: opacity .35s ease; }
.spawned.shown { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .spawned { transition: none; }
}
</style>
