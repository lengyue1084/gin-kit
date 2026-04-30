# 架构说明

`gin-kit` 是一个偏完整的 Go 后端基础脚手架，默认提供以下能力：

- `Gin` HTTP 服务和路由分组
- `Wire` 依赖注入
- `Viper` 配置加载与环境变量覆盖
- `Zap + Lumberjack` 结构化日志
- `MySQL + Redis + Elasticsearch` 初始化
- 启动初始化器与周期性后台任务
- 请求链路中间件、pprof、优雅停机

## 分层约定

- `api/`: 请求与响应 DTO
- `internal/service/`: Gin handler，仅处理 HTTP 和响应
- `internal/biz/`: 业务用例、后台任务、事务边界
- `internal/data/`: 仓储实现与基础资源访问
- `internal/data/model/`: GORM 模型
- `internal/data/database/`: 数据库/缓存/ES 初始化

依赖方向固定为：`service -> biz -> data -> model`。

## 启动流程

1. `cmd/main.go` 加载配置
2. `Wire` 组装 logger、middleware、database、startup、service、router
3. `Initializer` 执行一次性启动任务
4. `Ticker` 启动周期任务
5. HTTP 服务与 pprof 服务开始监听
6. 收到退出信号后优雅停机并释放资源

## 默认接口

- `GET /health`
- `GET /ping`
- `GET /example`
- `POST /example`

`example` 模块仅用于展示分层和接线方式，不承载真实业务语义。
