<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// How a context hears SIGTERM. 0 main blocked on <-ctx.Done() · 1 SIGTERM arrives · 2 Done closes, main wakes.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 2 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `sigctx-${useId()}`
const stage = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 2 : Math.max(0, Math.min(2, Math.trunc(props.step))))
const caption = computed(() => [
  'main waits on <-ctx.Done()',
  'Kubernetes sends SIGTERM',
  'Done() closes: main wakes, starts the stop sequence',
][stage.value])
</script>

<template>
  <svg class="sigctx" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">A context cancelled by SIGTERM</title>
    <desc :id="`${id}-desc`">{{ caption }}.</desc>

    <rect class="box" x="30" y="150" width="220" height="110" rx="10" />
    <text class="label" x="140" y="198" text-anchor="middle">Kubernetes</text>
    <text class="detail" x="140" y="230" text-anchor="middle">rolling deploy</text>

    <path class="signal" :class="{ on: stage >= 1 }" d="M250 205 H380" :marker-end="`url(#${id}-arrow)`" />
    <g class="bolt" :class="{ on: stage >= 1 }">
      <path d="M318 120 L296 160 H314 L300 190 L340 146 H320 L336 120 Z" />
      <text class="hot" x="315" y="108" text-anchor="middle">SIGTERM</text>
    </g>

    <rect class="box" :class="{ hot: stage >= 1 }" x="390" y="150" width="260" height="110" rx="10" />
    <text class="code" x="520" y="198" text-anchor="middle">ctx</text>
    <text class="detail" x="520" y="230" text-anchor="middle">NotifyContext</text>

    <path class="pipe" :class="{ closed: stage >= 2 }" d="M650 205 H820" />
    <text class="code small" x="735" y="185" text-anchor="middle">Done()</text>
    <text class="detail" :class="{ hotText: stage >= 2 }" x="735" y="240" text-anchor="middle">{{ stage >= 2 ? 'closed' : 'open' }}</text>

    <rect class="box main" :class="{ awake: stage >= 2 }" x="830" y="150" width="320" height="110" rx="10" />
    <text class="label" x="990" y="192" text-anchor="middle">main</text>
    <text class="code small" x="990" y="230" text-anchor="middle">{{ stage >= 2 ? 'running: stop sequence' : 'blocked: <-ctx.Done()' }}</text>

    <text class="caption" x="590" y="350" text-anchor="middle">{{ caption }}</text>

    <defs>
      <marker :id="`${id}-arrow`" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="8" markerHeight="8" orient="auto">
        <path d="M0 0 L10 5 L0 10 z" class="arrow-head" />
      </marker>
    </defs>
  </svg>
</template>

<style scoped>
.sigctx { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.box { fill: var(--talk-surface); stroke: var(--talk-ink); stroke-width: 2.5; transition: stroke .35s ease; }
.box.hot, .box.awake { stroke: var(--talk-accent); stroke-width: 3.5; }
.label { font-size: 26px; font-weight: 700; }
.detail { font-size: 19px; fill: var(--talk-muted); }
.hotText { fill: var(--talk-accent); font-weight: 700; }
.code { font-size: 28px; font-weight: 800; font-family: var(--slidev-code-font-family, monospace); }
.code.small { font-size: 20px; font-weight: 700; }
.caption { font-size: 28px; font-weight: 700; fill: var(--talk-accent); }
.signal { fill: none; stroke: var(--talk-border); stroke-width: 3; stroke-dasharray: 8 6; transition: stroke .35s ease; }
.signal.on { stroke: var(--talk-accent); stroke-dasharray: none; }
.arrow-head { fill: var(--talk-accent); }
.bolt { opacity: 0; transition: opacity .35s ease; }
.bolt.on { opacity: 1; }
.bolt path { fill: var(--talk-accent); }
.bolt .hot { font-size: 20px; font-weight: 800; fill: var(--talk-accent); }
.pipe { fill: none; stroke: var(--talk-ink); stroke-width: 14; stroke-linecap: round; transition: stroke .35s ease, stroke-dasharray .35s ease; }
.pipe.closed { stroke: var(--talk-accent); stroke-dasharray: 2 18; }
@media (prefers-reduced-motion: reduce), print {
  .box, .signal, .bolt, .pipe { transition: none; }
}
</style>
