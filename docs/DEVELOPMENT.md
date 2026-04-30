# 开发说明

## 本地准备

1. 复制 `configs/config.yaml.example` 为 `configs/config.yaml`
2. 准备 MySQL、Redis、Elasticsearch
3. 按需修改连接串和端口

## 常用命令

```powershell
go mod tidy
go generate ./cmd
go test ./...
go run ./cmd
```

## 自动迁移

将 `data.database.auto_migrate` 设为 `true` 后，应用启动时会自动迁移 `examples` 表。

## 新增模块建议

1. 在 `api/` 中定义 DTO
2. 在 `internal/data/model/` 中定义 GORM 模型
3. 在 `internal/data/` 中实现 repo
4. 在 `internal/biz/` 中实现 use case
5. 在 `internal/service/` 中实现 handler
6. 在 `router/` 中注册接口
7. 在对应 `ProviderSet` 中接线
