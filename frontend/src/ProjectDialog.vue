<script setup lang="ts">
import { ref, nextTick } from "vue";
import {
  FolderPlus,
  FolderOpen,
  FolderMinus,
  PencilLine,
  X,
  Plus,
  Trash2,
  Server,
} from "lucide-vue-next";
import LocationLine from "./LocationLine.vue";
import FolderPicker from "./FolderPicker.vue";
import FieldHelp from "./FieldHelp.vue";
import {
  type Project,
  blank,
  icons,
  service,
  protocols,
  workPath,
  portUrl,
  type Service,
} from "./project";
const picker = ref<InstanceType<typeof FolderPicker>>();
function browse(s?: Service) {
  if (s && !draft.value.path.startsWith("/")) {
    error.value = "请先填写项目目录的绝对路径";
    return;
  }
  error.value = "";
  picker.value?.open(s ? draft.value.path : "", (path) => {
    if (s) s.directory = path;
    else draft.value.path = path;
  });
}
const emit = defineEmits<{ changed: [name: string, mode: string] }>();
const dialog = ref<HTMLDialogElement>(),
  body = ref<HTMLElement>();
const draft = ref(blank()),
  removing = ref(false),
  error = ref(""),
  saving = ref(false);
async function open(project?: Project, remove = false) {
  draft.value = project ? JSON.parse(JSON.stringify(project)) : blank();
  draft.value.icon ||= "终端";
  for (const svc of draft.value.services) {
    if (svc.directory === ".") svc.directory = "";
    for (const t of svc.ports) t.path ||= "/";
  }
  removing.value = remove;
  error.value = "";
  await nextTick();
  dialog.value?.showModal();
  body.value?.scrollTo(0, 0);
}
defineExpose({ open });
async function addService() {
  draft.value.services.push(service(""));
  await nextTick();
  body.value
    ?.querySelector<HTMLInputElement>(".service:last-child input")
    ?.focus();
}
async function submit() {
  if (saving.value) return;
  saving.value = true;
  error.value = "";
  const p = draft.value;
  try {
    const response = await fetch(
      "/api/projects" +
        (p.id ? "/" + p.id : "") +
        (removing.value ? "/remove" : ""),
      {
        method: "POST",
        headers: { "X-DevHub": "1", "Content-Type": "application/json" },
        body: removing.value ? undefined : JSON.stringify(p),
        signal: AbortSignal.timeout(10000),
      },
    );
    if (!response.ok) {
      error.value = (await response.json()).error || "保存失败";
      return;
    }
    const name = removing.value ? p.name : (await response.json()).name;
    dialog.value?.close();
    emit("changed", name, removing.value ? "remove" : p.id ? "edit" : "add");
  } catch {
    error.value = "无法确认操作结果，请刷新后检查。";
  } finally {
    saving.value = false;
  }
}
</script>
<template>
  <dialog
    ref="dialog"
    :class="{ remove: removing }"
    aria-labelledby="project-title"
    @cancel="saving && $event.preventDefault()"
  >
    <FolderPicker ref="picker" />
    <form @submit.prevent="submit">
      <div class="heading">
        <component
          :is="removing ? FolderMinus : draft.id ? PencilLine : FolderPlus"
          :size="21"
        />
        <h2 id="project-title">
          {{ removing ? "移除项目" : draft.id ? "编辑项目" : "添加本地项目" }}
        </h2>
        <button
          type="button"
          aria-label="关闭"
          :disabled="saving"
          @click="dialog?.close()"
        >
          <X :size="18" />
        </button>
      </div>
      <div class="body" ref="body">
        <div v-if="removing" class="question">
          确定从 DevHub 移除「{{
            draft.name
          }}」吗？<br />本地文件和正在运行的服务都会保留。
        </div>
        <template v-else>
          <div class="pick">
            项目图标<button
              type="button"
              v-for="(icon, key) in icons"
              :key="key"
              :title="key"
              :aria-pressed="draft.icon === key"
              @click="draft.icon = key"
            >
              <component :is="icon" :size="18" />
            </button>
          </div>
          <div class="pair">
            <label
              >项目名称<input
                v-model.trim="draft.name"
                maxlength="100"
                :placeholder="
                  draft.path.split('/').filter(Boolean).pop() ||
                  '默认使用文件夹名称'
                "
            /></label>
            <div class="folder-field">
              <label
                >项目目录 <b>*</b
                ><input
                  v-model.trim="draft.path"
                  required
                  placeholder="项目文件夹的绝对路径"
                  autocomplete="off"
              /></label>
              <button
                type="button"
                aria-label="选择项目目录"
                title="选择项目目录"
                @click="browse()"
              >
                <FolderOpen :size="17" />
              </button>
            </div>
            <label
              >技术栈<input
                v-model.trim="draft.stack"
                placeholder="Vue 3 + Go"
                maxlength="100"
            /></label>
            <label
              >标签<input
                v-model.trim="draft.tags"
                placeholder="多个标签用逗号分隔"
                maxlength="120"
            /></label>
          </div>
          <label
            >项目描述<input
              v-model.trim="draft.description"
              placeholder="简要介绍项目用途"
              maxlength="300"
          /></label>
          <div class="section-title">
            服务配置 <small>{{ draft.services.length }}</small
            ><button type="button" @click="addService">
              <Plus :size="15" />添加服务
            </button>
          </div>
          <div class="service" v-for="(s, i) in draft.services" :key="i">
            <div class="line">
              <Server :size="16" />服务 {{ String(i + 1).padStart(2, "0")
              }}<button
                v-if="draft.services.length > 1"
                type="button"
                class="delete"
                @click="draft.services.splice(i, 1)"
                :aria-label="'删除服务 ' + (i + 1)"
              >
                <Trash2 :size="15" />
              </button>
            </div>
            <div class="pair svc">
              <label
                >服务名称 <b>*</b
                ><input
                  required
                  v-model.trim="s.name"
                  placeholder="例如 前端"
                  maxlength="80"
              /></label>
              <div class="folder-field">
                <label
                  >工作目录<FieldHelp
                    text="启动命令所在的文件夹。留空使用项目根目录，子目录可填 frontend 等相对路径。" /><input
                    v-model.trim="s.directory"
                    aria-label="工作目录"
                    placeholder="项目根目录"
                    @blur="s.directory === '.' && (s.directory = '')"
                /></label>
                <button
                  type="button"
                  title="选择工作目录"
                  aria-label="选择工作目录"
                  @click="browse(s)"
                >
                  <FolderOpen :size="17" />
                </button>
              </div>
              <label
                >启动命令<input
                  v-model.trim="s.command"
                  placeholder="例如 npm run dev"
              /></label>
            </div>
            <div v-if="draft.path" class="preview">
              <LocationLine
                v-if="workPath(draft.path, s.directory)"
                label="完整路径"
                :text="workPath(draft.path, s.directory)"
              /><small v-else class="invalid"
                >项目目录请填绝对路径，工作目录请填项目内的相对路径。</small
              >
            </div>
            <div class="line ports">
              端口 <small v-if="!s.ports.length">可留空</small
              ><button
                type="button"
                @click="
                  s.ports.push({
                    number: '',
                    protocol: 'HTTP',
                    label: '',
                    path: '/',
                  })
                "
              >
                <Plus :size="14" />添加端口
              </button>
            </div>
            <div class="port-group" v-for="(t, j) in s.ports" :key="j">
              <div class="port-row">
                <label
                  >协议<select v-model="t.protocol" aria-label="协议">
                    <option v-for="proto in protocols" :key="proto">
                      {{ proto }}
                    </option>
                  </select></label
                >
                <label
                  >端口号 <b>*</b
                  ><input
                    v-model.number="t.number"
                    aria-label="端口号"
                    type="number"
                    required
                    min="1"
                    max="65535"
                    placeholder="8080"
                /></label>
                <label
                  >端口名称<input
                    v-model.trim="t.label"
                    aria-label="端口名称"
                    maxlength="60"
                    placeholder="例如 接口文档"
                /></label>
                <label v-if="t.protocol !== 'TCP'"
                  >访问路径<FieldHelp
                    text="访问地址中端口号后面的部分。首页填 /，打开接口文档可填 /docs。" /><input
                    aria-label="访问路径"
                    v-model.trim="t.path"
                    placeholder="/"
                    @blur="t.path ||= '/'"
                /></label>
                <button
                  class="delete"
                  type="button"
                  :aria-label="'删除端口 ' + (j + 1)"
                  @click="s.ports.splice(j, 1)"
                >
                  <X :size="16" />
                </button>
              </div>
              <div v-if="t.number !== ''" class="preview">
                <LocationLine
                  v-if="
                    Number.isInteger(t.number) &&
                    t.number >= 1 &&
                    t.number <= 65535
                  "
                  label="访问地址"
                  :text="portUrl(t)"
                  :link="['HTTP', 'HTTPS'].includes(t.protocol)"
                /><small v-else class="invalid"
                  >请输入 1 至 65535 的整数端口号</small
                >
              </div>
            </div>
          </div>
        </template>
      </div>
      <div v-if="error" role="alert">{{ error }}</div>
      <div class="buttons">
        <button type="button" :disabled="saving" @click="dialog?.close()">
          取消</button
        ><button class="primary" :disabled="saving">
          {{
            saving
              ? "处理中…"
              : removing
                ? "确认移除"
                : draft.id
                  ? "保存更改"
                  : "确认添加"
          }}
        </button>
      </div>
    </form>
  </dialog>
</template>
<style scoped>
dialog {
  color: #172329;
  width: min(810px, 95vw);
  max-width: 95vw;
  max-height: 94dvh;
  border: 0;
  border-radius: 18px;
  padding: 0;
  box-shadow: 0 24px 80px #08252433;
}
dialog::backdrop {
  background: #13282e66;
  backdrop-filter: blur(3px);
}
form {
  max-height: 93dvh;
  display: flex;
  flex-direction: column;
}
.body {
  overflow: auto;
  padding: 20px 26px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.heading,
.buttons,
.line,
.section-title,
.pick {
  display: flex;
  align-items: center;
  gap: 9px;
}
.heading,
.buttons {
  padding: 16px 26px;
  color: var(--green);
  border-bottom: 1px solid var(--border);
}
.buttons {
  justify-content: flex-end;
  border-top: 1px solid var(--border);
  border-bottom: none;
}
h2 {
  font-size: 19px;
  color: #172329;
}
.heading button,
.line button,
.section-title button {
  margin-left: auto;
  height: 32px;
  font-size: 13px;
  color: var(--green);
  padding: 0 10px;
  gap: 4px;
}
.heading button,
.delete,
.pick button {
  padding: 6px;
  height: auto;
  border: none;
  box-shadow: none;
  color: #657881;
  background: transparent;
}
.pick button[aria-pressed="true"] {
  color: var(--green);
  background: #d9f7ef;
}
.pick {
  flex-wrap: wrap;
}
.pair,
.port-row {
  display: grid;
  grid-template-columns: 1fr 1.45fr;
  gap: 14px;
}
.svc {
  grid-template-columns: 1fr 1.2fr 1.4fr;
}
.port-row {
  grid-template-columns: 98px 98px 1fr 1fr 28px;
  gap: 8px;
  align-items: center;
  margin-top: 8px;
}
.delete {
  grid-column: -2;
}
label,
.pick,
.line {
  font-size: 13px;
  font-weight: 500;
  color: #425363;
  min-width: 0;
}
small {
  font-weight: 400;
  color: #74828b;
}
input,
select {
  display: block;
  width: 100%;
  min-width: 0;
  padding: 10px;
  font: inherit;
  font-size: 14px;
  font-weight: 400;
  border: 1px solid #dce3e6;
  border-radius: 8px;
  background: white;
  color: #172329;
}
label select,
label input {
  margin-top: 7px;
}
input:focus,
select:focus {
  outline: 3px solid #00977517;
  border-color: var(--green);
}
.section-title {
  font-weight: 600;
  font-size: 16px;
  margin-top: 4px;
}
.section-title small {
  background: #edf2f4;
  padding: 1px 7px;
  border-radius: 10px;
}
.service {
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 16px;
  background: #f8fafb;
}
.service + .service {
  margin-top: -4px;
}
.line {
  height: 28px;
  margin-bottom: 12px;
  font-weight: 600;
  color: var(--green);
}
.ports {
  margin: 15px 0 0;
  color: #425363;
}
button:hover {
  filter: brightness(0.94);
  background-color: #edf5f4;
}
.primary:hover {
  background: var(--green);
}
.question {
  line-height: 1.9;
  overflow-wrap: anywhere;
}
.remove {
  width: 440px;
}
.remove .heading,
.delete:hover,
b,
[role="alert"] {
  color: #be3441;
}
.remove .primary {
  background: #be3441;
  border-color: #be3441;
}
.folder-field {
  min-width: 0;
  position: relative;
}
.folder-field input {
  padding-right: 40px;
}
.folder-field button {
  position: absolute;
  bottom: 4px;
  right: 4px;
  width: 32px;
  height: 32px;
  justify-content: center;
  padding: 0;
  border: none;
  box-shadow: none;
  color: var(--green);
}
.port-row {
  align-items: end;
  margin-top: 12px;
}
.port-row .delete {
  margin-bottom: 5px;
}
.preview {
  margin-top: 7px;
  min-width: 0;
}
.invalid {
  color: #be3441;
}
.port-group + .port-group {
  margin-top: 12px;
  border-top: 1px solid var(--border);
}
.ports {
  padding-top: 14px;
  height: 43px;
  border-top: 1px solid var(--border);
}
@media (max-width: 650px) {
  .heading,
  .buttons,
  .body {
    padding: 14px;
  }
  .pair {
    grid-template-columns: 1fr;
  }
  .svc {
    grid-template-columns: 1fr 1fr;
  }
  .svc label:last-child {
    grid-column: 1/-1;
  }
  .port-row {
    grid-template-columns: 1fr 1fr 30px;
  }
  .delete {
    grid-row: 1;
  }
  .service {
    padding: 12px;
  }
  .pick {
    gap: 5px;
  }
  .port-group + .port-group {
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }
}
</style>
