<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { PencilLine, Server, ArrowUpRight, Terminal } from "lucide-vue-next";
import LocationLine from "./LocationLine.vue";
import LocalActions from "./LocalActions.vue";
import DockerLogs from "./DockerLogs.vue";
import {
  type Project,
  tags,
  portUrl,
  workPath,
  type Action,
  managed,
  statusText,
  active,
} from "./project";
const props = defineProps<{
  project: Project;
  compact?: boolean;
  pending?: string;
  pendingIndex?: number;
  disabled?: boolean;
}>();
const emit = defineEmits<{
  edit: [];
  action: [action: Action, index: number];
  ended: [];
}>();
const focus = ref(
  Math.max(
    0,
    props.project.runtime.findIndex(
      (r) => r.state === "failed" || r.state === "running",
    ),
  ),
);
watch(
  () => props.project.services.length,
  (length) => {
    if (focus.value >= length) focus.value = 0;
  },
);
const current = computed(
  () => props.project.runtime[focus.value] ?? props.project.runtime[0],
);
function pendingFor(i: number) {
  return props.pendingIndex === -1 || props.pendingIndex === i
    ? props.pending || ""
    : "";
}
function control(action: Action, i: number) {
  focus.value = i;
  emit("action", action, i);
}
const services = computed(() => props.project.services);
const ports = computed(() => services.value.flatMap((s) => s.ports));
const listening = (n: number | "") => !!n && props.project.ports?.includes(n);
</script>
<template>
  <div class="summary" v-if="compact">
    <div v-for="(svc, i) in services.slice(0, 3)" :key="i" class="row">
      <Server :size="14" /><span class="name">{{ svc.name }}</span>
      <code
        v-for="port in svc.ports.slice(0, 2)"
        :key="port.number"
        :class="{
          live: project.runtime[i].container
            ? active(project, svc)
            : listening(port.number),
        }"
        >:{{ port.number }}</code
      >
      <small v-if="svc.ports.length > 2">+{{ svc.ports.length - 2 }}</small>
      <small
        v-if="!svc.ports.length || project.runtime[i].state === 'failed'"
        >{{ statusText(project.runtime[i]) }}</small
      >
    </div>
    <small v-if="services.length > 3"
      >另有 {{ services.length - 3 }} 个服务</small
    >
  </div>
  <div v-else class="full">
    <div class="about">
      <div>
        <strong>{{ project.stack || "本地项目" }}</strong
        ><span v-for="(tag, i) in tags(project)" :key="i" class="tag">{{
          tag
        }}</span>
        <p v-if="project.description">{{ project.description }}</p>
      </div>
      <button
        class="primary"
        :disabled="disabled || managed(project)"
        :title="managed(project) ? '请先停止本地服务再编辑' : '编辑项目'"
        @click="$emit('edit')"
      >
        <PencilLine :size="16" />编辑项目
      </button>
    </div>
    <LocationLine
      label="项目目录"
      :text="project.path"
      :project-id="project.id"
    />
    <div class="heading">
      <h2>服务与端口</h2>
      {{ services.length }} 个服务 · {{ ports.length }} 个端口
      <LocalActions
        v-if="services.length > 1"
        :items="project.runtime"
        :disabled="disabled"
        :pending="pendingIndex === -1 ? pending : ''"
        @action="emit('action', $event, -1)"
      />
    </div>
    <section v-for="(svc, i) in services" :key="i">
      <div class="row title">
        <Server :size="17" /><strong>{{ svc.name }}</strong>
        <span class="badge" :class="{ live: active(project, svc) }">{{
          statusText(project.runtime[i])
        }}</span>
        <small v-if="project.runtime[i].pid"
          >PID {{ project.runtime[i].pid }}</small
        >
        <small v-else-if="project.runtime[i].container">Docker</small>
        <LocalActions
          :items="[project.runtime[i]]"
          :disabled="disabled"
          :pending="pendingFor(i)"
          @action="control($event, i)"
        />
      </div>
      <div class="config">
        <LocationLine
          label="工作目录"
          :text="workPath(project.path, svc.directory)"
          :project-id="project.id"
          :directory="svc.directory"
        />
        <span
          ><Terminal :size="16" />{{ svc.command || "未设置启动命令" }}</span
        >
      </div>
      <div v-for="port in svc.ports" :key="port.number" class="endpoint">
        <span class="protocol">{{ port.protocol }}</span>
        <strong>{{ port.label || "服务端口" }}</strong>
        <a
          v-if="['HTTP', 'HTTPS'].includes(port.protocol)"
          :href="portUrl(port)"
          target="_blank"
          rel="noopener noreferrer"
          >{{ portUrl(port) }}<ArrowUpRight :size="15"
        /></a>
        <code v-else>{{
          port.protocol === "TCP" ? "127.0.0.1:" + port.number : portUrl(port)
        }}</code>
        <span
          class="indicator"
          :class="{
            live: project.runtime[i].container
              ? active(project, svc)
              : listening(port.number),
          }"
          ><i />{{
            project.runtime[i].container
              ? active(project, svc)
                ? "已映射"
                : "未启动"
              : !project.ports
                ? "未检测"
                : listening(port.number)
                  ? "监听中"
                  : "未检测到"
          }}</span
        >
      </div>
    </section>
    <div class="logs-tabs">
      <button
        v-for="(svc, i) in services"
        :key="i"
        :aria-pressed="focus === i"
        @click="focus = i"
      >
        <Terminal :size="14" />{{ svc.name }}
      </button>
    </div>
    <DockerLogs
      v-if="current"
      :key="
        [project.id, focus, current.run, current.state, pendingFor(focus)].join(
          '-',
        )
      "
      :id="current.container || ''"
      :local="!current.container"
      :url="
        current.container
          ? undefined
          : '/api/projects/' +
            project.id +
            '/services/' +
            focus +
            '/logs?run=' +
            current.run
      "
      :state="current.state"
      :action="pendingFor(focus)"
      @ended="emit('ended')"
    />
    <div class="hint">
      <template v-if="project.runtime.some((r) => r.state === 'external')"
        >外部启动的服务仅显示状态，DevHub 不接管其进程。<br
      /></template>
      <template v-if="managed(project)"
        >编辑或移除项目前，请先停止 DevHub 启动的本地服务。<br
      /></template>
      项目内检测到的 TCP 监听端口 ·
      {{ project.ports?.join("、") || (project.ports ? "暂无" : "未检测")
      }}<br />按进程工作目录和端口号匹配，刷新后更新。
    </div>
  </div>
</template>
<style scoped>
.summary {
  margin: 17px 0;
  display: grid;
  gap: 7px;
  font-size: 13px;
  min-width: 0;
}
.row,
.heading,
.config,
.config span,
.indicator,
a,
.about {
  display: flex;
  align-items: center;
  gap: 8px;
}
.row {
  min-width: 0;
  color: #536474;
}
.row svg,
.config svg {
  color: #82919e;
}
.name {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.row code,
.protocol,
.indicator,
.tag {
  background: #f1f4f7;
  border-radius: 6px;
  padding: 4px 7px;
  color: #627384;
  font-size: 12px;
}
.live {
  background: #e3f8ee !important;
  color: #008458 !important;
}
.live i {
  background: #0bb779;
}
small {
  font-size: 12px;
  color: #81909d;
}
.full {
  overflow-wrap: anywhere;
}
.about {
  margin: 22px 0;
  justify-content: space-between;
  flex-wrap: wrap;
  color: #51616e;
}
.about p {
  margin: 9px 0 0;
  line-height: 1.6;
}
.tag {
  margin-left: 8px;
  display: inline-block;
}
.about button:hover {
  color: white;
  background: #00775b;
}
.heading {
  margin-top: 18px;
  border-top: 1px solid var(--border);
  padding: 24px 0 16px;
  gap: 14px;
  color: #758492;
  font-size: 13px;
}
h2 {
  color: #192e35;
}
section:not(.console) {
  border: 1px solid var(--border);
  border-radius: 13px;
  margin-bottom: 14px;
  overflow: hidden;
}
.title {
  padding: 17px 20px 0;
  background: #f7fafb;
  color: #162e35;
  font-size: 16px;
}
.title svg,
a {
  color: var(--green);
}
.title small {
  white-space: nowrap;
}
.config {
  background: #f7fafb;
  padding: 12px 20px 16px;
  color: #526371;
  gap: 6px;
  flex-direction: column;
  align-items: flex-start;
  flex-wrap: wrap;
  font-size: 13px;
}
.endpoint {
  display: grid;
  grid-template-columns: 58px minmax(95px, 1fr) 2.5fr auto;
  align-items: center;
  gap: 14px;
  border-top: 1px solid #edf0f3;
  padding: 13px 20px;
  font-size: 13px;
}
.protocol {
  text-align: center;
  font-weight: 600;
}
a {
  text-decoration: none;
  width: fit-content;
}
a:hover {
  text-decoration: underline;
}
.hint {
  line-height: 1.8;
  color: #71808b;
  font-size: 13px;
  margin: 18px 0;
}
@media (min-width: 900px) {
  .compact .summary {
    margin: 4px 0;
  }
}
@media (max-width: 680px) {
  .endpoint {
    grid-template-columns: 52px 1fr auto;
    padding: 12px;
    gap: 8px;
  }
  .endpoint a,
  .endpoint code {
    grid-column: 1/-1;
    grid-row: 2;
  }
  .title,
  .config {
    padding-left: 12px;
    padding-right: 12px;
  }
  .heading {
    gap: 8px;
  }
  .heading h2 {
    font-size: 16px;
  }
}

.title,
.heading,
.logs-tabs {
  flex-wrap: wrap;
}
.title .local-actions,
.heading .local-actions {
  margin-left: auto;
}
.badge {
  background: #e9eef2;
  color: #617382;
  font-size: 12px;
  border-radius: 14px;
  padding: 4px 9px;
  white-space: nowrap;
}
.logs-tabs {
  display: flex;
  gap: 7px;
  margin-top: 24px;
}
.logs-tabs button {
  height: 33px;
  font-size: 13px;
  padding: 0 10px;
  max-width: 100%;
  overflow-wrap: anywhere;
}
.logs-tabs button[aria-pressed="true"] {
  background: #def6ef;
  border-color: #b1e5d6;
  color: #007857;
}
.console {
  margin-top: 10px;
}
@media (max-width: 650px) {
  .title .local-actions,
  .heading .local-actions {
    margin: 4px 0;
    width: 100%;
  }
}
</style>
