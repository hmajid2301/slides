<script setup lang="ts">
// Small icon per credit on the "Special thanks" slide: the sprite each reference used in the deck.
// No name = blank cell, for references that were text only (Mortal Kombat, Street Fighter).
// Compact copies of the sprites in WeaponGet, MemoryWall (frog), WhipWall (roast) and LiveBench (cake).
import PixelSprite from './PixelSprite.vue'
import stonks from '../images/stonks.jpg'

defineProps<{ name?: string }>()

const px = (rows: string[], colours: Record<string, string>) =>
  rows.flatMap((r, y) => [...r].flatMap((c, x) => colours[c] ? [{ x, y, fill: colours[c] }] : []))

const art: Record<string, { w: number, h: number, pixels: { x: number, y: number, fill: string }[] }> = {
  mario: { w: 8, h: 8, pixels: px(['DDDDDDDD', 'DYYDDYYD', 'DYDYYDYD', 'DYYYYDYD', 'DYYYDYYD', 'DYYYYYYD', 'DYYYDYYD', 'DDDDDDDD'],
    { D: '#04121c', Y: '#ffd84a' }) },
  megaman: { w: 18, h: 16, pixels: px([
    '..DD........DD....', '.DLLDDDDDDDDLLD...', '.DAAAAHHAAAAAAD...', 'DAAAAAHHAAAAAAAD..',
    'DAADDDDDDDDDDAAD..', 'DAAWWWWLLWWWWAAD..', 'DAAWKKWLLWKKWAAD..', 'DALWWWWLLWWWWLAD..',
    'DALLLLTTTTLLLLADDD', 'DAALLTTNNTTLLAADCD', 'DAAAALTWWTLAAAADCD', 'DAAAAAAWWAAAAAADDD',
    '.DAAAAAAAAAAAAD...', '.DAALLLLLLLLAAD...', '..DAAD....DAAD....', '..DDDD....DDDD....',
  ], { D: '#04121c', A: '#1f6fe0', L: '#6ad1ff', H: '#fff', W: '#fff', K: '#04121c', T: '#f6d2a2', N: '#3b2416', C: '#9fb3c8' }) },
  castlevania: { w: 12, h: 8, pixels: px(['............', '....RRRRRR..', 'W..RRrrrrRR.', 'WWWRRrrrrRR.',
    'W..RRRRRRRR.', '...RRRRRRRR.', '....RRRRRR..', '............'], { W: '#fff', R: '#b5541c', r: '#e08a3c' }) },
  frogger: { w: 8, h: 7, pixels: px(['.XX..XX.', 'XEXXXXEX', 'XXXXXXXX', '.XXXXXX.', 'XXXXXXXX', 'X.XXXX.X', 'XX....XX'],
    { X: '#7ee787', E: '#04121c' }) },
  portal: { w: 12, h: 12, pixels: px(['.....YY.....', '.....WW.....', '.....WW.....', '.....WW.....', '.WRWWWWWWRW.',
    '.WWWWWWWWWW.', '.CCCCCCCCCC.', '.CCCCCCCCCC.', '.WWWWWWWWWW.', '.CCCCCCCCCC.', '.CCCCCCCCCC.', 'DDDDDDDDDDDD'],
    { Y: '#ffd84a', W: '#fff', R: '#e8342a', C: '#5a2a14', D: '#04121c' }) },
  yugioh: { w: 8, h: 11, pixels: px(['MMMMMMMM', 'MmmmmmmM', 'MDDDDDDM', 'MDSTSTDM', 'MDSDDSDM', 'MDSTSTDM', 'MDDDDDDM',
    'MPPPPPPM', 'MPppppPM', 'MPPPPPPM', 'MMMMMMMM'], { M: '#b0307a', m: '#6e1a4c', D: '#3a1630', S: '#c9d3df', T: '#eaf2ff', P: '#f3e3c3', p: '#8f7a5a' }) },
}
</script>

<template>
  <div class="credit-icon" aria-hidden="true">
    <img v-if="name === 'stonks'" :src="stonks" alt="" width="48" height="36">
    <PixelSprite v-else-if="name === 'pokemon'" name="blaze" :size="40" />
    <svg v-else-if="name && art[name]" :viewBox="`0 0 ${art[name].w} ${art[name].h}`" width="40" height="36" shape-rendering="crispEdges">
      <rect v-for="(p, i) in art[name].pixels" :key="i" :x="p.x" :y="p.y" width="1" height="1" :fill="p.fill" />
    </svg>
  </div>
</template>

<style scoped>
.credit-icon { display: inline-flex; width: 48px; height: 40px; align-items: center; justify-content: center; filter: drop-shadow(2px 2px 0 #04121c); }
.credit-icon img { outline: 2px solid #04121c; object-fit: cover; }
</style>
