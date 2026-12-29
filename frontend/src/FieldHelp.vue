<script setup lang="ts">
import { CircleHelp } from "lucide-vue-next";
defineProps<{ text: string }>();
</script>
<template>
  <span class="help" tabindex="0" :aria-label="text" role="note"
    ><CircleHelp :size="14" /><span role="tooltip">{{ text }}</span></span
  >
</template>
<style scoped>
.help {
  display: inline-flex;
  position: relative;
  vertical-align: middle;
  margin-left: 4px;
  color: #78909b;
  cursor: help;
}
.help span {
  display: none;
  position: absolute;
  z-index: 4;
  bottom: calc(100% + 7px);
  right: -20px;
  background: #18333c;
  color: white;
  border-radius: 8px;
  padding: 10px 12px;
  font-size: 12px;
  line-height: 1.6;
  width: min(205px, 50vw);
  font-weight: 400;
}
.help:is(:focus, :hover) span {
  display: block;
}
</style>
