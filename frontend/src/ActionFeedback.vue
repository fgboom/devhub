<script setup lang="ts">
import { ref, onUnmounted } from "vue";
import {
  CircleCheck,
  CircleAlert,
  RefreshCw,
  Square,
  LoaderCircle,
  X,
} from "lucide-vue-next";
const dialog = ref<HTMLDialogElement>();
const prompt = ref({ name: "", restart: false, kind: "容器" });
let resolve: ((ok: boolean) => void) | undefined;
function confirmAction(name: string, restart: boolean, kind = "容器") {
  dismiss();
  prompt.value = { name, restart, kind };
  return new Promise<boolean>((done) => {
    resolve = done;
    dialog.value!.showModal();
  });
}
function finish(ok = false) {
  dialog.value?.close();
  resolve?.(ok);
  resolve = undefined;
}
type Tone = "busy" | "success" | "failure";
const message = ref<{ tone: Tone; title: string; detail: string }>();
let timer: number | undefined;
function dismiss() {
  clearTimeout(timer);
  message.value = undefined;
}
function notify(tone: Tone, title: string, detail: string) {
  clearTimeout(timer);
  message.value = { tone, title, detail };
  if (tone !== "busy")
    timer = window.setTimeout(dismiss, tone === "failure" ? 7000 : 3200);
}
onUnmounted(() => {
  clearTimeout(timer);
  resolve?.(false);
});
defineExpose({ confirmAction, notify });
</script>
<template>
  <Teleport to="body">
    <dialog
      ref="dialog"
      :class="{ restart: prompt.restart }"
      aria-labelledby="question"
      aria-describedby="explain"
      @cancel.prevent="finish()"
      @click.self="finish()"
    >
      <div class="body">
        <div class="symbol">
          <RefreshCw v-if="prompt.restart" :size="22" /><Square
            v-else
            :size="19"
            fill="currentColor"
          />
        </div>
        <button class="close" aria-label="关闭" @click="finish()">
          <X :size="18" />
        </button>
        <h2 id="question">
          {{ prompt.restart ? "重启" : "停止" }}{{ prompt.kind }}？
        </h2>
        <p id="explain">
          <b>{{ prompt.name }}</b>
          {{
            prompt.restart
              ? "会短暂中断服务。重启后，控制台将从本次启动开始显示日志。"
              : "将停止运行，当前连接会断开。你可以随时重新启动它。"
          }}
        </p>
        <div class="choices">
          <button autofocus @click="finish()">取消</button
          ><button class="confirm" @click="finish(true)">
            确认{{ prompt.restart ? "重启" : "停止" }}
          </button>
        </div>
      </div>
    </dialog>
    <Transition name="pop">
      <aside
        v-if="message"
        :class="['feedback', message.tone]"
        role="status"
        aria-live="polite"
      >
        <div class="symbol">
          <CircleCheck v-if="message.tone === 'success'" /><CircleAlert
            v-else-if="message.tone === 'failure'"
          /><LoaderCircle v-else class="spin" />
        </div>
        <div>
          <b>{{ message.title }}</b>
          <p>{{ message.detail }}</p>
        </div>
        <button class="close" aria-label="关闭提示" @click="dismiss">
          <X :size="16" />
        </button>
      </aside>
    </Transition>
  </Teleport>
</template>
<style scoped>
dialog,
.feedback {
  --accent: #cf403c;
  --tint: #fff0ef;
  border: 1px solid #e3eaeb;
  border-radius: 18px;
  color: #18292d;
  background: white;
  box-shadow:
    0 18px 65px #0b243526,
    0 3px 12px #1733490d;
}
dialog {
  width: min(408px, 92vw);
  padding: 0;
}
dialog[open] {
  animation: appear 0.18s ease-out;
}
dialog::backdrop {
  background: #0c202d66;
  backdrop-filter: blur(4px);
}
.body {
  padding: 26px;
}
.restart,
.busy {
  --accent: #2865c1;
  --tint: #ebf3ff;
}
.symbol {
  display: grid;
  place-items: center;
  width: 46px;
  height: 46px;
  border-radius: 14px;
  background: var(--tint);
  color: var(--accent);
}
h2 {
  font-weight: 650;
  line-height: 1.5;
  font-size: 20px;
  margin: 18px 0 8px;
}
p {
  line-height: 1.75;
  color: #677582;
  margin: 0;
  overflow-wrap: anywhere;
}
p b {
  color: #253542;
}
button {
  justify-content: center;
}
button:hover {
  background: #f4f7f8;
}
button:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.close {
  width: 30px;
  height: 30px;
  box-shadow: none;
  background: transparent;
  border: 0;
  padding: 0;
  color: #62707c;
}
dialog .close {
  position: absolute;
  top: 16px;
  right: 16px;
}
.choices {
  display: flex;
  gap: 10px;
  margin-top: 26px;
  justify-content: flex-end;
}
.choices button {
  min-width: 86px;
}
.confirm {
  background: var(--accent);
  color: #fff;
  border-color: transparent;
}
.confirm:hover {
  filter: brightness(0.93);
}
.feedback {
  position: fixed;
  right: 22px;
  top: 86px;
  z-index: 30;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  width: min(346px, calc(100vw - 32px));
  border-radius: 14px;
  padding: 15px 12px 15px 16px;
  box-shadow: 0 8px 30px #122c3824;
}
.feedback .symbol {
  height: 38px;
  width: 38px;
  border-radius: 50%;
}
.feedback svg {
  max-width: 21px;
}
.feedback p {
  margin-top: 3px;
  line-height: 1.5;
  font-size: 13px;
}
.success {
  --accent: #008463;
  --tint: #ddf8ec;
}
.pop-enter-active,
.pop-leave-active {
  transition: 0.22s ease;
}
.pop-enter-from,
.pop-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
.spin {
  animation: spin 0.9s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@keyframes appear {
  from {
    opacity: 0;
    transform: translateY(8px) scale(0.98);
  }
}
@media (max-width: 680px) {
  .feedback {
    right: 16px;
    top: auto;
    bottom: 20px;
  }
}
@media (prefers-reduced-motion: reduce) {
  dialog[open],
  .spin,
  .pop-enter-active,
  .pop-leave-active {
    animation: none;
    transition: none;
  }
}
</style>
