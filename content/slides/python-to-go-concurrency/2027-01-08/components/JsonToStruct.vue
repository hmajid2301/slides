<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// How json.Unmarshal fills a struct: each JSON key finds the field whose tag names it.
// 0 both sides. 1 "id" → ID. 2 "logs" → Logs. 3 "debug" has no field: skipped.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `json-${useId()}`
const s = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(3, Math.trunc(props.step))))
const captions = [
  'A JSON event and the Event struct.',
  'The "id" key fills the ID field, because its tag says json:"id".',
  'The "logs" list fills the Logs slice of strings.',
  'The "debug" key has no matching field, so Unmarshal skips it.',
]
</script>

<template>
  <svg class="json-struct" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">JSON keys fill struct fields by tag</title>
    <desc :id="`${id}-desc`">{{ captions[s] }}</desc>

    <text class="head" x="60" y="60">JSON</text>
    <text class="head" x="600" y="60">Go</text>

    <!-- JSON -->
    <text class="code" x="60" y="120">{</text>
    <g :class="{ dim: s === 3 }">
      <text class="code" :class="{ hot: s === 1 }" x="90" y="165">"id"</text>
      <text class="code" x="148" y="165">: "c3-b17-e4",</text>
      <text class="code" :class="{ hot: s === 2 }" x="90" y="210">"logs"</text>
      <text class="code" x="177" y="210">: ["…"],</text>
    </g>
    <text class="code" :class="{ skip: s === 3 }" x="90" y="255">"debug": true</text>
    <text class="code" x="60" y="300">}</text>

    <!-- struct -->
    <text class="code" x="600" y="140">type Event struct {</text>
    <g :class="{ dim: s === 3 }">
      <text class="code" :class="{ hot: s === 1 }" x="658" y="185">ID</text>
      <text class="code" x="745" y="185">string</text>
      <text class="code" :class="{ hot: s === 1 }" x="880" y="185">`json:"id"`</text>
      <text class="code" :class="{ hot: s === 2 }" x="658" y="230">Logs</text>
      <text class="code" x="745" y="230">[]string</text>
      <text class="code" :class="{ hot: s === 2 }" x="880" y="230">`json:"logs"`</text>
    </g>
    <text class="code" x="600" y="275">}</text>

    <!-- links -->
    <path class="link" :class="{ on: s === 1 }" d="M368 158 C 480 158, 540 178, 645 178" />
    <path class="link" :class="{ on: s === 2 }" d="M312 203 C 460 203, 540 223, 645 223" />

    <g class="fade" :class="{ on: s === 3 }">
      <text class="note" x="300" y="255">← no field: skipped</text>
    </g>
  </svg>
</template>

<style scoped>
.json-struct { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.head { font-size: 20px; font-weight: 700; fill: var(--talk-muted); letter-spacing: .08em; text-transform: uppercase; }
.code { font-size: 24px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; transition: opacity .3s ease; }
.hot { fill: var(--talk-accent); font-weight: 700; }
.dim { opacity: .45; }
g { transition: opacity .3s ease; }
.skip { opacity: .45; text-decoration: line-through; }
.note { font-size: 22px; font-weight: 700; fill: var(--talk-accent); }
.link { fill: none; stroke: var(--talk-accent); stroke-width: 3; stroke-linecap: round; stroke-dasharray: 500; stroke-dashoffset: 500; transition: stroke-dashoffset .6s ease; }
.link.on { stroke-dashoffset: 0; }
.fade { opacity: 0; transition: opacity .4s ease; }
.fade.on { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .link, .fade, .code { transition: none; }
}
</style>
