# 优雅停机与优雅重启

当前脚手架同时支持：

- 优雅停机
- 优雅重启
- `pprof` 独立监听

## 优雅停机

应用会监听：

- `SIGINT`
- `SIGTERM`

收到信号后会执行：

1. 停止接收新的 HTTP 请求
2. 停止 `pprof` 服务
3. 等待在途请求完成
4. 触发 `Wire` cleanup 链
5. 停止初始化器中的 ticker
6. 关闭 Elasticsearch、Redis、MySQL 连接

默认 shutdown 超时时间是 `30s`，额外保留了一个 `35s` 的兜底退出定时器。

## 优雅重启

脚手架集成了 `github.com/cloudflare/tableflip` 实现零停机重启。

行为如下：

1. 进程监听 `SIGHUP`
2. 收到 `SIGHUP` 后拉起新的子进程
3. 新进程继承 HTTP 和 `pprof` 的监听 socket
4. 新进程完成初始化并 `Ready`
5. 旧进程开始优雅退出

配置项：

- `server.graceful_restart.enabled`
- `server.graceful_restart.pid_file`

说明：

- Linux 和 macOS 上支持零停机重启
- Windows 上会自动降级为仅优雅停机
- 想验证重启能力时，应优先使用构建后的二进制，而不是 `go run`
