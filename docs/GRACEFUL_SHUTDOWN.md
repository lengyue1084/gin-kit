# 优雅停机

应用启动后会同时维护三类生命周期资源：

- HTTP 服务
- pprof 服务
- 初始化器中的周期任务 ticker

停机流程如下：

1. `cmd/main.go` 监听 `SIGINT` 和 `SIGTERM`
2. 调用 `http.Server.Shutdown` 停止接收新连接，并等待在途请求完成
3. 关闭 pprof 服务
4. 触发 `Wire` cleanup 链
5. `Initializer.Shutdown` 停止 ticker
6. 关闭 Elasticsearch、Redis、MySQL 连接

默认 shutdown 超时时间为 `30s`。如果部署在容器或编排环境中，建议终止宽限期大于 `30s`。
