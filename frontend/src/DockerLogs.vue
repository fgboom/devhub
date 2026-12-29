<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from "vue";
import Icon from "./Icon.vue";
const props = defineProps<{
  local?: boolean;
  url?: string;
  id: string;
  state: string;
  action: string;
}>();
const emit = defineEmits<{ ended: [] }>();
const active =
  !props.action &&
  (["running", "paused"].includes(props.state) ||
    !!(props.local && props.state === "failed"));
const subject = props.local ? "服务" : "容器";
const waiting =
  props.action === "restart" || props.state === "restarting"
    ? "正在重启，等待本次启动日志…"
    : props.action === "start"
      ? "正在启动" + subject + "…"
      : props.action === "stop"
        ? "正在停止" + subject + "…"
        : props.state === "external"
          ? "服务由外部启动，无法读取其控制台日志。"
          : subject + "未运行，启动后将在这里显示日志。";
const lines = ref<string[]>([]);
const output = ref<HTMLPreElement>();
const follow = ref(true);
const state = ref("正在连接");
const failed = ref(false);
let source: EventSource | undefined;
let frame = 0;
let buffer: string[] = [];
function paint() {
  frame = 0;
  lines.value = lines.value.concat(buffer).slice(-500);
  buffer = [];
  if (follow.value) nextTick(scroll);
}
function scroll() {
  if (output.value) output.value.scrollTop = output.value.scrollHeight;
}
function clear() {
  buffer = [];
  lines.value = [];
}
function connect() {
  source?.close();
  clear();
  failed.value = false;
  state.value = "正在连接";
  if (!active) return;
  const stream = new EventSource(
    props.url ?? "/api/containers/" + props.id + "/logs",
  );
  source = stream;
  stream.onopen = () => {
    state.value = "实时输出";
  };
  stream.addEventListener("entry", (e) => {
    const line: string = JSON.parse(e.data);
    buffer.push(
      line
        .replace(/\x1b\[[0-9;?]*[a-zA-Z]/g, "")
        .replace(/^(\d{4}-\d\d-\d\d)T(\d\d:\d\d:\d\d)\.\d+Z /, "$1 $2 UTC  "),
    );
    if (buffer.length > 500) buffer.shift();
    if (!frame) frame = requestAnimationFrame(paint);
  });
  function finish(message: string, isError: boolean) {
    stream.close();
    state.value = message;
    failed.value = isError;
  }
  stream.addEventListener("end", () => {
    if (!props.local) clear();
    finish("输出已结束", false);
    if (props.state !== "failed") emit("ended");
  });
  stream.addEventListener("failed", (e) => finish(JSON.parse(e.data), true));
  stream.onerror = () => finish("日志连接中断，请重新加载", true);
}
onMounted(() => {
  if (active) connect();
  else state.value = props.action ? "操作中" : "未连接";
});
onUnmounted(() => {
  source?.close();
  cancelAnimationFrame(frame);
});
</script>
<template>
  <section class="console">
    <div class="logbar">
      <div class="heading">
        <Icon name="terminal" />控制台日志<small :class="{ failed }">{{
          state
        }}</small>
      </div>
      <div v-if="active" class="options">
        <label
          ><input
            type="checkbox"
            v-model="follow"
            @change="follow && scroll()"
          />自动滚动</label
        >
        <button @click="clear">清空显示</button>
        <button @click="connect"><Icon name="refresh-cw" />重新加载</button>
      </div>
    </div>
    <div v-if="!active" class="waiting">
      <Icon name="terminal" />{{ waiting }}
    </div>
    <pre v-else ref="output" tabindex="0" :aria-label="subject + '日志'">{{
      lines.length ? lines.join("\n") : failed ? state : "暂无日志输出"
    }}</pre>
  </section>
</template>
<style scoped>
.console {
  margin-top: 22px;
  border-radius: 14px;
  background: #10212a;
  color: #e2f1f2;
  overflow: hidden;
}
.logbar,
.heading,
.options,
label,
button {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.logbar {
  background: #18313a;
  justify-content: space-between;
  padding: 14px 18px;
}
.heading {
  font-size: 15px;
  font-weight: 600;
}
small {
  font-weight: 400;
  color: #6fe6be;
}
.failed {
  color: #ffb5a8;
}
.options,
label,
button {
  font-size: 12px;
  color: #d1dfe1;
}
label {
  cursor: pointer;
  gap: 4px;
}
input {
  accent-color: #0aaa84;
}
button {
  border-color: #476068;
  background: transparent;
  height: 30px;
  padding: 0 9px;
  gap: 6px;
}
button:hover {
  background: #2d4e58;
}
button svg {
  width: 14px;
}
.waiting {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 170px;
  color: #9ab5be;
  font-size: 13px;
  padding: 16px;
}
pre {
  height: clamp(240px, 35vh, 480px);
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font: 13px/1.75 monospace;
  margin: 0;
  padding: 18px;
  color: #cce3e5;
  color-scheme: dark;
}
</style>
