<script setup lang="ts">
// The agenda as the three questions that open each section.
const chapters = [
  { question: 'What does this look like in Go?', detail: 'Flask + Celery → one Go handler' },
  { question: 'What if we just add', code: 'go', detail: 'Goroutines, channels, three attempts' },
  { question: 'How do you stop a goroutine?', detail: 'Context, select, close, drain' },
]
</script>

<template>
  <section class="agenda" aria-label="Talk roadmap">
    <header>
      <h2>One service, <span>three questions</span></h2>
      <p>Each answer raises the next one.</p>
    </header>
    <ol>
      <li v-for="(chapter, i) in chapters" :key="chapter.question">
        <span class="number">0{{ i + 1 }}</span>
        <div>
          <h3>{{ chapter.question }}<template v-if="chapter.code"> <code>{{ chapter.code }}</code>?</template></h3>
          <p>{{ chapter.detail }}</p>
        </div>
      </li>
    </ol>
  </section>
</template>

<style scoped>
.agenda { display: grid; grid-template-columns: 1fr 1.45fr; gap: 70px; align-items: center; width: 1120px; margin: 0 auto; color: var(--talk-ink); text-align: left; }
h2 { font-size: 62px; line-height: 1.1; letter-spacing: -.03em; margin: 0; }
h2 span { color: var(--talk-accent); }
header p { margin: 26px 0 0; color: var(--talk-muted); font-size: 22px; }
ol { list-style: none; margin: 0; padding: 0; }
li { display: grid; grid-template-columns: 70px 1fr; gap: 20px; align-items: baseline; padding: 24px 0; border-bottom: 1px solid var(--talk-border); }
li:first-child { padding-top: 0; }
li:last-child { border-bottom: 0; }
.number { color: var(--talk-accent); font-family: 'MonoLisa', 'JetBrains Mono', monospace; font-size: 26px; }
h3 { font-size: 36px; font-weight: 600; line-height: 1.2; letter-spacing: -.02em; margin: 0; }
h3 code { color: var(--talk-accent); font-family: 'MonoLisa', 'JetBrains Mono', monospace; font-size: .9em; background: none; padding: 0; margin-left: .25em; }
li p { margin: 8px 0 0; color: var(--talk-muted); font-size: 21px; }
</style>
