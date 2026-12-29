<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, nextTick } from "vue";
import ProjectDialog from "./ProjectDialog.vue";
import { Plus, FolderPlus } from "lucide-vue-next";
import Icon from "./Icon.vue";
import ActionFeedback from "./ActionFeedback.vue";
import DockerActions from "./DockerActions.vue";
import DockerLogs from "./DockerLogs.vue";
import Cluster from "./Cluster.vue";
import LocalActions from "./LocalActions.vue";
import {
  type Project,
  icons,
  active,
  allowed,
  managed,
  type Action,
} from "./project";
import ProjectServices from "./ProjectServices.vue";
import { PencilLine } from "lucide-vue-next";
import { composeGroups, eligible, type Container } from "./docker";
interface Snapshot {
  projects: Project[];
  containers: Container[];
  warnings: string[];

  scannedAt: string;
  dockerAvailable: boolean;
  localAvailable: boolean;
}
const data = ref<Snapshot>();
const busy = ref(false),
  error = ref(""),
  query = ref(""),
  filter = ref(0),
  list = ref(false);
const projectDialog = ref<InstanceType<typeof ProjectDialog>>();
async function projectChanged(name: string, mode: string) {
  const removed = mode === "remove";
  if (removed) location.hash = "/" + categoryRow.value.id;
  else {
    filter.value = 0;
    query.value = "";
  }
  feedback.value?.notify(
    "success",
    removed ? "已移除项目" : mode === "edit" ? "修改已保存" : "添加成功",
    name,
  );
  await refresh();
}
const pending = ref({ id: "", action: "" });
const feedback = ref<InstanceType<typeof ActionFeedback>>();
const serviceIndex = ref(-1);
async function localControl(p: Project, action: Action, index = -1) {
  if (pending.value.action || busy.value) return;
  const targets = p.runtime
    .map((r, i) => ({ r, i }))
    .filter(({ r, i }) => (index === -1 || i === index) && allowed(r, action));
  if (!targets.length) return;
  const verb = { start: "启动", stop: "停止", restart: "重启" }[action];
  const title =
    p.name + " · " + targets.map(({ i }) => p.services[i].name).join("、");
  if (
    action !== "start" &&
    !(await feedback.value?.confirmAction(title, action === "restart", "服务"))
  )
    return;
  serviceIndex.value = index;
  pending.value = { id: String(p.id), action };
  feedback.value?.notify("busy", "正在" + verb + "服务", title);
  const issues: string[] = [];
  for (const { r, i } of targets) {
    const url = r.container
      ? "/api/containers/" + r.container
      : "/api/projects/" + p.id + "/services/" + i;
    try {
      const response = await fetch(url + "/" + action, {
        method: "POST",
        headers: { "X-DevHub": "1" },
        signal: AbortSignal.timeout(65000),
      });
      if (!response.ok)
        issues.push(
          p.services[i].name +
            " · " +
            ((await response.json()).error || "操作失败"),
        );
    } catch {
      issues.push(p.services[i].name + " · 请求未完成");
    }
  }
  await refresh();
  pending.value = { id: "", action: "" };
  serviceIndex.value = -1;
  const current = data.value?.projects.find((item) => item.id === p.id);
  if (error.value || !current) issues.push("请刷新确认状态");
  else
    for (const { i, r } of targets) {
      const now = current.runtime[i];
      if (
        !now ||
        (action === "stop"
          ? allowed(now, "stop")
          : now.state !== "running" ||
            (action === "restart" && now.run === r.run))
      ) {
        if (!issues.some((x) => x.startsWith(p.services[i].name + " · ")))
          issues.push(p.services[i].name + " · 请查看状态和日志");
      }
    }
  if (issues.length)
    feedback.value?.notify(
      "failure",
      verb + (targets.length === 1 ? "失败" : "未全部完成"),
      issues.join("；"),
    );
  else feedback.value?.notify("success", verb + "成功", title);
}
const acting = ref<string[]>([]);
async function control(id: string, action: Action) {
  const row = allRows.value.find((r) => r.key === id);
  if (!row || pending.value.action || busy.value) return;
  const targets = row.members.filter((c) => eligible[action].includes(c.state));
  if (!targets.length) return;
  const verb = { start: "启动", stop: "停止", restart: "重启" }[action];
  const title = targets.map((c) => c.name).join("、");
  if (
    action !== "start" &&
    !(await feedback.value?.confirmAction(title, action === "restart"))
  )
    return;
  pending.value = { id, action };
  acting.value = targets.map((c) => c.id);
  feedback.value?.notify("busy", "正在" + verb + "容器", title);
  const issues = new Map<string, string>();
  for (const c of targets) {
    try {
      const res = await fetch("/api/containers/" + c.id + "/" + action, {
        method: "POST",
        headers: { "X-DevHub": "1" },
        signal: AbortSignal.timeout(65000),
      });
      if (!res.ok) issues.set(c.name, (await res.json()).error || "操作失败");
    } catch {
      issues.set(c.name, "请求未完成，请刷新确认状态");
    }
  }
  await refresh();
  acting.value = [];
  pending.value = { id: "", action: "" };
  for (const c of targets) {
    if (issues.has(c.name)) continue;
    const now = data.value?.containers.find((item) => item.id === c.id);
    if (error.value || !now) issues.set(c.name, "请刷新确认状态");
    else if (
      action === "stop"
        ? now.state !== "exited"
        : now.state !== "running" ||
          (action === "restart" && now.startedAt === c.startedAt)
    )
      issues.set(c.name, "状态未达预期，请查看日志");
  }
  if (issues.size)
    feedback.value?.notify(
      "failure",
      verb + (issues.size === targets.length ? "失败" : "未全部完成"),
      Array.from(issues, ([name, msg]) => name + " · " + msg).join("；"),
    );
  else feedback.value?.notify("success", verb + "成功", title);
}
async function refresh() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const response = await fetch("/api/discovery", {
      signal: AbortSignal.timeout(10000),
    });
    if (!response.ok) throw new Error();
    const result: Snapshot = await response.json();
    if (!Array.isArray(result.projects) || !Array.isArray(result.containers))
      throw new Error();
    data.value = result;
  } catch {
    error.value =
      "刷新失败，请检查后端服务后重试。" +
      (data.value ? "当前显示上次刷新结果。" : "");
  } finally {
    busy.value = false;
  }
}
onMounted(refresh);
let interval: number;
onMounted(() => {
  interval = window.setInterval(async () => {
    if (
      document.hidden ||
      busy.value ||
      pending.value.action ||
      !data.value?.projects.some(managed)
    )
      return;
    const previous = data.value;
    try {
      const res = await fetch("/api/discovery", {
        signal: AbortSignal.timeout(4000),
      });
      if (!res.ok) return;
      const result = await res.json();
      if (previous === data.value && !busy.value && !pending.value.action)
        data.value = result;
    } catch {}
  }, 4000);
});
onUnmounted(() => clearInterval(interval));
const states: Record<string, string> = {
  running: "运行中",
  exited: "已停止",
  paused: "已暂停",
  created: "已创建",
  restarting: "重启中",
  dead: "异常",
  removing: "移除中",
};
const looks: Record<string, string[]> = {
  Vue: ["terminal", "teal"],
  React: ["messages-square", "blue"],
  Rust: ["leaf", "green"],
  HTML: ["panels-top-left", "pink"],
  Compose: ["box", "violet"],
};
// Keep saved Compose projects accessible for batch actions and old detail links.
function fullyLinked(p: Project) {
  return (
    p.runtime.length > 0 &&
    p.runtime.length === p.services.length &&
    p.runtime.every((r) => !!r.container)
  );
}
const allRows = computed(() => {
  const projects = (data.value?.projects ?? []).map((p) => {
    const [icon, color] = looks[p.stack] ?? ["terminal", "teal"];
    const ports = p.services.flatMap((s) => s.ports);
    const count = p.services.filter((s) => active(p, s)).length;
    const partial = count > 0 && count < p.services.length;
    return {
      project: p,
      members: [] as Container[],
      running: 0,
      compose: "",
      key: String(p.id),
      state: "",
      startedAt: "",
      kind: 1,
      name: p.name,
      subtitle: p.stack || p.description || "本地项目",
      icon,
      color,
      status:
        !p.ports && !count
          ? "未检测"
          : partial
            ? "部分运行"
            : count || p.ports?.length
              ? "已启动"
              : "未启动",
      meta: p.services.length + " 个服务 · " + ports.length + " 个端口",
      detail: [
        p.tags,
        p.description,
        ...p.services.map((s) => s.name),
        ...ports.map((t) => t.label + " " + t.number),
        ...(p.ports ?? []),
      ].join(" "),
      extra: "",
      online: count ? true : p.ports ? p.ports.length > 0 : null,
      fields: [],
    };
  });
  const containers = (data.value?.containers ?? []).map((c) => ({
    project: undefined,
    compose: c.compose,
    members: [c],
    running: 0,
    key: c.id,
    state: c.state,
    startedAt: c.startedAt,
    kind: 2,
    name: c.name,
    subtitle: c.image,
    icon: "container",
    color: c.state === "running" ? "teal" : "blue",
    status: states[c.state] ?? c.state,
    online: ["running", "paused", "restarting"].includes(c.state),
    fields: [
      ["容器 ID", c.id],
      ["镜像", c.image],
      ["网络模式", c.network],
      ["所属 Compose 项目", c.compose || "无"],
      [
        "端口映射",
        c.ports.join("、") ||
          (c.network === "host" ? "使用主机网络" : "无映射端口"),
      ],
    ],
    meta:
      c.ports.join(" · ") || (c.network === "host" ? "主机网络" : "无映射端口"),
    detail: c.compose ? "Compose · " + c.compose : "网络 · " + c.network,
    extra: c.id.slice(0, 12),
  }));
  return [
    ...projects,
    ...composeGroups(data.value?.containers ?? []),
    ...containers,
  ];
});
const rows = computed(() =>
  allRows.value.filter((row) =>
    row.project
      ? !fullyLinked(row.project)
      : !row.compose || row.key.startsWith("compose-"),
  ),
);
const localCount = computed(
  () => rows.value.filter((row) => row.project).length,
);
const categories = [
  { id: "all", title: "项目概览", icon: "layout-dashboard" },
  { id: "local", title: "本地项目", icon: "monitor" },
  { id: "docker", title: "Docker", icon: "container" },
];
const hash = ref(location.hash);
const parts = computed(() => hash.value.split("/"));
const category = computed(() =>
  Math.max(
    0,
    categories.findIndex((c) => c.id === parts.value[1]),
  ),
);
const categoryRow = computed(() => categories[category.value]);
const detailId = computed(() => parts.value[2]);
// Old bookmarks for a member or a registered Compose project open the group.
const selected = computed(() => {
  const row = allRows.value.find(
    (p) => encodeURIComponent(p.key) === detailId.value,
  );
  if (!row || row.key.startsWith("compose-")) return row;
  const ids =
    row.project && fullyLinked(row.project)
      ? row.project.runtime.map((r) => r.container)
      : row.compose
        ? [row.key]
        : [];
  if (!ids.length) return row;
  return (
    allRows.value.find(
      (item) =>
        item.key.startsWith("compose-") &&
        ids.every((id) => item.members.some((c) => c.id === id)),
    ) ?? row
  );
});
const group = computed(() =>
  selected.value?.key.startsWith("compose-") ? selected.value : undefined,
);
const expanded = ref("");
const logId = ref("");
const logTarget = computed(() => {
  const members = selected.value?.members;
  return (
    members?.find((c) => c.id === logId.value) ??
    members?.find((c) => c.state === "running") ??
    members?.[0]
  );
});
const logAction = computed(() =>
  logTarget.value && acting.value.includes(logTarget.value.id)
    ? pending.value.action
    : "",
);
function navigate() {
  logId.value = "";
  expanded.value = "";
  const previous = detailId.value;
  const oldCategory = category.value;
  hash.value = location.hash;
  if (category.value !== oldCategory) {
    filter.value = 0;
    query.value = "";
  }
  nextTick(() => {
    if (previous && !detailId.value && oldCategory === category.value) {
      const card = document.getElementById(previous);
      if (card) {
        card.focus({ preventScroll: true });
        card.scrollIntoView({ block: "nearest" });
        return;
      }
    }
    window.scrollTo(0, 0);
  });
}
onMounted(() => window.addEventListener("hashchange", navigate));
onUnmounted(() => window.removeEventListener("hashchange", navigate));
function select(i: number) {
  filter.value = 0;
  query.value = "";
  location.hash = "/" + categories[i].id;
}
const scoped = computed(() =>
  rows.value.filter(
    (p) =>
      (!category.value || p.kind === category.value) &&
      [p.name, p.subtitle, p.detail, p.meta, p.extra]
        .join(" ")
        .toLowerCase()
        .includes(query.value.trim().toLowerCase()),
  ),
);
const groups = computed(() => [
  scoped.value,
  scoped.value.filter((p) => p.online === true),
  scoped.value.filter((p) => p.online === false),
]);
const tabs = computed(() =>
  ["全部", "已启动", "未启动"].map((name, i) => [name, groups.value[i].length]),
);
const filtered = computed(() => groups.value[filter.value]);
const stats = computed(() => [
  ["box", "本地项目", data.value?.localAvailable ? localCount.value : "—"],
  [
    "container",
    "Docker 容器",
    data.value?.dockerAvailable ? data.value.containers.length : "—",
  ],
  [
    "circle-play",
    "运行中容器",
    data.value?.dockerAvailable
      ? data.value.containers.filter((c) => c.state === "running").length
      : "—",
  ],
]);
</script>
<template>
  <header>
    <div class="wrap bar">
      <div class="brand">
        <svg viewBox="0 0 36 36" width="35" fill="none">
          <path fill="#0eaa83" d="M18 1 34 10 18 19 2 10Z" />
          <path fill="#08795e" d="M2 14 16 22V35L2 27Z" />
          <path fill="#10bc91" d="M34 14 20 22V35L34 27Z" /></svg
        >DevHub
      </div>
      <nav aria-label="项目分类">
        <button
          v-for="(c, i) in categories"
          :key="c.id"
          :class="{ active: category === i }"
          @click="select(i)"
        >
          <Icon :name="c.icon" />{{ c.title }}
        </button>
      </nav>
      <div class="user">
        <span v-if="data"
          >上次刷新
          {{
            new Date(data.scannedAt).toLocaleTimeString("zh-CN", {
              hour12: false,
            })
          }}</span
        >
      </div>
    </div>
  </header>
  <main class="wrap">
    <ActionFeedback ref="feedback" /><ProjectDialog
      ref="projectDialog"
      @changed="projectChanged"
    />
    <template v-if="detailId">
      <a class="back" :href="'#/' + categoryRow.id"
        ><Icon name="chevron-down" />返回{{ categoryRow.title }}</a
      >
      <p v-if="error" role="alert">{{ error }}</p>
      <section class="detail" v-if="selected">
        <div class="head">
          <div class="appicon" :class="selected.color">
            <component
              v-if="selected.project"
              :is="icons[selected.project.icon] || icons.终端"
            /><Icon v-else :name="selected.icon" />
          </div>
          <div class="identity">
            <div class="kind">
              {{
                selected.project
                  ? fullyLinked(selected.project)
                    ? "Docker Compose 项目"
                    : "本地项目"
                  : group
                    ? "Docker Compose 项目"
                    : "Docker 容器"
              }}
            </div>
            <h1>{{ selected.name }}</h1>
          </div>
          <span class="status" :class="{ on: selected.online }"
            ><i />{{ selected.status }}</span
          >
        </div>
        <ProjectServices
          v-if="selected.project"
          :project="selected.project"
          :key="selected.key"
          :pending="pending.id === selected.key ? pending.action : ''"
          :pending-index="serviceIndex"
          :disabled="busy || !!pending.action"
          @action="(action, i) => localControl(selected!.project!, action, i)"
          @ended="!pending.action && refresh()"
          @edit="projectDialog?.open(selected?.project)"
        />
        <dl v-else-if="!group">
          <div v-for="[label, value] in selected.fields" :key="label">
            <dt>{{ label }}</dt>
            <dd>
              {{ value }}
            </dd>
          </div>
        </dl>
        <div class="control-row">
          <button
            v-if="selected.kind === 1"
            class="remove-project"
            :disabled="
              busy ||
              !!pending.action ||
              !!(selected.project && managed(selected.project))
            "
            @click="projectDialog?.open(selected.project, true)"
          >
            移除项目
          </button>

          <DockerActions
            v-if="selected.kind === 2"
            :batch="!!group"
            :states="selected.members.map((c) => c.state)"
            :pending="pending.id === selected.key ? pending.action : ''"
            :disabled="busy || !!pending.action"
            @action="control(selected!.key, $event)"
          />
          <button :disabled="busy || !!pending.action" @click="refresh">
            <Icon name="refresh-cw" />{{ busy ? "正在更新…" : "刷新状态" }}
          </button>
        </div>
        <section v-if="group" class="members">
          <strong
            >容器列表
            <span class="running-count"
              >{{ group.running }} / {{ group.members.length }} 运行中</span
            ></strong
          >
          <div class="member" v-for="c in group.members" :key="c.id">
            <div class="identity">
              <button
                class="toggle-info"
                :aria-expanded="expanded === c.id"
                :aria-controls="'info-' + c.id"
                :aria-label="
                  (expanded === c.id ? '收起' : '展开') + c.name + '详情'
                "
                @click="expanded = expanded === c.id ? '' : c.id"
              >
                <Icon name="chevron-down" />
              </button>
              <strong>{{ c.name }}</strong>
            </div>
            <span class="mapping">{{
              c.ports.join(" · ") ||
              (c.network === "host" ? "主机网络" : "无映射端口")
            }}</span>
            <span class="status" :class="{ on: c.state === 'running' }"
              ><i />{{ states[c.state] ?? c.state }}</span
            >
            <DockerActions
              :states="[c.state]"
              :pending="acting.includes(c.id) ? pending.action : ''"
              :disabled="busy || !!pending.action"
              @action="control(c.id, $event)"
            />

            <dl v-show="expanded === c.id" :id="'info-' + c.id">
              <div>
                <dt>镜像</dt>
                <dd>{{ c.image }}</dd>
              </div>
              <div>
                <dt>服务名</dt>
                <dd>{{ c.composeService || c.name }}</dd>
              </div>
              <div>
                <dt>网络模式</dt>
                <dd>{{ c.network }}</dd>
              </div>
              <div>
                <dt>容器 ID</dt>
                <dd>{{ c.id }}</dd>
              </div>
            </dl>
          </div>
        </section>
        <div class="log-select" v-if="group">
          <strong>容器日志</strong
          ><button
            v-for="c in group.members"
            :key="c.id"
            :aria-pressed="logTarget?.id === c.id"
            @click="logId = c.id"
          >
            {{ c.name }}
          </button>
        </div>
        <DockerLogs
          v-if="logTarget"
          :key="
            logTarget.id + logTarget.state + logTarget.startedAt + logAction
          "
          :id="logTarget.id"
          :state="logTarget.state"
          :action="logAction"
          @ended="!pending.action && refresh()"
        />
      </section>
      <p v-else class="empty">
        {{
          busy
            ? "正在加载…"
            : data?.warnings.join(" ") || "未找到该项目或容器，请返回列表刷新。"
        }}
      </p>
    </template>
    <template v-else>
      <div class="titlebar">
        <h1>{{ categoryRow.title }}</h1>
        <div class="project-tools">
          <button
            :class="{ primary: category === 2 }"
            :disabled="busy || !!pending.action"
            @click="refresh"
            aria-label="刷新状态"
          >
            <Icon name="refresh-cw" /><span>{{
              busy ? "刷新中…" : "刷新"
            }}</span>
          </button>
          <button
            v-if="category !== 2"
            class="primary"
            :disabled="busy || !!pending.action"
            @click="projectDialog?.open()"
          >
            <Plus :size="17" />添加项目
          </button>
        </div>
      </div>
      <section class="banner">
        <Cluster />
        <div class="stat" v-for="[icon, label, count] in stats" :key="label">
          <span><Icon :name="String(icon)" />{{ label }}</span
          ><strong>{{ count }}</strong>
        </div>
      </section>
      <p
        v-for="msg in [error, ...(data?.warnings ?? [])].filter(Boolean)"
        :key="msg"
        role="alert"
      >
        {{ msg }}
      </p>
      <div class="toolbar">
        <div class="tabs">
          <button
            v-for="([title, count], index) in tabs"
            :key="title"
            :aria-pressed="filter === index"
            @click="filter = index"
          >
            {{ title }} <b>{{ count }}</b>
          </button>
        </div>
        <div class="tools">
          <label class="search"
            ><Icon name="search" /><input
              v-model="query"
              type="search"
              placeholder="搜索项目、镜像或端口"
              aria-label="搜索"
          /></label>
          <div class="views">
            <button
              aria-label="网格视图"
              :aria-pressed="!list"
              @click="list = false"
            >
              <Icon name="layout-grid" /></button
            ><button
              aria-label="列表视图"
              :aria-pressed="list"
              @click="list = true"
            >
              <Icon name="list" />
            </button>
          </div>
        </div>
      </div>
      <section class="grid" :class="{ compact: list }" :aria-busy="busy">
        <article class="card" v-for="p in filtered" :key="p.key">
          <a
            class="card-link"
            :id="encodeURIComponent(p.key)"
            :href="'#/' + categoryRow.id + '/' + encodeURIComponent(p.key)"
            :aria-label="'查看' + p.name + '详情'"
          >
          </a>
          <div class="head">
            <div class="appicon" :class="p.color">
              <component
                v-if="p.project"
                :is="icons[p.project.icon] || icons.终端"
              /><Icon v-else :name="p.icon" />
            </div>
            <div class="identity">
              <h2 :title="p.name">{{ p.name }}</h2>
              <div class="stack" :title="p.subtitle">{{ p.subtitle }}</div>
            </div>
            <span
              class="status"
              :class="{ on: p.online, found: p.online === null }"
              ><i />{{ p.status }}</span
            >
          </div>
          <ProjectServices v-if="p.project" :project="p.project" compact />
          <div v-else class="meta">
            <template v-if="p.compose"
              ><span class="compose-tag"
                >{{ p.running }} / {{ p.members.length }} 运行中</span
              ><em /><span class="member-names" :title="p.meta">{{
                p.meta
              }}</span></template
            >
            <template v-else
              ><span><Icon name="container" />独立容器</span><em /><span
                :title="p.meta"
                ><Icon name="cable" />{{ p.meta }}</span
              ></template
            >
          </div>
          <div class="bottom" v-if="p.kind === 2">
            <DockerActions
              :states="p.members.map((c) => c.state)"
              :pending="pending.id === p.key ? pending.action : ''"
              :disabled="busy || !!pending.action"
              @action="control(p.key, $event)"
            /><Icon name="arrow-up-right" />
          </div>
          <div class="bottom" v-else>
            <LocalActions
              v-if="p.project"
              :items="p.project.runtime"
              :disabled="busy || !!pending.action"
              :pending="pending.id === p.key ? pending.action : ''"
              @action="localControl(p.project!, $event)"
            />
            <button
              class="edit-local"
              :title="
                p.project && managed(p.project)
                  ? '请先停止服务再编辑'
                  : '编辑项目'
              "
              @click="projectDialog?.open(p.project)"
              :disabled="
                busy || !!pending.action || !!(p.project && managed(p.project))
              "
            >
              <PencilLine :size="14" />编辑</button
            ><Icon name="arrow-up-right" />
          </div>
        </article>
      </section>
      <div
        v-if="
          category === 1 &&
          data?.localAvailable &&
          !localCount &&
          !busy &&
          !error
        "
        class="project-empty"
      >
        <FolderPlus :size="32" />
        <h2>还没有本地项目</h2>
        <span>点击「添加项目」，登记已有的项目目录。</span>
      </div>
      <p v-else-if="!filtered.length" class="empty">
        {{
          busy
            ? "正在刷新…"
            : query || filter
              ? "没有匹配的结果"
              : error || data?.warnings.length
                ? "暂无可显示的数据"
                : "未发现项目或容器"
        }}
      </p>
    </template>
  </main>
</template>
