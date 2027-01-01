<script setup lang="ts">
import { computed } from 'vue'

// A corner gopher with a short aside: a tip, a caveat or a proverb, never the main point.
// Pop it in on an existing click: <GopherTip v-click="2" mode="warn">Short and plain.</GopherTip>
// Artwork: the author's gothreads gophers (assets/gopher).
type Mode = 'tip' | 'warn' | 'proverb'
type Gopher = 'happy' | 'blazer' | 'hoodie' | 'beanie' | 'bucket-hat' | 'tailor' | 'tangled' | 'towel' | 'hanger'

const props = withDefaults(defineProps<{
  mode?: Mode
  gopher?: Gopher
  side?: 'right' | 'left'
  source?: string
}>(), { mode: 'tip', side: 'right' })

const art = import.meta.glob<string>('../assets/gopher/*.svg', { eager: true, query: '?url', import: 'default' })
const fallback: Record<Mode, Gopher> = { tip: 'happy', warn: 'happy', proverb: 'tailor' }
const src = computed(() => art[`../assets/gopher/${props.gopher ?? fallback[props.mode]}.svg`])
</script>

<template>
  <aside class="gopher-tip" :class="[mode, side]">
    <div class="bubble">
      <span v-if="mode === 'warn'" class="tag">heads up</span>
      <slot />
      <span v-if="mode === 'proverb' && source" class="source">— {{ source }}</span>
    </div>
    <img :src="src" alt="" />
  </aside>
</template>

<style scoped>
.gopher-tip {
  position: absolute;
  bottom: 64px;
  z-index: 2;
  display: flex;
  align-items: flex-end;
  gap: 6px;
  transition: opacity .2s ease, transform .35s cubic-bezier(.2, 1.6, .4, 1);
}
.gopher-tip.right { right: 36px; transform-origin: bottom right; }
.gopher-tip.left { left: 36px; flex-direction: row-reverse; transform-origin: bottom left; }
.gopher-tip.slidev-vclick-hidden { transform: translateY(24px) scale(.8); }
img { width: 112px; height: 112px; flex: none; }

.bubble {
  position: relative;
  max-width: 280px;
  margin-bottom: 64px;
  padding: 12px 16px;
  transform: rotate(-3deg);
  background: var(--_journey-paper);
  color: var(--_journey-ink);
  border: 3px solid var(--_journey-ink);
  border-radius: 14px;
  box-shadow: 3px 3px 0 var(--_journey-ink);
  font-size: 19px;
  font-weight: 700;
  line-height: 1.25;
  text-align: left;
}
.left .bubble { transform: rotate(3deg); }
/* Inline code takes the bubble's colours, not the deck's code chip. */
.bubble :slotted(code) {
  padding: 0 .15em;
  color: inherit;
  background: color-mix(in srgb, currentColor 14%, transparent);
  font-family: var(--_journey-mono);
}
/* Tail pointing at the gopher. */
.bubble::after {
  content: '';
  position: absolute;
  bottom: 14px;
  width: 18px;
  height: 18px;
  background: inherit;
  border-right: 3px solid var(--_journey-ink);
  border-bottom: 3px solid var(--_journey-ink);
}
.right .bubble::after { right: -13px; transform: rotate(-45deg); }
.left .bubble::after { left: -13px; transform: rotate(135deg); }

.warn .bubble { background: var(--_journey-accent); color: var(--_journey-paper); }
.tag {
  display: block;
  margin-bottom: 4px;
  font-family: var(--_journey-mono);
  font-size: 13px;
  letter-spacing: .08em;
  text-transform: uppercase;
  opacity: .85;
}
.proverb .bubble { background: var(--_journey-surface); font-style: italic; font-weight: 600; }
.proverb .bubble::before { content: '“'; margin-right: 2px; color: var(--_journey-accent); font-weight: 800; }
.source {
  display: block;
  margin-top: 6px;
  font-style: normal;
  font-size: 14px;
  font-weight: 600;
  color: var(--_journey-muted);
}

@media (prefers-reduced-motion: reduce), print {
  .gopher-tip { transition: none; }
}
</style>
