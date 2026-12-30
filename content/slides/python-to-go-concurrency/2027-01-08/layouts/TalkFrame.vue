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
const progress = computed(() => `${100 * $page.value / Math.max(1, slides.value.length)}%`)
</script>

<template>
  <div class="slidev-layout talk-layout" :class="variant">
    <header v-if="label" class="talk-kicker">{{ label }}</header>
    <main class="talk-body"><slot /></main>
    <footer class="talk-footer">
      <span class="talk-progress" aria-hidden="true"><span :style="{ width: progress }" /></span>
      <span class="talk-page">{{ String($page).padStart(2, '0') }} / {{ String(slides.length).padStart(2, '0') }}</span>
    </footer>
  </div>
</template>
