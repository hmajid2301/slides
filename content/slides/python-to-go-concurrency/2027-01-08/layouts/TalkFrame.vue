<script setup lang="ts">
import { computed } from 'vue'
import { useSlideContext } from '@slidev/client'
import { slides } from '#slidev/slides'

const props = defineProps<{ variant?: string }>()

// Use this rendered slide's page, not the live navigation page: exports and
// presenter previews render several different slides at once.
const { $page, $frontmatter } = useSlideContext()
// Only chapter dividers carry a label; the progress bar does the rest.
const label = computed(() => props.variant === 'section' ? $frontmatter.label : '')
// The talk ends before the appendix: reading list and backup slides don't count.
const total = computed(() => {
  const i = slides.value.findIndex(s => s.meta?.slide?.frontmatter?.section === 'appendix')
  return i > 0 ? i : slides.value.length
})
const progress = computed(() => `${Math.min(100, 100 * $page.value / Math.max(1, total.value))}%`)
// Appendix slides show their page only, not "58 / 44".
const pageLabel = computed(() => $page.value > total.value
  ? String($page.value).padStart(2, '0')
  : `${String($page.value).padStart(2, '0')} / ${String(total.value).padStart(2, '0')}`)
</script>

<template>
  <div class="slidev-layout talk-layout" :class="variant">
    <header v-if="label" class="talk-kicker">{{ label }}</header>
    <main class="talk-body"><slot /></main>
    <footer class="talk-footer">
      <span class="talk-progress" aria-hidden="true"><span :style="{ width: progress }" /></span>
      <span class="talk-page">{{ pageLabel }}</span>
    </footer>
  </div>
</template>
