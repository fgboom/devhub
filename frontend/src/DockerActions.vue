<script setup lang="ts">
import { eligible } from "./docker";
import Icon from "./Icon.vue";
const props = defineProps<{
  states: string[];
  batch?: boolean;
  pending: string;
  disabled: boolean;
}>();
const emit = defineEmits<{ action: [action: "start" | "stop" | "restart"] }>();
const actions = [
  { id: "start", label: "启动", icon: "play" },
  {
    id: "stop",
    label: "停止",
    icon: "square",
  },
  {
    id: "restart",
    label: "重启",
    icon: "refresh-cw",
  },
] as const;
function allowed(states: readonly string[]) {
  return (
    !props.pending &&
    !props.disabled &&
    props.states.some((state) => states.includes(state))
  );
}
</script>
<template>
  <div class="docker-actions" :aria-busy="!!pending">
    <button
      v-for="a in actions"
      :key="a.id"
      type="button"
      :class="a.id"
      :disabled="!allowed(eligible[a.id])"
      @click="emit('action', a.id)"
    >
      <Icon :name="a.icon" />{{ a.label }}{{ batch ? "全部" : ""
      }}{{ pending === a.id ? "中…" : "" }}
    </button>
  </div>
</template>
<style scoped>
.docker-actions {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
button {
  height: 34px;
  font-size: 13px;
  padding: 0 11px;
  gap: 5px;
  box-shadow: none;
}
button svg {
  width: 14px;
  height: 14px;
}
button:disabled {
  cursor: not-allowed;
  opacity: 0.45;
}
button.start:enabled {
  background: #e4f8f0;
  color: #007752;
  border-color: #bfead9;
}
button.stop:enabled {
  background: #fff4f2;
  color: #b74438;
  border-color: #f8d6d0;
}
button.restart:enabled {
  color: #275b99;
  background: #f0f6ff;
  border-color: #d5e6fa;
}
button:enabled:hover {
  filter: brightness(0.95);
  border-color: currentColor;
}
.card button {
  height: 29px;
  padding: 0 8px;
  font-size: 12px;
}
</style>
