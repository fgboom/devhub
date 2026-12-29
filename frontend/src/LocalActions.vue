<script setup lang="ts">
import { type Runtime, type Action, allowed } from "./project";
import Icon from "./Icon.vue";
defineProps<{ items: Runtime[]; pending?: string; disabled?: boolean }>();
defineEmits<{ action: [value: Action] }>();
const buttons = [
  ["start", "play", "启动"],
  ["stop", "square", "停止"],
  ["restart", "refresh-cw", "重启"],
] as const;
</script>
<template>
  <div class="local-actions">
    <button
      v-for="[id, icon, label] in buttons"
      type="button"
      :key="id"
      :class="id"
      :disabled="disabled || !!pending || !items.some((r) => allowed(r, id))"
      @click="$emit('action', id)"
      :title="items.length > 1 ? label + '所有可操作的服务' : label"
    >
      <Icon :name="icon" />{{ label }}{{ pending === id ? "中…" : "" }}
    </button>
  </div>
</template>
<style scoped>
.local-actions {
  position: relative;
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}
button {
  height: 32px;
  gap: 4px;
  font-size: 13px;
  padding: 0 9px;
  box-shadow: none;
}
button svg {
  width: 14px;
  height: 14px;
}
button:disabled {
  opacity: 0.42;
  cursor: not-allowed;
}
.start:enabled {
  background: #e4f8f0;
  color: #007752;
  border-color: #bfead9;
}
.stop:enabled {
  background: #fff4f2;
  color: #b74438;
  border-color: #f8d6d0;
}
.restart:enabled {
  background: #f0f6ff;
  color: #275b99;
  border-color: #d5e6fa;
}
button:enabled:hover {
  border-color: currentColor;
}
.card button {
  padding: 0 6px;
  height: 29px;
  font-size: 12px;
}
</style>
