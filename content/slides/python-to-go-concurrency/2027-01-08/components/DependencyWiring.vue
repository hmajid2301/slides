<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// Dependencies built once and passed in.
// 0 main builds a DB, an S3 store and a logger. 1 NewArchiver holds both.
// 2 workers call a.Archive. 3 tests pass a test DB and Memory instead.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `wire-${useId()}`
const s = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(3, Math.trunc(props.step))))
const test = computed(() => s.value === 3)
const chips = [
  { y: 110, main: 'sql.Open(…)', test: 'testDB' },
  { y: 195, main: 'S3{Bucket: …}', test: 'Memory{}' },
  { y: 280, main: 'slog.New(…)', test: 'DiscardHandler' },
]
const captions = [
  'main opens the database, builds the S3 store and a logger, once.',
  'NewArchiver keeps all three in a struct.',
  'Every worker calls a.Archive; nothing is global.',
  'In tests, the same Archiver gets a test database, Memory and a logger that discards.',
]
</script>

<template>
  <svg class="wiring" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Passing dependencies in</title>
    <desc :id="`${id}-desc`">{{ captions[s] }}</desc>
    <defs>
      <marker :id="id" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto" markerUnits="userSpaceOnUse">
        <path d="M0 0 L8 4 L0 8" fill="none" stroke="currentColor" stroke-width="2" />
      </marker>
    </defs>

    <!-- main (or a test) builds the dependencies -->
    <text class="head swap" :class="{ on: !test }" x="190" y="80" text-anchor="middle">main</text>
    <text class="head swap accent" :class="{ on: test }" x="190" y="80" text-anchor="middle">test</text>
    <g v-for="c in chips" :key="c.y">
      <rect class="chip" :class="{ hot: test }" x="40" :y="c.y" width="300" height="56" rx="8" />
      <text class="code swap" :class="{ on: !test }" x="190" :y="c.y + 37" text-anchor="middle">{{ c.main }}</text>
      <text class="code swap" :class="{ on: test }" x="190" :y="c.y + 37" text-anchor="middle">{{ c.test }}</text>
    </g>

    <!-- NewArchiver holds them -->
    <g class="fade" :class="{ on: s >= 1 }">
      <path v-for="(c, i) in chips" :key="c.y" class="ink" :d="`M340 ${c.y + 28} C 400 ${c.y + 28}, 410 ${185 + i * 45}, 462 ${185 + i * 45}`" :marker-end="`url(#${id})`" />
      <text class="head" x="625" y="80" text-anchor="middle">NewArchiver(store, db, logger)</text>
      <rect class="archiver" x="470" y="110" width="310" height="220" rx="12" />
      <text class="code" x="500" y="155">Archiver</text>
      <text class="field" x="500" y="205">db</text>
      <text class="field type" :class="{ hot: test }" x="600" y="205">{{ test ? 'test DB' : '*sql.DB' }}</text>
      <text class="field" x="500" y="250">store</text>
      <text class="field type" :class="{ hot: test }" x="600" y="250">{{ test ? 'Memory' : 'S3' }}</text>
      <text class="field" x="500" y="295">logger</text>
      <text class="field type" :class="{ hot: test }" x="600" y="295">{{ test ? 'discard' : '*slog.Logger' }}</text>
    </g>

    <!-- workers use it -->
    <g class="fade" :class="{ on: s >= 2 }">
      <g v-for="y in [120, 190, 260]" :key="y">
        <path class="ink thin" :d="`M780 215 L862 ${y + 25}`" />
        <rect class="pill" x="870" :y="y" width="270" height="50" rx="25" />
        <text class="code small" x="1005" :y="y + 33" text-anchor="middle">a.Archive(e)</text>
      </g>
      <text class="head" x="1005" y="80" text-anchor="middle">workers</text>
    </g>

    <text class="caption swap" :class="{ on: s === 2 }" x="590" y="385" text-anchor="middle">built once, passed in</text>
    <text class="caption swap" :class="{ on: test }" x="590" y="385" text-anchor="middle">same code, test parts</text>
  </svg>
</template>

<style scoped>
.wiring { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.head { font-size: 22px; font-weight: 700; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.head.accent, .accent { fill: var(--talk-accent); }
.code { font-size: 26px; font-weight: 700; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.code.small { font-size: 22px; }
.field { font-size: 22px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; fill: var(--talk-muted); }
.field.type { fill: var(--talk-ink); }
.field.hot { fill: var(--talk-accent); font-weight: 700; }
.chip { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; transition: stroke .3s ease; }
.chip.hot { stroke: var(--talk-accent); stroke-width: 3; }
.archiver { fill: var(--talk-surface); stroke: var(--talk-accent); stroke-width: 3; }
.pill { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; }
.ink { fill: none; stroke: currentColor; stroke-width: 2.5; stroke-linecap: round; }
.thin { stroke-width: 1.6; opacity: .7; }
.caption { font-size: 32px; font-weight: 700; fill: var(--talk-accent); }
.fade, .swap { opacity: 0; transition: opacity .4s ease; }
.fade.on, .swap.on { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .fade, .swap, .chip { transition: none; }
}
</style>
