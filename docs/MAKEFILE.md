# Makefile 说明

当前脚手架已经补充了一份适配现状的 `Makefile`，目标是把日常开发、生成代码、测试、构建和 Docker 发布命令统一起来。

## 常用目标

### `make init-config`

把 `configs/config.yaml.example` 复制成 `configs/config.yaml`。

- Windows 下会调用 [init-config.ps1](D:/GolangProjects/ginapi/scripts/init-config.ps1)
- Linux/macOS 下直接使用 `cp`

### `make init`

初始化本地开发环境：

- 执行 `make init-config`
- 安装 `wire` 命令行工具

适合新机器第一次拉起脚手架时使用。

### `make tidy`

执行：

```bash
go mod tidy
```

用于整理依赖。

### `make wire`

执行：

```bash
go generate ./cmd
```

用于重新生成 [wire_gen.go](D:/GolangProjects/ginapi/cmd/wire_gen.go)。

相比直接写 `wire ./cmd/wire.go`，这里使用 `go generate` 更贴合当前仓库里的 `go:generate` 约定。

### `make test`

执行：

```bash
go test ./...
```

用于验证整个脚手架是否可编译、可测试。

### `make run`

执行：

```bash
go run ./cmd
```

这是当前脚手架推荐的本地启动方式。

### `make kill-port`

杀掉占用端口的进程，默认端口是 `9002`。

示例：

```bash
make kill-port
make kill-port PORT=8080
```

- Windows 下调用 [kill-port.ps1](D:/GolangProjects/ginapi/scripts/kill-port.ps1)
- Linux/macOS 下用 `lsof + kill -9`

### `make build`

构建 Windows 二进制：

```bash
GOOS=windows GOARCH=amd64 go build -o ./bin/gin-kit.exe ./cmd
```

### `make build-linux`

构建 Linux 二进制：

```bash
GOOS=linux GOARCH=amd64 go build -o ./bin/gin-kit ./cmd
```

## Docker 目标

### 变量

- `DOCKER_IMAGE`
  默认值：`gin-kit`
- `DOCKER_TAG`
  默认值：当前 git 短 SHA
- `DOCKER_REGISTRY`
  默认空
- `DOCKER_NAMESPACE`
  默认空
- `PUSH_LATEST`
  默认 `0`

如果同时提供了 `DOCKER_REGISTRY` 和 `DOCKER_NAMESPACE`，镜像全名会拼成：

```text
registry/namespace/image:tag
```

如果不提供，就退化成：

```text
image:tag
```

### `make docker-build`

本地构建镜像：

```bash
make docker-build
make docker-build DOCKER_TAG=v1.0.0
```

### `make docker-tag`

给镜像打远程 tag：

```bash
make docker-tag DOCKER_REGISTRY=registry.example.com DOCKER_NAMESPACE=team
```

如果要额外打 `latest`：

```bash
make docker-tag DOCKER_REGISTRY=registry.example.com DOCKER_NAMESPACE=team PUSH_LATEST=1
```

### `make docker-push`

推送镜像：

```bash
make docker-push DOCKER_REGISTRY=registry.example.com DOCKER_NAMESPACE=team
```

### `make docker-release`

串行执行：

```text
docker-build -> docker-tag -> docker-push
```

适合发版时一条龙执行。

### `make docker-login`

登录镜像仓库：

```bash
make docker-login DOCKER_REGISTRY=registry.example.com
```

## 推荐工作流

### 第一次拉起

```bash
make init
make tidy
make wire
make test
make run
```

### 日常开发

```bash
make wire
make test
make run
```

### 发包构建

```bash
make build
make build-linux
```

### Docker 发布

```bash
make docker-release DOCKER_REGISTRY=registry.example.com DOCKER_NAMESPACE=team DOCKER_TAG=v1.0.0
```

## 和当前脚手架的对应关系

这份 `Makefile` 已经按当前仓库状态做过调整：

- 二进制名从旧业务名改成了 `gin-kit`
- 启动命令改为 `go run ./cmd`
- `wire` 生成方式改为 `go generate ./cmd`
- 保留了跨平台 `init-config` 和 `kill-port`
- Docker 变量改成更通用的默认值，不再绑定旧业务仓库地址
