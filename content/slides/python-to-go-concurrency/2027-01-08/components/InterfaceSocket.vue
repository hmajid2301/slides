<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// An interface as a socket: any type with a Put method plugs in.
// 0 archive with a Store-shaped socket. 1 S3 plugs in. 2 Memory plugs in.
// 3 Disk has Save, not Put: it doesn't fit, compile error.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `socket-${useId()}`
const s = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(3, Math.trunc(props.step))))

const plugs = [
  { name: 'S3', method: 'Put', fits: true, rest: 0 },
  { name: 'Memory', method: 'Put', fits: true, rest: 135 },
  { name: 'Disk', method: 'Save', fits: false, rest: 270 },
]
// Docked, the plug's tab (local y 25-85, x 230-290) fills the socket (x 730-790, y 195-255).
const DOCK = { x: 500, y: 170 }
const pos = (i: number) => {
  if (s.value !== i + 1) return { x: 30, y: plugs[i].rest }
  return plugs[i].fits ? DOCK : { x: DOCK.x - 90, y: DOCK.y }
}
const captions = [
  'archive takes a Store: anything with a Put method.',
  'S3 has Put, so it fits.',
  'Memory has Put too, so it fits.',
  'Disk has Save, not Put. The compiler rejects it.',
]
</script>

<template>
  <svg class="socket" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">An interface as a socket</title>
    <desc :id="`${id}-desc`">{{ captions[s] }}</desc>

    <!-- archive, with a Store-shaped socket cut into its left edge -->
    <path class="host" d="M730 90 H1150 V300 H730 V255 H790 V195 H730 Z" />
    <text class="code" x="960" y="150" text-anchor="middle">archive(st Store, e)</text>
    <text class="detail" x="960" y="235" text-anchor="middle">Store: needs</text>
    <text class="code small" x="960" y="268" text-anchor="middle">Put(key, body) error</text>
    <text class="socket-label" x="760" y="183" text-anchor="middle">Put</text>

    <!-- types that try to plug in -->
    <g v-for="(p, i) in plugs" :key="p.name" class="plug" :class="{ active: s === i + 1, bad: !p.fits && s === i + 1 }"
      :style="{ transform: `translate(${pos(i).x}px, ${pos(i).y}px)` }">
      <rect class="body" x="0" y="0" width="230" height="110" rx="8" />
      <text class="code" x="115" y="65" text-anchor="middle">{{ p.name }}</text>
      <rect v-if="p.fits" class="tab" x="230" y="25" width="60" height="60" rx="3" />
      <path v-else class="tab" d="M230 25 L300 55 L230 85 Z" />
      <text class="tab-label" :x="p.fits ? 260 : 254" y="61" text-anchor="middle">{{ p.method }}</text>
    </g>

    <g class="fade" :class="{ on: s === 1 || s === 2 }">
      <text class="ok" x="960" y="345" text-anchor="middle">✓ fits</text>
    </g>
    <g class="fade" :class="{ on: s === 3 }">
      <text class="err" x="1150" y="345" text-anchor="end">Disk does not implement Store</text>
      <text class="err" x="1150" y="380" text-anchor="end">(missing method Put)</text>
    </g>
  </svg>
</template>

<style scoped>
.socket { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.host { fill: var(--talk-surface); stroke: var(--talk-accent); stroke-width: 3; stroke-linejoin: round; }
.code { font-size: 28px; font-weight: 700; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.code.small { font-size: 22px; fill: var(--talk-accent); }
.detail { font-size: 20px; fill: var(--talk-muted); }
.socket-label { font-size: 16px; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.plug { transition: transform .7s cubic-bezier(.3, 1.3, .5, 1); }
.plug.bad { animation: bounce .7s ease .55s; }
@keyframes bounce { 0%, 100% { translate: 0 0; } 30% { translate: 30px 0; } 60% { translate: -18px 0; } }
.body { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; transition: stroke .3s ease; }
.tab { fill: var(--talk-paper); stroke: var(--talk-border); stroke-width: 2; transition: stroke .3s ease; }
.plug.active .body, .plug.active .tab { stroke: var(--talk-accent); stroke-width: 3; }
.plug.bad .body, .plug.bad .tab { stroke-dasharray: 7 5; }
.tab-label { font-size: 18px; font-weight: 700; font-family: 'MonoLisa', 'JetBrains Mono', monospace; fill: var(--talk-accent); }
.ok { font-size: 32px; font-weight: 700; fill: var(--talk-accent); }
.err { font-size: 22px; font-weight: 700; fill: var(--talk-accent); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.fade { opacity: 0; transition: opacity .4s ease; }
.fade.on { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .plug, .fade { transition: none; }
  .plug.bad { animation: none; }
}
</style>
