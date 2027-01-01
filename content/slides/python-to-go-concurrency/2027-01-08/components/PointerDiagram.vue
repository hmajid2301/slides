<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// Value vs pointer, side by side. 0 a value: each worker gets its own copy of S3.
// 1 a pointer: every worker points at the one Archiver.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 1 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `ptr-${useId()}`
const s = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 1 : Math.max(0, Math.min(1, Math.trunc(props.step))))
const workers = [715, 900, 1085]
const copies = [{ x: 110, addr: '0xc010' }, { x: 290, addr: '0xc028' }, { x: 470, addr: '0xc040' }]
</script>

<template>
  <svg class="pointer-diagram" viewBox="0 0 1180 330" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Value or pointer</title>
    <desc :id="`${id}-desc`">A value is copied: each worker gets its own S3 at its own memory address. A pointer holds an address: every worker holds 0xc0a0, the address of the one Archiver.</desc>
    <defs>
      <marker :id="id" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto" markerUnits="userSpaceOnUse">
        <path d="M0 0 L8 4 L0 8" fill="none" stroke="currentColor" stroke-width="2" />
      </marker>
    </defs>

    <!-- value: copies -->
    <g>
      <text class="head" x="290" y="28" text-anchor="middle">value · T</text>
      <rect class="box" x="200" y="50" width="180" height="56" rx="8" />
      <text class="code" x="290" y="86" text-anchor="middle">S3</text>
      <g v-for="(c, i) in copies" :key="c.x">
        <path class="ink dashed" :d="`M290 106 L${c.x} 170`" :marker-end="`url(#${id})`" />
        <rect class="box copy" :x="c.x - 70" y="178" width="140" height="50" rx="8" />
        <text class="code small" :x="c.x" y="210" text-anchor="middle">S3</text>
        <text class="addr" :x="c.x" y="252" text-anchor="middle">w{{ i + 1 }} · {{ c.addr }}</text>
      </g>
      <text class="rule" x="290" y="310" text-anchor="middle">small, never changes</text>
    </g>

    <line class="divider" x1="590" y1="20" x2="590" y2="320" />

    <!-- pointer: one shared value -->
    <g class="fade" :class="{ on: s >= 1 }">
      <text class="head" x="900" y="28" text-anchor="middle">pointer · *T</text>
      <g v-for="(x, i) in workers" :key="x">
        <rect class="worker" :x="x - 80" y="52" width="160" height="48" rx="24" />
        <text class="code small" :x="x" y="83" text-anchor="middle">w{{ i + 1 }}: <tspan class="ptr">0xc0a0</tspan></text>
        <path class="ink" :d="`M${x} 100 L${900 + (x - 900) * 0.25} 170`" :marker-end="`url(#${id})`" />
      </g>
      <rect class="box shared" x="790" y="178" width="220" height="66" rx="8" />
      <text class="code" x="900" y="208" text-anchor="middle">Archiver</text>
      <text class="addr" x="900" y="234" text-anchor="middle">at 0xc0a0</text>
      <text class="detail" x="900" y="276" text-anchor="middle">every worker holds its address</text>
      <text class="rule" x="900" y="310" text-anchor="middle">shared or changed</text>
    </g>
  </svg>
</template>

<style scoped>
.pointer-diagram { display: block; width: 100%; max-width: 1000px; height: 290px; margin: 0 auto; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.box { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; }
.box.copy { stroke-dasharray: 6 5; }
.box.shared { stroke: var(--talk-accent); stroke-width: 3; }
.worker { fill: var(--talk-surface); stroke: var(--talk-accent); stroke-width: 2.5; }
.ink { fill: none; stroke: currentColor; stroke-width: 2.2; stroke-linecap: round; }
.dashed { stroke-dasharray: 5 6; opacity: .7; }
.divider { stroke: var(--talk-border); stroke-width: 1.5; stroke-dasharray: 4 6; }
.head { font-size: 20px; font-weight: 700; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; letter-spacing: .04em; }
.code { font-size: 24px; font-weight: 700; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.code.small { font-size: 19px; }
.detail { font-size: 17px; fill: var(--talk-muted); }
.addr { font-size: 17px; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.ptr { fill: var(--talk-accent); }
.rule { font-size: 26px; font-weight: 700; fill: var(--talk-accent); }
.fade { opacity: 0; transition: opacity .4s ease; }
.fade.on { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .fade { transition: none; }
}
</style>
