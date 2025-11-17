# p-docker-service

一个通用的 Docker 容器批量管理工具，用于按顺序启动、停止和查看 Docker 容器的状态。

## 功能

- 通过分组批量管理 Docker 容器
- 按顺序启动/停止指定分组的所有容器
- 查看容器状态
- 支持直接操作单个容器（无需配置）
- 列出所有配置的分组和容器

## 安装

### 从源码构建

```bash
go build -o docker-service ./cmd/docker-service
```

或者直接运行：

```bash
go run ./cmd/docker-service
```

### 构建发布版本

使用提供的 PowerShell 脚本构建多平台发布版本：

```powershell
# 构建所有平台版本（默认输出到 dist 目录）
.\scripts\build-release.ps1

# 指定版本号
.\scripts\build-release.ps1 -Version "1.0.0"

# 指定输出目录
.\scripts\build-release.ps1 -OutputDir "release"
```

脚本会为以下平台构建二进制文件：
- Windows amd64 (.exe)
- Linux amd64
- macOS amd64
- macOS arm64

构建产物会打包为 zip（Windows）或 tar.gz（Linux/macOS）文件，包含：
- 可执行文件
- 示例配置文件
- README 文档

## 配置

创建 `docker-service-config.json` 配置文件（可选），格式如下：

```json
{
  "all": [
    "p-cert-renewer",
    "p-network-proxy-trojan"
  ],
  "proxy": [
    "p-network-proxy-trojan"
  ]
}
```

### 配置说明

- 配置文件是一个对象，键是分组名称（如 `all`, `proxy`）
- 每个分组的值是一个字符串数组，包含容器名称列表
- 容器名称就是 Docker 容器的实际名称
- 配置文件是可选的，如果不配置，可以直接操作单个容器

**注意**：配置文件不是必需的。如果不存在配置文件，或者要操作的容器不在配置中，可以直接使用容器名称进行操作。

## 使用方法

### 基本命令

```bash
docker-service <action> <group|container>
```

### 操作

- `start <group|container>` - 启动指定分组的所有容器，或启动单个容器
- `stop <group|container>` - 停止指定分组的所有容器，或停止单个容器
- `status <group|container>` - 查看指定分组容器的状态，或查看单个容器状态
- `list` - 列出所有配置的分组和容器

### 示例

#### 分组操作（需要配置文件）

```bash
# 启动 "all" 分组的所有容器
docker-service start all

# 停止 "all" 分组的所有容器
docker-service stop all

# 启动 "job1" 分组的所有容器
docker-service start job1

# 停止 "job1" 分组的所有容器
docker-service stop job1

# 查看 "all" 分组容器的状态
docker-service status all

# 列出所有配置的分组和容器
docker-service list
```

#### 直接操作单个容器（无需配置）

```bash
# 启动单个容器（容器不在配置文件中）
docker-service start my-container

# 停止单个容器
docker-service stop my-container

# 查看单个容器状态
docker-service status my-container
```

#### 使用自定义配置文件

```bash
docker-service -config /path/to/config.json start all
```

## 分组管理

配置文件支持多个分组，每个分组可以包含不同的容器组合：

- `all` - 通常包含所有容器
- 其他自定义分组 - 可以根据需要创建（如 `job1`, `job2`, `production`, `development` 等）

同一个容器可以出现在多个分组中。容器会按照配置的顺序依次启动/停止。

## 工作原理

该工具直接调用 Docker 命令来管理容器：

- `start`: 执行 `docker start <container_name>`，按顺序启动容器
- `stop`: 执行 `docker stop <container_name>`，按顺序停止容器
- `status`: 执行 `docker ps --filter name=<container_name>` 检查容器是否运行

## 要求

- Go 1.21 或更高版本
- Docker 已安装并可用

## 特性

- **批量处理**：可以一次性启动/停止多个容器
- **顺序执行**：容器按照配置的顺序依次启动/停止
- **灵活配置**：支持分组管理，也支持直接操作单个容器
- **无需 docker-compose**：直接操作 Docker 容器，不依赖 docker-compose
