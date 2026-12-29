# DevHub

在一个本地面板中管理开发服务和 Docker 容器。

- 手动登记项目，为每个服务配置工作目录、启动命令和多个端口。
- 查看服务状态，启动、停止或重启受管服务，跟踪本次运行的日志。
- 按 Compose 项目自动归组容器，支持整组和单个容器操作。独立容器单独展示。

## 本地运行

适用于 Linux，需要 Go 1.27.5 或兼容版本、Node.js 22.12+ 和 npm。容器功能需要访问本机 Docker 套接字。

在仓库根目录打开两个终端。在第一个终端启动 Go + Gin 后端。

```sh
cd backend
go run .
```

在第二个终端启动 Vue 3 前端。

```sh
cd frontend
npm ci
npm run dev
```

打开 [DevHub](http://127.0.0.1:5173/)。Vite 将 API 请求转发到本机 9000 端口。首次运行时，后端会自动创建 `backend/devhub.db`。项目登记数据仅保存在本机。

面板没有登录验证，可以执行已配置的命令和控制容器。请仅在本机使用，避免对外开放端口。

更多说明见[后端文档](backend/README.md)。

## 许可证

DevHub 采用 [MIT 许可证](LICENSE)。
