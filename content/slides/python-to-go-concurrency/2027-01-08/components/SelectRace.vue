<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// select waits on two channels; whichever is ready first wins.
// 0 both waiting · 1 SIGTERM first: stop sequence · 2 another run, the server dies first: log.Fatal
const props = withDefaults(defineProps<{ step?: number }>(), { step: 1 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `race-${useId()}`
const stage = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 1 : Math.max(0, Math.min(2, Math.trunc(props.step))))
const lanes = [
  { key: 'ctx', from: 'SIGTERM', chan: '<-ctx.Done()', out: 'stop sequence', y: 120, wins: 1 },
  { key: 'err', from: 'server goroutine', chan: 'err := <-srvErr', out: 'log.Fatal(err)', y: 290, wins: 2 },
]
const caption = computed(() => [
  'select waits on both',
  'SIGTERM first: that case runs',
  'Another day, the server dies first: the other case runs',
][stage.value])
</script>

<template>
  <svg class="race" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">select on two channels</title>
    <desc :id="`${id}-desc`">{{ caption }}.</desc>

    <g v-for="l in lanes" :key="l.key" class="lane" :class="{ win: stage === l.wins, lose: stage !== 0 && stage !== l.wins }">
      <rect class="box" x="30" :y="l.y - 40" width="230" height="80" rx="10" />
      <text class="label" x="145" :y="l.y + 8" text-anchor="middle">{{ l.from }}</text>
      <path class="wire" :d="`M260 ${l.y} C360 ${l.y} 380 205 470 205`" />
      <text class="code" x="300" :y="l.y + (l.y < 205 ? -14 : 34)">{{ l.chan }}</text>
      <rect class="token" x="-10" y="-10" width="20" height="20" rx="4"
        :style="{ transform: stage === l.wins ? 'translate(470px, 205px)' : `translate(260px, ${l.y}px)` }" />
      <path class="wire out" :d="`M710 205 C800 205 820 ${l.y} 910 ${l.y}`" />
      <rect class="box result" x="910" :y="l.y - 36" width="240" height="72" rx="10" />
      <text class="code" x="1030" :y="l.y + 8" text-anchor="middle">{{ l.out }}</text>
    </g>

    <rect class="box select" x="470" y="160" width="240" height="90" rx="12" />
    <text class="code big" x="590" y="200" text-anchor="middle">select</text>
    <text class="detail" x="590" y="230" text-anchor="middle">{{ stage === 0 ? 'blocked on both' : 'first ready wins' }}</text>

    <text class="caption" x="590" y="400" text-anchor="middle">{{ caption }}</text>
  </svg>
</template>

<style scoped>
.race { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.box { fill: var(--talk-surface); stroke: var(--talk-ink); stroke-width: 2.5; transition: stroke .35s ease, opacity .35s ease; }
.select { stroke-width: 3.5; }
.label { font-size: 22px; font-weight: 700; }
.detail { font-size: 18px; fill: var(--talk-muted); }
.code { font-size: 20px; font-weight: 700; font-family: var(--slidev-code-font-family, monospace); }
.code.big { font-size: 28px; font-weight: 800; }
.caption { font-size: 26px; font-weight: 700; fill: var(--talk-accent); }
.wire { fill: none; stroke: var(--talk-muted); stroke-width: 3; transition: stroke .35s ease, opacity .35s ease; }
.token { fill: var(--talk-accent); transition: transform .7s ease; }
.lane .out, .lane .result { opacity: .35; }
.lane.win .wire, .lane.win .result { stroke: var(--talk-accent); opacity: 1; }
.lane.win .result + text { fill: var(--talk-accent); }
.lane.lose { opacity: .35; }
.lane.lose .token { opacity: 0; }
@media (prefers-reduced-motion: reduce), print {
  .box, .wire, .token { transition: none; }
}
</style>
