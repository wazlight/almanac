<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { CalendarDays, House, Newspaper, Sparkles, UserRound } from '@lucide/vue'

const items = [
  { key: 'home', to: '/', label: 'Сегодня', icon: House },
  { key: 'calendar', to: '/calendar', label: 'Календарь', icon: CalendarDays },
  { key: 'news', to: '/news', label: 'Новости', icon: Newspaper },
  { key: 'entertainment', to: '/entertainment', label: 'Досуг', icon: Sparkles },
  { key: 'profile', to: '/profile', label: 'Профиль', icon: UserRound },
] as const

const route = useRoute()
const activeIndex = computed(() =>
  items.findIndex((i) => i.key === route.meta.dock),
)
</script>

<template>
  <nav
    aria-label="Основная навигация"
    class="dock-wrap pointer-events-none fixed inset-x-0 bottom-0 z-40 flex justify-center px-3"
  >
    <div class="dock pointer-events-auto relative flex items-center">
      <span
        v-if="activeIndex >= 0"
        class="dock-indicator"
        aria-hidden="true"
        :style="{ transform: `translateX(calc(${activeIndex} * (var(--dock-item) + var(--dock-gap))))` }"
      />
      <RouterLink
        v-for="item in items"
        :key="item.key"
        :to="item.to"
        class="dock-item"
        :class="{ 'is-active': route.meta.dock === item.key }"
        :aria-current="route.meta.dock === item.key ? 'page' : undefined"
      >
        <component :is="item.icon" class="dock-icon" :size="24" :stroke-width="1.8" />
        <span class="dock-label">{{ item.label }}</span>
      </RouterLink>
    </div>
  </nav>
</template>

<style scoped>
.dock-wrap {
  --dock-item: 76px;
  --dock-gap: 4px;
  padding-bottom: max(18px, env(safe-area-inset-bottom));
}
.dock {
  gap: var(--dock-gap);
  padding: 8px;
  border-radius: 9999px;
  background: var(--dock-bg);
  border: 1px solid var(--dock-line);
  box-shadow: var(--shadow-float);
  -webkit-backdrop-filter: blur(32px) saturate(180%);
  backdrop-filter: blur(32px) saturate(180%);
  animation: dock-in 0.9s var(--ease-soft) both;
}
.dock-indicator {
  position: absolute;
  top: 8px;
  left: 8px;
  width: var(--dock-item);
  height: 56px;
  border-radius: 9999px;
  background: var(--accent-soft);
  transition: transform 0.7s var(--ease-soft);
}
.dock-item {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  width: var(--dock-item);
  height: 56px;
  border-radius: 9999px;
  color: var(--ink-2);
  text-decoration: none;
  transition:
    color 0.4s var(--ease-soft),
    transform 0.5s var(--ease-out);
}
.dock-item:hover {
  color: var(--ink);
  transform: translateY(-3px) scale(1.06);
}
.dock-item:active {
  transform: scale(0.94);
}
.dock-item.is-active {
  color: var(--accent);
}
.dock-label {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.01em;
  line-height: 1;
}
@keyframes dock-in {
  from {
    opacity: 0;
    transform: translateY(40px) scale(0.96);
  }
}
@media (max-width: 440px) {
  .dock-wrap {
    --dock-item: 62px;
    --dock-gap: 2px;
  }
}
</style>
