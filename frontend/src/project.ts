import {
  Terminal,
  Layers,
  Globe,
  Database,
  Boxes,
  CodeXml,
} from "lucide-vue-next";
export const icons = {
  终端: Terminal,
  应用: Layers,
  网站: Globe,
  数据: Database,
  模块: Boxes,
  代码: CodeXml,
};
export const protocols = ["HTTP", "HTTPS", "TCP", "WS", "WSS"];
export type Port = {
  number: number | "";
  protocol: string;
  label: string;
  path: string;
};
export type Service = {
  name: string;
  directory: string;
  command: string;
  ports: Port[];
};
export type Project = {
  runtime: Runtime[];
  id: number;
  name: string;
  path: string;
  stack: string;
  description: string;
  tags: string;
  icon: keyof typeof icons;
  services: Service[];
  ports: number[] | null;
};
export function service(name: string): Service {
  return { name, directory: ".", command: "", ports: [] };
}
export function blank(): Project {
  return {
    id: 0,
    runtime: [],
    name: "",
    path: "",
    stack: "",
    description: "",
    tags: "",
    icon: "终端",
    services: [service("默认服务")],
    ports: null,
  };
}
export function active(p: Project, s: Service) {
  return ["running", "external", "paused", "restarting"].includes(
    p.runtime[p.services.indexOf(s)]?.state,
  );
}
export function portUrl(t: Port) {
  if (t.protocol === "TCP") return "127.0.0.1:" + t.number;
  return (
    t.protocol.toLowerCase() +
    "://127.0.0.1:" +
    t.number +
    "/" +
    t.path.replace(/^\/+/, "")
  );
}
export function tags(p: Project) {
  return p.tags.split(/[,，\s]+/).filter(Boolean);
}

export function workPath(root: string, directory: string) {
  if (!root.startsWith("/") || directory.startsWith("/")) return "";
  const parts: string[] = [];
  for (const part of directory.split("/")) {
    if (!part || part === ".") continue;
    if (part === "..") {
      if (!parts.length) return "";
      parts.pop();
    } else parts.push(part);
  }
  return [root.replace(/\/+$/, ""), ...parts].join("/");
}
export async function folderRequest(url: string, data: object) {
  const response = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-DevHub": "1" },
    body: JSON.stringify(data),
    signal: AbortSignal.timeout(10000),
  });
  if (!response.ok)
    throw new Error((await response.json()).error || "目录操作失败");
  return response;
}

export type Runtime = {
  state: string;
  pid?: number;
  run?: string;
  container?: string;
};
export type Action = "start" | "stop" | "restart";
export function allowed(r: Runtime, action: Action) {
  if (action === "start")
    return ["created", "exited", "failed"].includes(r.state);
  return (
    r.state === "running" ||
    r.state === "restarting" ||
    (action === "stop" && r.state === "paused")
  );
}
export function managed(p: Project) {
  return p.runtime.some((r) => r.pid);
}
export function statusText(r: Runtime) {
  return (
    (
      {
        external: "外部运行",
        running: "运行中",
        failed: "已退出",
        exited: "未启动",
        created: "未启动",
        paused: "已暂停",
        restarting: "重启中",
        unavailable: "未关联容器",
        unconfigured: "未配置命令",
      } as Record<string, string>
    )[r.state] || r.state
  );
}
