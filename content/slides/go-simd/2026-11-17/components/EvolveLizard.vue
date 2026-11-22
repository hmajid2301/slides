<script setup lang="ts">
import PixelSprite from './PixelSprite.vue'

// Pokémon-style evolution nod (original sprites): scalar lizard evolves at step 1.
defineProps<{ step: number }>()
</script>

<template>
  <div class="evolve-lizard" :class="{ evolving: step === 1, evolved: step >= 1 }" aria-hidden="true">
    <span class="before"><PixelSprite name="ember" :size="170" /></span>
    <span class="after"><PixelSprite name="blaze" :size="200" /></span>
  </div>
</template>

<style scoped>
.evolve-lizard { position: absolute; right: 110px; bottom: 160px; z-index: 3; width: 200px; height: 200px; pointer-events: none; }
.evolve-lizard > span { position: absolute; right: 0; bottom: 0; }
.after { opacity: 0; }
.evolved .before { opacity: 0; }
.evolved .after { opacity: 1; }
/* Flicker between white silhouettes, faster each time, then reveal the new form. */
.evolving .before, .evolving .after { filter: brightness(0) invert(1); animation: flick 1.6s steps(1, end) both; }
.evolving .after { animation-name: flick-after; }
@keyframes flick {
  0%, 20%, 40%, 55%, 70%, 80%, 90% { opacity: 1 }
  10%, 30%, 48%, 62%, 75%, 85%, 95%, 100% { opacity: 0 }
}
@keyframes flick-after {
  0%, 20%, 40%, 55%, 70%, 80%, 90% { opacity: 0 }
  10%, 30%, 48%, 62%, 75%, 85%, 95% { opacity: 1 }
  99% { filter: brightness(0) invert(1) }
  100% { opacity: 1; filter: none }
}
@media (prefers-reduced-motion: reduce) {
  .evolving .before, .evolving .after { animation: none; filter: none; }
}
</style>
