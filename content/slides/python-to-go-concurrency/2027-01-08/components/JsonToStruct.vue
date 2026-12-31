<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// How json.Unmarshal fills a struct: each JSON key finds the field whose tag names it.
// 0 both sides. 1 "id" → ID. 2 "logs" → Logs. 3 "debug" has no field: skipped.
// Token colours match the deck's Shiki theme (github-dark); focus dims other lines like code highlights.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `json-${useId()}`
const s = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(3, Math.trunc(props.step))))
// Which row is in focus at each step: 0 none, 1 id, 2 logs, 3 debug.
const dim = (row: 'id' | 'logs' | 'debug' | 'frame') =>
  s.value !== 0 && row !== (['', 'id', 'logs', 'debug'] as const)[s.value]
const captions = [
  'A JSON event and the Event struct.',
  'The "id" key fills the ID field, because its tag says json:"id".',
  'The "logs" list fills the Logs slice of strings.',
  'The "debug" key has no matching field, so Unmarshal skips it.',
]
const Y = { open: 130, id: 180, logs: 230, debug: 280, close: 330 }
</script>

<template>
  <svg class="json-struct" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">JSON keys fill struct fields by tag</title>
    <desc :id="`${id}-desc`">{{ captions[s] }}</desc>

    <text class="head" x="60" y="70">JSON</text>
    <text class="head" x="640" y="70">Go</text>

    <!-- JSON, one row per line -->
    <g class="row" :class="{ dim: dim('frame') }"><text class="code p" x="60" :y="Y.open">{</text></g>
    <g class="row" :class="{ dim: dim('id') }">
      <text class="code key" x="90" :y="Y.id">"id"</text>
      <text class="code p" x="148" :y="Y.id">:</text>
      <text class="code str" x="177" :y="Y.id">"c3-b17-e4"</text>
      <text class="code p" x="335" :y="Y.id">,</text>
    </g>
    <g class="row" :class="{ dim: dim('logs') }">
      <text class="code key" x="90" :y="Y.logs">"logs"</text>
      <text class="code p" x="177" :y="Y.logs">: [</text>
      <text class="code str" x="220" :y="Y.logs">"…"</text>
      <text class="code p" x="263" :y="Y.logs">],</text>
    </g>
    <g class="row" :class="{ dim: dim('debug'), skip: s === 3 }">
      <text class="code key" x="90" :y="Y.debug">"debug"</text>
      <text class="code p" x="191" :y="Y.debug">:</text>
      <text class="code num" x="220" :y="Y.debug">true</text>
    </g>
    <g class="row" :class="{ dim: dim('frame') }"><text class="code p" x="60" :y="Y.close">}</text></g>

    <!-- Go struct, rows aligned with the JSON keys they receive -->
    <g class="row" :class="{ dim: dim('frame') }">
      <text class="code kw" x="640" :y="Y.open">type</text>
      <text class="code ty" x="712" :y="Y.open">Event</text>
      <text class="code kw" x="798" :y="Y.open">struct</text>
      <text class="code p" x="899" :y="Y.open">{</text>
    </g>
    <g class="row" :class="{ dim: dim('id') }">
      <text class="code p" x="698" :y="Y.id">ID</text>
      <text class="code kw" x="785" :y="Y.id">string</text>
      <text class="code str" x="914" :y="Y.id">`json:"id"`</text>
    </g>
    <g class="row" :class="{ dim: dim('logs') }">
      <text class="code p" x="698" :y="Y.logs">Logs</text>
      <text class="code p" x="785" :y="Y.logs">[]</text>
      <text class="code kw" x="814" :y="Y.logs">string</text>
      <text class="code str" x="914" :y="Y.logs">`json:"logs"`</text>
    </g>
    <g class="row" :class="{ dim: dim('frame') }"><text class="code p" x="640" :y="Y.debug">}</text></g>

    <!-- links from key to field -->
    <path class="link" :class="{ on: s === 1 }" :d="`M360 ${Y.id - 8} H685`" />
    <path class="link" :class="{ on: s === 2 }" :d="`M300 ${Y.logs - 8} H685`" />

    <g class="fade" :class="{ on: s === 3 }">
      <text class="note" x="310" :y="Y.debug">← no field: skipped</text>
    </g>
  </svg>
</template>

<style scoped>
.json-struct { display: block; width: 100%; height: 420px; color: #e1e4e8; font-family: inherit; overflow: visible; }
text { fill: currentColor; }
.head { font-size: 20px; font-weight: 700; fill: var(--talk-muted); letter-spacing: .08em; text-transform: uppercase; }
.code { font-size: 24px; font-family: 'MonoLisa', 'JetBrains Mono', monospace; }
.p { fill: #e1e4e8; }
.kw { fill: #f97583; }
.ty { fill: #b392f0; }
.str { fill: #9ecbff; }
.key, .num { fill: #79b8ff; }
.row { transition: opacity .3s ease; }
.row.dim { opacity: .35; }
.row.skip { opacity: .35; text-decoration: line-through; }
.note { font-size: 22px; font-weight: 700; fill: var(--talk-accent); }
.link { fill: none; stroke: var(--talk-accent); stroke-width: 3; stroke-linecap: round; stroke-dasharray: 400; stroke-dashoffset: 400; transition: stroke-dashoffset .6s ease; }
.link.on { stroke-dashoffset: 0; }
.fade { opacity: 0; transition: opacity .4s ease; }
.fade.on { opacity: 1; }
@media (prefers-reduced-motion: reduce), print {
  .link, .fade, .row { transition: none; }
}
</style>
