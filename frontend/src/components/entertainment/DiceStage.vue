<script setup lang="ts">
import { onBeforeUnmount, reactive, ref, watch } from 'vue'

const props = defineProps<{
  sides: 6 | 20
  /** Result shown at rest; null means nothing has been rolled yet. */
  value: number | null
  /** Increment to play one tumble towards `value`. */
  rollKey: number
}>()

const PIPS: Record<number, number[]> = {
  1: [4],
  2: [0, 8],
  3: [0, 4, 8],
  4: [0, 2, 6, 8],
  5: [0, 2, 4, 6, 8],
  6: [0, 2, 3, 5, 6, 8],
}
const FACES = [
  { n: 1, cls: 'f1' },
  { n: 2, cls: 'f2' },
  { n: 3, cls: 'f3' },
  { n: 4, cls: 'f4' },
  { n: 5, cls: 'f5' },
  { n: 6, cls: 'f6' },
]
// Cube rotation that brings face N to the viewer.
const BASE: Record<number, [number, number]> = {
  1: [0, 0],
  2: [0, -90],
  3: [-90, 0],
  4: [90, 0],
  5: [0, 90],
  6: [0, 180],
}

const rot = reactive({ x: 0, y: 0, z: 0 })
const rolling = ref(false)
const shownNumber = ref<number | null>(props.value)
let cycle: ReturnType<typeof setInterval> | undefined
let settle: ReturnType<typeof setTimeout> | undefined

function nextTurn(current: number, base: number, turns: number) {
  return (Math.floor(current / 360) + turns) * 360 + base
}

function restAt(value: number | null) {
  if (props.sides === 6 && value) {
    const [bx, by] = BASE[value]
    rot.x = nextTurn(0, bx, 0)
    rot.y = nextTurn(0, by, 0)
    rot.z = 0
  } else {
    rot.x = rot.y = rot.z = 0
  }
  shownNumber.value = value
}
restAt(props.value)

function tumble() {
  clearInterval(cycle)
  clearTimeout(settle)
  const value = props.value
  if (!value) return
  rolling.value = true
  const turns = () => 2 + Math.floor(Math.random() * 2)
  if (props.sides === 6) {
    const [bx, by] = BASE[value]
    rot.x = nextTurn(rot.x, bx, turns())
    rot.y = nextTurn(rot.y, by, turns())
    rot.z = nextTurn(rot.z, 0, turns() - 1)
  } else {
    rot.x = nextTurn(rot.x, 0, turns())
    rot.y = nextTurn(rot.y, 0, turns())
    rot.z = nextTurn(rot.z, 0, 1)
    cycle = setInterval(() => {
      shownNumber.value = 1 + Math.floor(Math.random() * 20)
    }, 70)
  }
  settle = setTimeout(() => {
    clearInterval(cycle)
    shownNumber.value = value
    rolling.value = false
  }, 1500)
}

watch(() => props.rollKey, tumble)
watch(
  () => [props.sides, props.value] as const,
  ([, v], [, oldV]) => {
    // Switching die type or date restores a resting state without a tumble.
    if (!rolling.value && v !== oldV) restAt(v)
  },
)
watch(
  () => props.sides,
  () => restAt(props.value),
)

onBeforeUnmount(() => {
  clearInterval(cycle)
  clearTimeout(settle)
})
</script>

<template>
  <div class="stage" :data-rolling="rolling" data-testid="dice-stage">
    <div class="hop" :class="{ 'is-hopping': rolling }">
      <div class="tilt" :class="sides === 6 ? 'tilt-cube' : 'tilt-gem'">
        <div
          class="body"
          :style="{ transform: `rotateX(${rot.x}deg) rotateY(${rot.y}deg) rotateZ(${rot.z}deg)` }"
        >
          <template v-if="sides === 6">
            <div v-for="f in FACES" :key="f.n" class="face" :class="f.cls">
              <template v-if="value">
                <span v-for="i in 9" :key="i" class="cell">
                  <i v-if="PIPS[f.n].includes(i - 1)" class="pip" />
                </span>
              </template>
              <span v-else class="q">?</span>
            </div>
          </template>
          <template v-else>
            <div class="gem gem-front">
              <svg viewBox="0 0 120 120" class="gem-lines" aria-hidden="true">
                <g fill="none" stroke="currentColor" stroke-opacity=".4" stroke-width="1.4">
                  <path d="M60 4 L110 32 110 88 60 116 10 88 10 32Z" />
                  <path d="M60 4 L36 54 84 54Z M10 32 L36 54 10 88 M110 32 L84 54 110 88 M36 54 L60 116 84 54" />
                </g>
              </svg>
              <span class="gem-num">{{ shownNumber ?? '?' }}</span>
            </div>
            <div class="gem gem-back" />
          </template>
        </div>
      </div>
    </div>
    <div class="shadow" :class="{ 'is-hopping': rolling }" />
  </div>
</template>

<style scoped>
.stage {
  --s: 120px;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 280px;
  perspective: 900px;
}
.hop {
  transform-style: preserve-3d;
}
.hop.is-hopping {
  animation: hop 1.5s var(--ease-out) both;
}
@keyframes hop {
  0% { transform: translateY(0) scale(1); }
  18% { transform: translateY(-84px) scale(1.12); }
  42% { transform: translateY(0) scale(1); }
  56% { transform: translateY(-26px) scale(1.04); }
  72% { transform: translateY(0) scale(1); }
  84% { transform: translateY(-7px); }
  100% { transform: translateY(0); }
}
.tilt {
  transform-style: preserve-3d;
}
.tilt-cube {
  transform: rotateX(-20deg) rotateY(26deg);
}
.tilt-gem {
  transform: rotateX(-8deg) rotateY(10deg);
}
.body {
  position: relative;
  width: var(--s);
  height: var(--s);
  transform-style: preserve-3d;
  transition: transform 1.5s var(--ease-out);
}
.face {
  position: absolute;
  inset: 0;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  grid-template-rows: repeat(3, 1fr);
  padding: 15%;
  border-radius: 22px;
  background: var(--surface);
  border: 1px solid var(--line);
  box-shadow: inset 0 0 22px rgba(0, 0, 0, 0.06);
  -webkit-backface-visibility: hidden;
  backface-visibility: hidden;
}
:global(.dark) .face {
  background: #f5f5f7;
  border-color: rgba(255, 255, 255, 0.2);
}
.f1 { transform: translateZ(calc(var(--s) / 2)); }
.f6 { transform: rotateY(180deg) translateZ(calc(var(--s) / 2)); }
.f2 { transform: rotateY(90deg) translateZ(calc(var(--s) / 2)); }
.f5 { transform: rotateY(-90deg) translateZ(calc(var(--s) / 2)); }
.f3 { transform: rotateX(90deg) translateZ(calc(var(--s) / 2)); }
.f4 { transform: rotateX(-90deg) translateZ(calc(var(--s) / 2)); }
.cell {
  display: flex;
  align-items: center;
  justify-content: center;
}
.pip {
  width: 78%;
  aspect-ratio: 1;
  border-radius: 9999px;
  background: #1d1d1f;
}
.f1 .pip {
  background: var(--accent);
}
:global(.dark) .f1 .pip {
  background: #0071e3;
}
.q {
  grid-area: 2 / 2;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 40px;
  font-weight: 700;
  color: #6e6e73;
}
.gem {
  position: absolute;
  inset: -6px;
  clip-path: polygon(50% 0, 93% 25%, 93% 75%, 50% 100%, 7% 75%, 7% 25%);
  background: linear-gradient(150deg, #ffffff 0%, #e3e3e8 100%);
  color: #1d1d1f;
  display: flex;
  align-items: center;
  justify-content: center;
}
:global(.dark) .gem {
  background: linear-gradient(150deg, #fafafa 0%, #cfcfd4 100%);
}
.gem-front {
  transform: translateZ(1px);
  -webkit-backface-visibility: hidden;
  backface-visibility: hidden;
}
.gem-back {
  transform: rotateY(180deg) translateZ(1px);
  background: #d2d2d7;
  -webkit-backface-visibility: hidden;
  backface-visibility: hidden;
}
.gem-lines {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}
.gem-num {
  position: relative;
  font-size: 44px;
  font-weight: 700;
  letter-spacing: -0.04em;
  font-variant-numeric: tabular-nums;
}
.shadow {
  position: absolute;
  bottom: 14px;
  width: 140px;
  height: 22px;
  border-radius: 50%;
  background: radial-gradient(closest-side, rgba(0, 0, 0, 0.22), transparent);
  filter: blur(4px);
}
:global(.dark) .shadow {
  background: radial-gradient(closest-side, rgba(255, 255, 255, 0.1), transparent);
}
.shadow.is-hopping {
  animation: shadow 1.5s var(--ease-out) both;
}
@keyframes shadow {
  0% { transform: scale(1); opacity: 1; }
  18% { transform: scale(0.55); opacity: 0.45; }
  42% { transform: scale(1); opacity: 1; }
  56% { transform: scale(0.8); opacity: 0.7; }
  72% { transform: scale(1); opacity: 1; }
  100% { transform: scale(1); opacity: 1; }
}
@media (max-width: 440px) {
  .stage {
    --s: 100px;
    height: 240px;
  }
}
</style>
