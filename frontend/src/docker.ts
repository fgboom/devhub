import type { Action } from "./project";

export interface Container {
  id: string;
  name: string;
  image: string;
  network: string;
  ports: string[];
  state: string;
  startedAt: string;
  compose: string;
  composeService?: string;
}

export const eligible: Record<Action, string[]> = {
  start: ["exited", "created"],
  stop: ["running", "restarting", "paused"],
  restart: ["running", "restarting"],
};

export function composeGroups(containers: Container[]) {
  const groups = new Map<string, Container[]>();
  for (const c of containers) {
    if (!c.compose) continue;
    if (!groups.has(c.compose)) groups.set(c.compose, []);
    groups.get(c.compose)!.push(c);
  }
  return Array.from(groups, ([name, members]) => {
    const running = members.filter((c) => c.state === "running").length;
    const online = members.some((c) => eligible.stop.includes(c.state));
    const status =
      running === members.length
        ? "运行中"
        : running
          ? "部分运行"
          : members.some((c) => c.state === "dead")
            ? "异常"
            : members.some((c) => c.state === "restarting")
              ? "重启中"
              : online
                ? "已暂停"
                : "已停止";
    return {
      key: "compose-" + name,
      name,
      members,
      compose: name,
      kind: 2,
      project: undefined,
      fields: [],
      state: "",
      startedAt: "",
      icon: "box",
      color: "violet",
      status,
      online,
      subtitle: "Docker Compose · " + members.length + " 个容器",
      meta: members.map((c) => c.name).join(" · "),
      detail: members
        .map((c) => [c.composeService, c.image, ...c.ports].join(" "))
        .join(" "),
      extra: "",
      running,
    };
  });
}
