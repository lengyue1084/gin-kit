# ginapi

`ginapi` 是一个偏完整的 Go 后端基础脚手架，适合作为新项目的起点。

它默认保留这些通用能力：

- `Gin` 路由与中间件链
- `Wire` 依赖注入
- `Viper` 配置加载与环境变量覆盖
- `Zap + Lumberjack` 日志
- `MySQL + Redis + Elasticsearch` 初始化
- `PostgreSQL` 备用接入实现
- 启动初始化器与周期性后台任务
- `pprof`、优雅停机、事务封装

## 默认接口

- `GET /health`
- `GET /ping`
- `GET /example`
- `POST /example`

`example` 模块只是一个最小示例，用来展示 `api -> service -> biz -> data` 的分层接线方式。

## 快速开始

1. 复制 `configs/config.yaml.example` 为 `configs/config.yaml`
2. 修改数据库、Redis、Elasticsearch 连接信息
3. 执行：

```powershell
go mod tidy
go generate ./cmd
go test ./...
go run ./cmd
```

## 数据库说明

- 当前默认启用的是 `MySQL`
- `PostgreSQL` 代码和配置项已经保留在脚手架中，但还没有切换成默认注入
- 如果新项目更偏向 PostgreSQL，可以直接把 `Wire` 注入从 `NewMysqlClient` 切到 `NewPgClient`

## 目录

- `cmd/`: 应用入口与 Wire 注入
- `api/`: 请求/响应 DTO
- `internal/service/`: HTTP handler
- `internal/biz/`: 用例与后台任务
- `internal/data/`: 仓储与数据访问
- `internal/data/database/`: MySQL/Redis/Elasticsearch/PostgreSQL 初始化
- `internal/pkg/`: 内部基础能力
- `pkg/`: 通用公共能力
- `router/`: 路由注册
- `configs/`: 配置样例
- `docs/`: 架构与开发说明
