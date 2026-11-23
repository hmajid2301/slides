<script setup lang="ts">
// Beyblade nod (original sprite): a spinning top, "LET IT RIP!". Seen from above, 12×12.
// D outline, R red ring, G grey metal, Y yellow core.
const rows = ['....DDDD....', '..DDRRRRDD..', '.DRRGRRGRRD.', '.DRGGGGGGRD.', 'DRRGGYYGGRRD', 'DRGGYDDYGGRD',
  'DRGGYDDYGGRD', 'DRRGGYYGGRRD', '.DRGGGGGGRD.', '.DRRGRRGRRD.', '..DDRRRRDD..', '....DDDD....']
const colours: Record<string, string> = { D: '#04121c', R: '#e8342a', G: '#c9d3df', Y: '#ffd84a' }
const pixels = rows.flatMap((r, y) => [...r].flatMap((c, x) => colours[c] ? [{ x, y, fill: colours[c] }] : []))
withDefaults(defineProps<{ size?: number, label?: boolean }>(), { size: 120, label: true })
</script>

<template>
  <div class="bey">
    <svg viewBox="0 0 12 12" :width="size" :height="size" shape-rendering="crispEdges" aria-hidden="true">
      <rect v-for="(p, i) in pixels" :key="i" :x="p.x" :y="p.y" width="1" height="1" :fill="p.fill" />
    </svg>
    <span v-if="label">LET IT<br>RIP!</span>
  </div>
</template>

<style scoped>
.bey { display: flex; align-items: center; gap: 14px; }
.bey svg { animation: spin 400ms steps(4, end) infinite; filter: drop-shadow(4px 4px 0 #04121c); }
.bey span { font: 700 26px/1.2 var(--arc-pixel); letter-spacing: .08em; color: var(--arc-yellow); text-shadow: 3px 3px 0 #04121c; }
@keyframes spin { to { transform: rotate(360deg) } }
@media (prefers-reduced-motion: reduce) { .bey svg { animation: none } }
</style>
