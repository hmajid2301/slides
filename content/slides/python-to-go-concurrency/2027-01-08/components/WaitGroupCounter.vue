<script setup lang="ts">
import { useNav, useSlideContext } from '@slidev/client'
import { computed, unref, useId } from 'vue'

// A WaitGroup counting up and down.
// step 0: counter 0. step 1: Add(1) per worker, 3. step 2: worker 1 calls Done(), 2.
// step 3: the rest call Done(), 0; wg.Wait() returns.
const props = withDefaults(defineProps<{ step?: number }>(), { step: 3 })
const { $renderContext } = useSlideContext()
const { isPrintMode } = useNav()
const id = `wg-${useId()}`
const stage = computed(() => unref(isPrintMode) || !['slide', 'presenter'].includes(unref($renderContext))
  ? 3 : Math.max(0, Math.min(3, Math.trunc(props.step))))

const WORKERS = [1, 2, 3]
const state = (n: number) => stage.value === 0 ? 'none' : stage.value === 1 || (stage.value === 2 && n > 1) ? 'running' : 'done'
const count = computed(() => WORKERS.filter(n => state(n) === 'running').length)
const waitText = computed(() => stage.value === 0 ? '' : count.value > 0 ? `wg.Wait(): blocked until 0` : 'wg.Wait(): returns')
const rowY = (n: number) => 70 + (n - 1) * 90
</script>

<template>
  <svg class="wg-counter" viewBox="0 0 1180 420" role="img" :aria-labelledby="`${id}-title ${id}-desc`">
    <title :id="`${id}-title`">A WaitGroup counting workers</title>
    <desc :id="`${id}-desc`">Each worker adds one to the counter when it starts and subtracts one when it finishes. wg.Wait() returns when the counter reaches zero. Counter: {{ count }}.</desc>

    <rect class="counter" x="40" y="70" width="240" height="220" rx="14" />
    <text class="counter-label" x="160" y="118" text-anchor="middle">wg</text>
    <text :key="count" class="counter-value" x="160" y="240" text-anchor="middle">{{ count }}</text>

    <g v-for="n in WORKERS" :key="n" class="row" :class="state(n)" :aria-hidden="state(n) === 'none'">
      <text class="label" x="340" :y="rowY(n) + 37">worker {{ n }}</text>
      <rect class="bar" x="520" :y="rowY(n)" :width="state(n) === 'done' ? 300 : 460" height="54" rx="8" />
      <text class="call add" x="536" :y="rowY(n) + 36">Add(1)</text>
      <text class="call done-call" x="836" :y="rowY(n) + 36">Done()</text>
    </g>

    <text class="wait" :class="{ ok: stage === 3 }" x="40" y="380">{{ waitText }}</text>
  </svg>
</template>

<style scoped>
.wg-counter { display: block; width: 100%; height: 420px; color: var(--talk-ink); font-family: inherit; }
text { fill: currentColor; }
.counter { fill: var(--talk-surface); stroke: var(--talk-ink); stroke-width: 3; }
.counter-label { font-size: 30px; font-weight: 700; fill: var(--talk-muted); font-family: var(--slidev-code-font-family, monospace); }
.counter-value { font-size: 120px; font-weight: 800; fill: var(--talk-accent); font-family: var(--slidev-code-font-family, monospace); animation: pop .35s ease; }
@keyframes pop { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: none; } }
.label { font-size: 28px; font-weight: 700; }
.call { font-size: 24px; font-weight: 800; font-family: var(--slidev-code-font-family, monospace); fill: var(--talk-paper); }
.row { opacity: 0; transition: opacity .35s ease; }
.row.running, .row.done { opacity: 1; }
.bar { fill: var(--talk-accent); transition: width .5s ease, fill .35s ease; }
.row.done .bar { fill: var(--talk-border); }
.done-call { opacity: 0; fill: var(--talk-ink); transition: opacity .35s ease; }
.row.done .done-call { opacity: 1; }
.wait { font-size: 28px; font-weight: 700; fill: var(--talk-muted); font-family: var(--slidev-code-font-family, monospace); }
.wait.ok { fill: var(--talk-accent); }
@media (prefers-reduced-motion: reduce), print {
  .row, .bar, .done-call { transition: none; }
  .counter-value { animation: none; }
}
</style>
