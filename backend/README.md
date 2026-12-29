# DevHub 后端

在本目录运行 `go run .`，服务只监听本机的 `127.0.0.1:9000`。按 Ctrl+C 停止。

- 用 `curl http://127.0.0.1:9000/api/health` 检查 Gin 和 SQLite，正常返回 HTTP 200，数据库不可用时返回 HTTP 503。
- SQLite 文件为当前工作目录下的 `devhub.db`，首次启动自动创建。运行期间可能生成 `devhub.db-wal`、`devhub.db-shm` 辅助文件。
- 用 `go test ./...` 运行测试。测试使用独立临时数据库。

## 本地项目

从概览或本地项目页手动添加，填写已有目录的绝对路径，名称默认使用目录名，技术栈可选。POST /api/projects 新建，POST /api/projects/:id 完整更新。字段包括 path、name、stack、icon、description、tags 和 services。每个服务包含 name、directory（项目内相对路径）、command（前台启动命令）和 ports。每个端口包含 number、protocol、label 和 path。项目内的端口号不可重复。POST /api/projects/:id/remove 只移除 SQLite 记录。两者均需同源和请求头 `X-DevHub: 1`。

GET /api/discovery 从 SQLite 读取项目，不遍历文件夹。Linux 下使用 ss 和 /proc 关联已登记目录的 TCP 监听进程。本地进程状态和端口监听分别展示。外部进程仅标记状态，不接管和读取日志。

Docker 使用本机 Docker CLI 和 /var/run/docker.sock，仅查询容器清单、配置和状态。停止的容器显示配置的端口，主机网络不推断端口。Docker 不可用时仍返回本地项目及提示。仅限本机访问，无登录。

## 本地服务操作与日志

项目卡片按配置顺序对可操作的服务逐个执行，详情可选择单个服务。POST /api/projects/:id/services/:index/start、/stop、/restart 使用从零开始的服务序号和请求头 `X-DevHub: 1`。启动使用后端用户权限，在已保存的工作目录通过 /bin/sh 执行命令，只填写可信的前台命令。命令启动成功仅表示进程仍在运行，端口就绪情况请看详情。

DevHub 管理本次后端会话启动的进程组。停止时先发送 SIGTERM，超时后强制结束。正常关闭后端会清理受管进程。编辑和移除项目前需要先停止受管进程。已存在的单服务 docker compose up -d 配置按项目目录和服务名关联容器，操作走 Docker 接口。

GET /api/projects/:id/services/:index/logs?run=运行标识 输出 SSE。仅在内存中保留本次标准输出和错误输出的最近 500 行。手动停止或重启会清空旧日志，意外退出可查看最后的输出。

## Docker 操作与日志

仅对本机 Docker 套接字上的容器提供操作。使用完整 64 位容器 ID。请从本机 Vite 页面同源调用，不要把开发服务器或 API 共享到网络。

- POST /api/containers/:id/start、/stop、/restart 需要请求头 `X-DevHub: 1`。同一容器同时只接受一项操作。停止和重启由页面弹窗确认。
- GET /api/containers/:id/logs 以 SSE 输出 Docker 日志，仅跟随当前运行周期，按 Docker StartedAt 截取最近 500 行。未启动、已退出或重启中的容器不返回旧日志。关闭详情页会结束跟随。页面仅保留最近 500 条，清空显示不会删除 Docker 日志。
