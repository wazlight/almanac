<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import type { TarotCardDef } from '@/api/types'

const props = defineProps<{ card: TarotCardDef | null; reversed: boolean; flipped: boolean }>()

// Lift the card slightly while it turns, so the flip reads as a physical object.
const lifting = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined
watch(
  () => props.flipped,
  () => {
    lifting.value = false
    clearTimeout(timer)
    requestAnimationFrame(() => {
      lifting.value = true
      timer = setTimeout(() => (lifting.value = false), 1700)
    })
  },
)
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="tarot-scene" :class="{ lifting }" data-testid="tarot-card" :data-flipped="flipped">
    <div class="tarot-card" :class="{ 'is-flipped': flipped }">
      <!-- Back -->
      <div class="face back" aria-hidden="true">
        <svg viewBox="0 0 200 320" class="h-full w-full">
          <rect x="14" y="14" width="172" height="292" rx="22" fill="none" stroke="currentColor" stroke-opacity=".35" />
          <g fill="none" stroke="currentColor" stroke-opacity=".5" transform="translate(100 160)">
            <circle r="26" />
            <circle r="50" stroke-opacity=".35" />
            <circle r="74" stroke-opacity=".2" />
            <path d="M0-26 L6-6 26 0 6 6 0 26-6 6-26 0-6-6Z" fill="currentColor" fill-opacity=".85" stroke="none" />
          </g>
        </svg>
      </div>
      <!-- Front -->
      <div class="face front">
        <template v-if="card">
          <p class="roman">{{ card.roman }}</p>
          <svg viewBox="0 0 120 120" class="emblem" :class="{ 'is-reversed': reversed }" aria-hidden="true">
            <g fill="none" stroke="currentColor" stroke-width="1.5">
              <circle cx="60" cy="60" r="44" />
              <circle cx="60" cy="60" r="30" stroke-opacity=".5" />
              <path d="M60 14 L68 52 106 60 68 68 60 106 52 68 14 60 52 52Z" fill="currentColor" fill-opacity=".9" stroke="none" />
            </g>
          </svg>
          <p class="name">{{ card.name }}</p>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tarot-scene {
  width: 248px;
  height: 396px;
  perspective: 1600px;
}
.tarot-card {
  position: relative;
  width: 100%;
  height: 100%;
  transform-style: preserve-3d;
  transition: transform 1.6s cubic-bezier(0.34, 0.9, 0.3, 1);
}
.tarot-scene.lifting {
  animation: lift 1.6s cubic-bezier(0.45, 0, 0.25, 1);
}
@keyframes lift {
  0%,
  100% {
    transform: translateY(0) scale(1);
  }
  40% {
    transform: translateY(-22px) scale(1.05);
  }
}
.tarot-card.is-flipped {
  transform: rotateY(180deg);
}
.face {
  position: absolute;
  inset: 0;
  border-radius: 28px;
  -webkit-backface-visibility: hidden;
  backface-visibility: hidden;
  box-shadow: var(--shadow-float);
  overflow: hidden;
}
.back {
  background: #1d1d1f;
  color: #f5f5f7;
}
:global(.dark) .back {
  background: #2a2a2d;
}
.front {
  transform: rotateY(180deg);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: space-between;
  padding: 28px 22px 30px;
  background: var(--surface);
  color: var(--ink);
  border: 1px solid var(--line);
}
:global(.dark) .front {
  background: #f5f5f7;
  color: #1d1d1f;
}
.roman {
  font-size: 22px;
  font-weight: 600;
  letter-spacing: 0.18em;
  color: inherit;
  opacity: 0.6;
}
.emblem {
  width: 150px;
  height: 150px;
  transition: transform 1s var(--ease-soft);
}
.emblem.is-reversed {
  transform: rotate(180deg);
}
.name {
  text-align: center;
  font-size: 22px;
  line-height: 1.15;
  font-weight: 700;
  letter-spacing: -0.02em;
}
@media (max-width: 440px) {
  .tarot-scene {
    width: 208px;
    height: 332px;
  }
  .emblem {
    width: 120px;
    height: 120px;
  }
}
</style>
