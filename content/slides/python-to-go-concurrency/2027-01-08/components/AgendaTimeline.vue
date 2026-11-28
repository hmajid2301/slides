<script setup lang="ts">
const chapters = [
  { number: '01', title: 'the service we have' },
  { number: '02', title: 'the service we rewrite' },
  { number: '03', title: 'the service we can trust' },
]
</script>

<template>
  <section class="timeline-agenda" aria-label="Three chapters about one HTTP service">
    <h2>One service. Three chapters.</h2>
    <svg class="track" viewBox="0 0 1080 52" role="img" aria-label="Observe, rewrite, verify">
      <path d="M18 26 H1062" />
      <g v-for="(chapter, i) in chapters" :key="chapter.number">
        <circle :cx="18 + i * 360" cy="26" r="8" />
      </g>
      <path d="M1050 17 L1062 26 L1050 35" />
    </svg>
    <div class="chapters">
      <article v-for="chapter in chapters" :key="chapter.number">
        <p class="number">{{ chapter.number }}</p>
        <h3>{{ chapter.title }}</h3>
      </article>
    </div>
  </section>
</template>

<style scoped>
.timeline-agenda { width: 100%; color: var(--talk-ink, #24211d); }
h2 { font-size: 54px; line-height: 1.12; letter-spacing: -.03em; margin: 0; }
.track { display: block; width: 100%; height: 52px; margin: 26px 0 12px; }
.track path { fill: none; stroke: var(--talk-ink, #24211d); stroke-width: 2.5; stroke-linecap: round; }
.track circle { fill: var(--talk-paper, #faf8f3); stroke: var(--talk-accent, #a9432e); stroke-width: 3; }
.chapters { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 38px; }
.number { color: var(--talk-accent, #a9432e); font-size: 23px; font-family: monospace; margin: 0 0 10px; }
h3 { font-size: 30px; font-weight: 600; line-height: 1.2; margin: 0; }
</style>
