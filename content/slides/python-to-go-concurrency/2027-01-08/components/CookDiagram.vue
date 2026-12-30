<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, onMounted, onUnmounted, ref, unref, useId } from 'vue'

// Pans are goroutines, chefs are OS threads.
// step 0: one chef moves between six pans (concurrent). step 1: two chefs (parallel).
const props = withDefaults(defineProps<{ step?: number }>(), { step: 1 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `cooks-${useId()}`
const live = computed(() => !unref(isPrintMode) && ['slide', 'presenter'].includes(unref($renderContext)))
const stage = computed(() => live.value ? Math.max(0, Math.min(1, Math.trunc(props.step))) : 1)

const PANS = 6
const panX = (i: number) => 150 + i * 176
const tick = ref(0)
let timer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  if (live.value && !window.matchMedia('(prefers-reduced-motion: reduce)').matches)
    timer = setInterval(() => { tick.value++ }, 900)
})
onUnmounted(() => clearInterval(timer))

// Each chef stands at one pan; with two chefs they take alternate pans.
const cooks = computed(() => stage.value === 0
  ? [tick.value % PANS]
  : [(2 * tick.value) % PANS, (2 * tick.value + 1) % PANS])
const caption = computed(() => stage.value === 0 ? 'One chef, six pans: concurrent' : 'Two chefs: parallel')
</script>

<template>
  <svg class="cook-diagram" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Chefs moving between pans</title>
    <desc :id="`${id}-desc`">Six pans stand for goroutines and chefs for OS threads. {{ caption }}.</desc>

    <text class="heading" x="40" y="44">pans = goroutines</text>
    <text class="heading" x="1140" y="44" text-anchor="end">chefs = OS threads</text>

    <g v-for="i in PANS" :key="i" :transform="`translate(${panX(i - 1)} 260)`">
      <g class="pan" :class="{ on: cooks.includes(i - 1) }">
        <path class="handle" d="M52 0 H104" />
        <ellipse rx="58" ry="22" />
        <path class="steam" d="M-18 -34 q8 -12 0 -24 M0 -34 q8 -12 0 -24 M18 -34 q8 -12 0 -24" />
      </g>
    </g>

    <g v-for="(pan, c) in cooks" :key="c" class="cook" :style="{ transform: `translate(${panX(pan)}px, 170px)` }">
      <text class="chef" text-anchor="middle">🧑‍🍳</text>
    </g>

    <text class="caption" x="590" y="400" text-anchor="middle">{{ caption }}</text>
  </svg>
</template>

<style scoped>
.cook-diagram { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.heading { font-size: 24px; font-weight: 700; fill: var(--talk-muted); }
.label { font-size: 24px; font-weight: 700; }
.caption { font-size: 30px; font-weight: 700; fill: var(--talk-accent); }
.pan ellipse { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 3; transition: fill .3s ease, stroke .3s ease; }
.pan .handle { stroke: var(--talk-border); stroke-width: 10; stroke-linecap: round; }
.pan .steam { fill: none; stroke: var(--talk-accent); stroke-width: 3; stroke-linecap: round; opacity: 0; transition: opacity .3s ease; }
.pan.on ellipse { fill: var(--talk-accent); stroke: var(--talk-accent); }
.pan.on .steam { opacity: 1; }
.cook { transition: transform .6s ease; }
.chef { font-size: 84px; font-family: 'Noto Color Emoji', 'Apple Color Emoji', 'Segoe UI Emoji', sans-serif; }
@media (prefers-reduced-motion: reduce), print {
  .cook, .pan ellipse, .pan .steam { transition: none; }
}
</style>
