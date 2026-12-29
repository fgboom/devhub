<script setup lang="ts">
import { ref } from "vue";
import { Folder, ArrowUp, ChevronRight } from "lucide-vue-next";
import { folderRequest } from "./project";
const modal = ref<HTMLDialogElement>(),
  folders = ref<string[]>([]),
  current = ref(""),
  relative = ref(""),
  error = ref(""),
  busy = ref(false),
  root = ref(""),
  query = ref("");
let choose: (value: string) => void;
function open(base: string, callback: (path: string) => void) {
  choose = callback;
  root.value = base;
  current.value = relative.value = query.value = "";
  folders.value = [];
  modal.value?.showModal();
  load("");
}
async function load(dir: string) {
  busy.value = true;
  error.value = "";
  try {
    const res = await folderRequest(
      "/api/folders",
      root.value ? { root: root.value, directory: dir } : { root: dir },
    );
    const data = await res.json();
    current.value = data.path;
    relative.value = dir;
    folders.value = data.folders;
    query.value = "";
  } catch (e) {
    error.value = e instanceof Error ? e.message : "无法读取目录";
  } finally {
    busy.value = false;
  }
}
function up() {
  const path = root.value ? relative.value : current.value;
  load(
    path.slice(0, Math.max(0, path.lastIndexOf("/"))) ||
      (root.value ? "" : "/"),
  );
}
function descend(name: string) {
  load(
    [root.value ? relative.value : current.value.replace(/\/$/, ""), name]
      .filter((s, i) => !root.value || i || s)
      .join("/"),
  );
}
defineExpose({ open });
</script>
<template>
  <dialog
    ref="modal"
    aria-label="选择目录"
    @cancel="busy && $event.preventDefault()"
  >
    <h2>{{ root ? "选择工作目录" : "选择项目目录" }}</h2>
    <div class="bar-local">
      <button
        type="button"
        title="上一级"
        :disabled="busy || !current || (root ? !relative : current === '/')"
        @click="up"
      >
        <ArrowUp :size="16" /></button
      >{{ current || root }}
    </div>
    <input
      type="search"
      v-model="query"
      placeholder="筛选当前文件夹"
      aria-label="筛选当前文件夹"
    />
    <div class="folder-list" :key="current">
      <div v-if="error" role="alert">{{ error }}</div>
      <span v-if="busy">正在读取…</span>
      <template v-else
        ><button
          v-for="f in folders.filter(
            (x) =>
              x.toLowerCase().includes(query.toLowerCase()) &&
              (!x.startsWith('.') || query.startsWith('.')),
          )"
          :key="f"
          type="button"
          @click="descend(f)"
        >
          <Folder :size="17" />{{ f }}<ChevronRight :size="14" /></button
      ></template>
    </div>
    <div class="foot">
      <button type="button" :disabled="busy" @click="modal?.close()">
        取消</button
      ><button
        type="button"
        class="primary"
        :disabled="busy || !current || current === '/' || !!error"
        @click="
          choose(root ? relative : current);
          modal?.close();
        "
      >
        选择此目录
      </button>
    </div>
  </dialog>
</template>
<style scoped>
dialog {
  width: min(480px, 93vw);
  border: none;
  border-radius: 16px;
  padding: 20px;
  color: #273944;
}
dialog::backdrop {
  background: #142e3c55;
  backdrop-filter: blur(3px);
}
.bar-local,
.foot {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 14px 0;
  font-size: 13px;
  color: #627584;
  overflow-wrap: anywhere;
}
.bar-local button {
  padding: 7px;
  height: 32px;
}
input {
  border: 1px solid #dbe4e7;
  padding: 10px;
  border-radius: 8px;
  width: 100%;
}
.folder-list {
  margin-top: 8px;
  overflow: auto;
  height: min(38vh, 320px);
}
.folder-list:empty:after {
  content: "没有可显示的子目录";
  display: block;
  text-align: center;
  margin: 36px 0;
  color: #70808e;
}
.folder-list button {
  width: 100%;
  box-shadow: none;
  border: 0;
  height: auto;
  padding: 11px;
  text-align: left;
  overflow-wrap: anywhere;
}
.folder-list button:hover {
  background: #ecf8f5;
}
.folder-list svg {
  color: var(--green);
}
.folder-list svg:last-child {
  margin-left: auto;
}
.foot {
  justify-content: flex-end;
  margin-bottom: 0;
}
</style>
