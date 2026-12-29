<script setup lang="ts">
import { ref, onUnmounted } from "vue";
import { Copy, Check, FolderOpen, ExternalLink } from "lucide-vue-next";
import { folderRequest } from "./project";
const props = defineProps<{
  text: string;
  label: string;
  projectId?: number;
  directory?: string;
  link?: boolean;
}>();
const status = ref(""),
  busy = ref(false);
let timer: number;
function notify(message: string) {
  clearTimeout(timer);
  status.value = message;
  timer = window.setTimeout(() => (status.value = ""), 2500);
}
onUnmounted(() => clearTimeout(timer));
async function copy() {
  try {
    await navigator.clipboard.writeText(props.text);
    notify("已复制");
  } catch {
    notify("复制失败，请手动复制");
  }
}
async function open() {
  busy.value = true;
  try {
    await folderRequest("/api/projects/" + props.projectId + "/open", {
      directory: props.directory || ".",
    });
    notify("已请求打开");
  } catch (err) {
    notify(err instanceof Error ? err.message : "打开失败");
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="location">
    <span class="caption">{{ label }}</span
    ><span class="value">{{ text }}</span>
    <div class="actions-local">
      <button
        type="button"
        :title="'复制' + label"
        :aria-label="'复制' + label"
        @click="copy"
      >
        <Check v-if="status === '已复制'" :size="15" /><Copy
          v-else
          :size="15"
        />
      </button>
      <button
        v-if="projectId"
        type="button"
        :disabled="busy"
        :aria-label="'打开' + label"
        title="打开文件夹"
        @click="open"
      >
        <FolderOpen :size="16" />
      </button>
      <a
        v-if="link"
        :href="text"
        target="_blank"
        rel="noopener noreferrer"
        title="打开地址"
        aria-label="打开地址"
        ><ExternalLink :size="15"
      /></a>
    </div>
    <span v-if="status" role="status">{{ status }}</span>
  </div>
</template>
<style scoped>
.location {
  display: flex;
  gap: 7px;
  align-items: center;
  flex-wrap: wrap;
  font-size: 13px;
  min-width: 0;
  color: #46586a;
}
.caption {
  color: #748492;
  white-space: nowrap;
}
.value {
  overflow-wrap: anywhere;
  min-width: 0;
  max-width: 100%;
  font: 13px/1.6 monospace;
  user-select: all;
}
.actions-local {
  display: flex;
  gap: 3px;
}
.actions-local button,
a {
  display: grid;
  place-items: center;
  height: 28px;
  width: 28px;
  border: 0;
  padding: 0;
  border-radius: 7px;
  color: #537180;
  background: transparent;
  box-shadow: none;
}
.actions-local button:hover,
a:hover {
  background: #def5ee;
  color: var(--green);
}
[role="status"] {
  color: var(--green);
  font-size: 12px;
}
@media (max-width: 600px) {
  .value {
    order: 3;
    flex-basis: 100%;
  }
  .actions-local {
    margin-left: auto;
  }
}
</style>
