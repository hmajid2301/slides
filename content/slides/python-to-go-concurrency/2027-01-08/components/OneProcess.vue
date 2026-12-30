<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// The usual background-job setup collapsing into one Go process.
// 0 web, broker and a worker cluster: three things to deploy.
// 1 one process around all three. 2 web → handler. 3 broker → jobs channel. 4 workers → goroutines.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 4 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `one-${useId()}`
const s = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 4 : Math.max(0, Math.min(4, Math.trunc(props.step))))

const workers = [124, 186, 248]
const captions = [
  'Web servers put jobs on a broker; a separate worker cluster uploads to S3. Three things to deploy.',
  'In Go, all three live in one process.',
  'The web tier becomes the HTTP handler.',
  'The broker becomes a channel called jobs.',
  'The workers become goroutines. One binary to deploy.',
]
</script>

<template>
  <svg class="one-process" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Three deployments become one Go process</title>
    <desc :id="`${id}-desc`">{{ captions[s] }}</desc>
    <defs>
      <marker :id="id" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto" markerUnits="userSpaceOnUse">
        <path d="M0 0 L8 4 L0 8" fill="none" stroke="currentColor" stroke-width="2" />
      </marker>
    </defs>

    <!-- one process frame -->
    <g class="fade" :class="{ on: s >= 1 }">
      <rect class="process" x="196" y="78" width="664" height="262" rx="14" />
      <text class="frame-label" x="528" y="64" text-anchor="middle">one Go process</text>
    </g>

    <!-- three separate deployments -->
    <g class="fade" :class="{ on: s === 0 }" aria-hidden="true">
      <rect class="deploy" x="214" y="146" width="202" height="128" rx="10" />
      <rect class="deploy" x="444" y="158" width="190" height="104" rx="10" />
      <rect class="deploy" x="662" y="104" width="176" height="210" rx="10" />
      <text class="detail" x="315" y="300" text-anchor="middle">deploy</text>
      <text class="detail" x="539" y="300" text-anchor="middle">deploy</text>
      <text class="detail" x="750" y="340" text-anchor="middle">deploy</text>
    </g>

    <!-- clients -->
    <rect class="box" x="20" y="178" width="130" height="64" rx="5" />
    <text class="label small" x="85" y="219" text-anchor="middle">clients</text>
    <path class="ink" d="M150 210 H222" :marker-end="`url(#${id})`" />

    <!-- web → handler -->
    <rect class="box" :class="{ hot: s === 2 }" x="230" y="170" width="170" height="80" rx="8" />
    <text class="label swap" :class="{ on: s < 2 }" x="315" y="220" text-anchor="middle">web</text>
    <text class="code swap" :class="{ on: s >= 2 }" x="315" y="218" text-anchor="middle">handler</text>
    <path class="ink" d="M400 210 H452" :marker-end="`url(#${id})`" />

    <!-- broker → jobs channel -->
    <rect class="box" :class="{ hot: s === 3 }" x="460" y="182" width="160" height="56" rx="6" />
    <text class="label small swap" :class="{ on: s < 3 }" x="540" y="219" text-anchor="middle">broker</text>
    <g class="swap" :class="{ on: s >= 3 }">
      <rect v-for="i in 5" :key="i" class="slot" :x="458 + i * 26" y="194" width="18" height="32" rx="3" />
      <text class="code small-code" x="540" y="172" text-anchor="middle">jobs</text>
    </g>

    <!-- workers → goroutines -->
    <g v-for="y in workers" :key="y">
      <path class="ink thin" :d="`M620 210 L690 ${y + 22}`" />
      <rect class="box worker" :class="{ hot: s === 4, go: s >= 4 }" x="690" :y="y" width="130" height="44" :rx="s >= 4 ? 22 : 5" />
      <text class="tiny swap" :class="{ on: s < 4 }" x="755" :y="y + 28" text-anchor="middle">worker</text>
      <text class="tiny swap" :class="{ on: s >= 4 }" x="755" :y="y + 28" text-anchor="middle">goroutine</text>
      <path class="ink thin" :d="`M820 ${y + 22} L1002 210`" />
    </g>

    <!-- S3 -->
    <rect class="box" x="1010" y="178" width="150" height="64" rx="5" />
    <text class="label" x="1085" y="221" text-anchor="middle">S3</text>

    <text class="caption swap" :class="{ on: s < 1 }" x="590" y="395" text-anchor="middle">3 things to deploy</text>
    <text class="caption swap" :class="{ on: s >= 1 }" x="590" y="395" text-anchor="middle">1 binary</text>
  </svg>
</template>

<style scoped>
.one-process { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.box { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; transition: stroke .3s ease, rx .4s ease; }
.box.hot { stroke: var(--talk-accent); stroke-width: 3; }
.ink { fill: none; stroke: currentColor; stroke-width: 2.5; stroke-linecap: round; }
.thin { stroke-width: 1.6; opacity: .7; }
.label { font-size: 30px; font-weight: 700; }
.small { font-size: 24px; }
.tiny { font-size: 17px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.code { font-size: 26px; font-weight: 700; fill: var(--talk-accent); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.small-code { font-size: 20px; }
.detail { font-size: 19px; fill: var(--talk-muted); }
.caption { font-size: 36px; font-weight: 700; fill: var(--talk-accent); }
.frame-label { font-size: 22px; font-weight: 700; fill: var(--talk-accent); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.process { fill: none; stroke: var(--talk-accent); stroke-width: 3; }
.deploy { fill: none; stroke: var(--talk-muted); stroke-width: 2; stroke-dasharray: 6 6; }
.slot { fill: var(--talk-accent); }
.fade, .swap { opacity: 0; transition: opacity .4s ease; }
.fade.on, .swap.on { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .fade, .swap, .box { transition: none; }
}
</style>
