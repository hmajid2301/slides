<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// %w wraps an error in context and keeps the original inside.
// 0 upload returns an error (S3 503). 1 archive wraps it with the event ID.
// 2 the worker logs the whole chain. 3 errors.Is still finds the original.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `wrap-${useId()}`
const s = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(3, Math.trunc(props.step))))
const captions = [
  'upload returns an error: S3 answered 503.',
  'archive wraps it with the event ID using %w. The original stays inside.',
  'The worker logs the whole chain on one line.',
  'errors.Is looks inside the wrapper and still finds the original error.',
]
</script>

<template>
  <svg class="wrap" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">Wrapping an error</title>
    <desc :id="`${id}-desc`">{{ captions[s] }}</desc>
    <defs>
      <marker :id="id" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto" markerUnits="userSpaceOnUse">
        <path d="M0 0 L8 4 L0 8" fill="none" stroke="currentColor" stroke-width="2" />
      </marker>
    </defs>

    <!-- scrub returns an error -->
    <text class="head" x="160" y="70" text-anchor="middle">upload(…)</text>
    <rect class="err" x="50" y="160" width="220" height="70" rx="8" />
    <text class="code" x="160" y="204" text-anchor="middle">s3: 503 …</text>

    <!-- archive wraps it -->
    <g class="fade" :class="{ on: s >= 1 }">
      <path class="ink" d="M280 195 H372" :marker-end="`url(#${id})`" />
      <text class="head" x="660" y="70" text-anchor="middle">archive(e)</text>
      <rect class="outer" x="380" y="120" width="560" height="150" rx="12" />
      <text class="code accent" x="404" y="204">upload c3-b17-e4:</text>
      <rect class="err" :class="{ found: s === 3 }" x="700" y="160" width="220" height="70" rx="8" />
      <text class="code" x="810" y="204" text-anchor="middle">s3: 503 …</text>
      <text class="detail" x="660" y="298" text-anchor="middle">fmt.Errorf("upload %s: %w", e.ID, err)</text>
    </g>

    <!-- the worker logs it -->
    <g class="fade" :class="{ on: s >= 2 }">
      <text class="head" x="50" y="362">slog.Error(…)</text>
      <rect class="log" x="300" y="330" width="840" height="54" rx="6" />
      <text class="code" x="324" y="366">err="upload c3-b17-e4: s3: 503 …"</text>
    </g>

    <!-- errors.Is looks inside -->
    <g class="fade" :class="{ on: s === 3 }">
      <path class="ink accent-stroke" d="M1040 150 C 1000 120, 960 140, 928 170" :marker-end="`url(#${id})`" />
      <text class="code accent" x="1060" y="120" text-anchor="middle">errors.Is</text>
      <text class="ok" x="1060" y="230" text-anchor="middle">✓ still</text>
      <text class="ok" x="1060" y="262" text-anchor="middle">there</text>
    </g>
  </svg>
</template>

<style scoped>
.wrap { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.head { font-size: 24px; font-weight: 700; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.code { font-size: 24px; font-weight: 700; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.accent { fill: var(--talk-accent); }
.detail { font-size: 18px; fill: var(--talk-muted); font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.err { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; transition: stroke .3s ease, fill .3s ease; }
.err.found { stroke: var(--talk-accent); stroke-width: 3; fill: var(--talk-accent-soft); }
.outer { fill: none; stroke: var(--talk-accent); stroke-width: 3; }
.log { fill: var(--talk-surface); stroke: var(--talk-border); stroke-width: 2; }
.ink { fill: none; stroke: currentColor; stroke-width: 2.5; stroke-linecap: round; }
.accent-stroke { stroke: var(--talk-accent); }
.ok { font-size: 28px; font-weight: 700; fill: var(--talk-accent); }
.fade { opacity: 0; transition: opacity .4s ease; }
.fade.on { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .fade, .err { transition: none; }
}
</style>
