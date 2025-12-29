# Archi-Gen-Domain

基于 Go 语言的领域驱动设计（DDD）项目架构模板，采用多模块工作区（Go Workspace）+ BOM 依赖管理。

## 技术栈

- **语言**: Go 1.24.11
- **HTTP 框架**: [Gin](https://github.com/gin-gonic/gin) - 高性能 HTTP Web 框架
- **ORM**: [GORM](https://gorm.io/) - Go 语言 ORM 库
- **数据库**: MySQL / PostgreSQL
- **缓存**: Redis 7
- **依赖管理**: BOM (Bill of Materials) 模式
- **运维**: Docker + Docker Compose

## 架构特点

### 🎯 领域驱动设计（DDD）
- 清晰的领域模型和业务逻辑封装
- 实体、值对象、聚合根等 DDD 核心概念
- 领域事件驱动的解耦设计

### 📦 多模块工作区
- 使用 Go Workspace 管理多个相关模块
- 模块间清晰的依赖关系
- 支持独立开发和测试

### 🔧 BOM 依赖管理
- 集中管理所有依赖版本
- 避免版本冲突
- 简化依赖更新流程

### 🏗️ 分层架构
- **领域层**: 核心业务逻辑，不依赖外部框架
- **应用层**: 业务用例编排
- **基础设施层**: 技术实现细节
- **接口层**: 外部交互接口

### 🔄 依赖倒置
- 领域层定义接口，基础设施层实现
- 高层模块不依赖低层模块
- 易于测试和替换实现

## 项目结构

本项目采用 **Go Workspace（工作区）** + **BOM 依赖管理**，实现多模块架构。

```
archi-gen-domain/
│
├── go.work                   # Go 工作区配置
├── go.mod                    # 根模块配置
│
├── bom/                      # BOM 依赖管理模块
│   └── go.mod                # 统一管理所有依赖版本（Gin、GORM、UUID 等）
│
├── api/                      # API 聚合模块
│   ├── go.mod                # API 模块配置
│   └── user-api/             # 用户 API 子模块
│       ├── go.mod            # 引用 BOM
│       ├── http/             # HTTP 处理器
│       │   └── user_handler.go
│       ├── dto/              # 数据传输对象
│       │   └── user_dto.go
│       ├── service/          # 应用服务
│       │   └── user_app_service.go
│       └── README.md
│
├── user/                     # 用户聚合模块
│   ├── go.mod                # 引用 domain 和 infrastructure 子模块
│   ├── domain/               # 领域层
│   │   ├── go.mod            # 引用 BOM
│   │   ├── entity/           # 领域实体
│   │   │   └── user.go       # 用户实体（包含业务逻辑）
│   │   ├── repository/       # 仓储接口
│   │   │   └── user_repository.go
│   │   ├── service/          # 领域服务
│   │   │   └── user_domain_service.go
│   │   ├── valueobject/      # 值对象
│   │   │   └── email.go
│   │   ├── event/            # 领域事件
│   │   │   └── user_events.go
│   │   └── README.md
│   │
│   └── infrastructure/       # 基础设施层
│       ├── go.mod            # 引用 BOM 和 GORM
│       ├── converter/        # 数据转换器
│       │   └── user_converter.go
│       ├── repository/       # 仓储实现
│       │   └── user_repository_impl.go
│       ├── entity/           # 数据库实体
│       │   └── user_po.go
│       └── README.md
│
├── share/                    # 公共组件模块
│   ├── go.mod                # 引用 BOM
│   ├── errors/               # 错误定义
│   │   └── app_error.go
│   ├── utils/                # 工具函数
│   │   └── crypto.go
│   └── README.md
│
├── cmd/
│   └── api/                  # 主程序入口
│       ├── go.mod            # 引用 BOM 和其他模块
│       └── main.go
│
├── ARCHITECTURE.md           # 架构说明文档
└── README.md                 # 本文档

```

### 模块依赖关系

```
bom (统一依赖管理)
 ├─> share (公共组件)
 ├─> user/domain (领域层)
 ├─> user/infrastructure (基础设施层，依赖 domain)
 ├─> api/user-api (应用层 API)
 └─> cmd/api (启动入口，依赖所有模块)

user (聚合模块)
 ├─> user/domain
 └─> user/infrastructure

api (聚合模块)
 └─> api/user-api
```

## DDD 分层说明

### 领域层（Domain Layer）- `user/domain/`
- **entity/**: 领域实体，包含业务逻辑和规则
- **repository/**: 仓储接口，定义数据访问抽象
- **service/**: 领域服务，处理跨实体的业务逻辑
- **valueobject/**: 值对象，不可变的领域概念
- **event/**: 领域事件，用于领域对象间的解耦通信

### 应用层（Application Layer）- `api/user-api/`
- **dto/**: 数据传输对象，用于层间数据传递
- **service/**: 应用服务，编排领域对象完成业务用例
- **http/**: HTTP API 处理器

### 基础设施层（Infrastructure Layer）- `user/infrastructure/`
- **repository/**: 仓储接口的具体实现（GORM）
- **entity/**: 持久化对象（PO）
- **converter/**: 领域模型与持久化模型的转换器

### 共享层（Shared Layer）- `share/`
- **errors/**: 通用错误定义
- **utils/**: 工具函数

## BOM 依赖管理

本项目采用 BOM（Bill of Materials）模式统一管理所有依赖版本。

### 核心概念

- **bom/go.mod**: 定义所有依赖的统一版本
- **子模块**: 通过 `replace` 指令引用 bom，自动继承依赖版本
- **版本集中管理**: 只需在 bom 中更新版本，所有模块自动使用新版本

### bom/go.mod 示例

```go
module github.com/yourname/archi-gen-domain/bom

go 1.24.11

require (
    github.com/gin-gonic/gin v1.11.0
    github.com/google/uuid v1.6.0
    gorm.io/driver/mysql v1.6.0
    gorm.io/gorm v1.31.1
)
```

### 子模块配置示例

```go
module github.com/yourname/archi-gen-domain/user/domain

go 1.24.11

replace github.com/yourname/archi-gen-domain/bom => ../../bom
```

当子模块需要使用依赖时，版本会自动从 bom 继承。

### 添加新依赖

1. 在 `bom/go.mod` 中添加依赖
2. 运行 `cd bom && go mod tidy`
3. 运行 `go work sync` 同步所有模块
4. 所有子模块自动使用 bom 中定义的版本

### 更新依赖版本

1. 在 `bom/go.mod` 中更新版本
2. 运行 `cd bom && go mod tidy`
3. 运行 `go work sync`
4. 所有模块自动使用新版本

## 快速开始

### 前置要求

- Go 1.24.11+
- Docker & Docker Compose（可选）
- Make（可选）

### 1. 克隆项目

```bash
git clone https://github.com/yourname/archi-gen-domain.git
cd archi-gen-domain
```

### 2. 同步依赖

```bash
# 同步工作区中所有模块的依赖
go work sync

# 或者逐个模块安装依赖
cd bom && go mod download && cd ..
cd user/domain && go mod download && cd ../..
cd user/infrastructure && go mod download && cd ../..
cd api/user-api && go mod download && cd ../..
cd cmd/api && go mod download && cd ../..
```

### 3. 配置文件

复制配置文件并根据需要修改：

```bash
cp config/config.yaml config/config.local.yaml
```

### 4. 启动数据库服务（可选）

使用 Docker Compose 启动 MySQL/PostgreSQL 和 Redis：

```bash
docker-compose up -d mysql redis
# 或者
docker-compose up -d postgres redis
```

### 5. 运行应用

```bash
# 开发模式（从工作区根目录运行）
go run ./cmd/api/main.go

# 或者进入 cmd/api 目录运行
cd cmd/api
go run main.go

# 构建后运行
go build -o bin/api ./cmd/api
./bin/api
```

### 6. 使用 Docker 运行完整应用

```bash
# 启动所有服务（包括数据库、Redis 和应用）
docker-compose up -d

# 查看日志
docker-compose logs -f app

# 停止服务
docker-compose down
```

## API 文档

### 健康检查

```bash
curl http://localhost:8080/health
```

### 用户管理 API

#### 创建用户

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

#### 获取用户

```bash
curl http://localhost:8080/api/v1/users/{user_id}
```

#### 更新用户

```bash
curl -X PUT http://localhost:8080/api/v1/users/{user_id} \
  -H "Content-Type: application/json" \
  -d '{
    "username": "newusername",
    "status": 1
  }'
```

#### 删除用户

```bash
curl -X DELETE http://localhost:8080/api/v1/users/{user_id}
```

#### 查询用户列表

```bash
curl "http://localhost:8080/api/v1/users?page=1&size=10"
```

## 开发指南

### 添加新的实体

1. 在 `internal/domain/entity/` 中定义实体
2. 在 `internal/domain/repository/` 中定义仓储接口
3. 在 `internal/infrastructure/persistence/postgres/` 中实现仓储
4. 在 `internal/application/dto/` 中定义 DTO
5. 在 `internal/application/service/` 中实现应用服务
6. 在 `internal/interfaces/http/` 中实现 HTTP 处理器

### 数据库迁移

可以使用 GORM 的 AutoMigrate 功能或者手动编写 SQL 迁移脚本。

示例（在 main.go 中）：

```go
// 自动迁移
db.AutoMigrate(&entity.User{})
```

### 环境变量

应用支持通过环境变量覆盖配置文件：

- `DB_HOST`: 数据库主机
- `DB_PORT`: 数据库端口
- `DB_USER`: 数据库用户名
- `DB_PASSWORD`: 数据库密码
- `DB_NAME`: 数据库名称
- `REDIS_HOST`: Redis 主机
- `REDIS_PORT`: Redis 端口
- `REDIS_PASSWORD`: Redis 密码

## 测试

```bash
# 运行所有测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.txt ./...
go tool cover -html=coverage.txt -o coverage.html
```

## 部署

### 构建 Docker 镜像

```bash
docker build -t archi-gen-domain:latest .
```

### 生产环境部署

1. 修改 `config/config.yaml` 中的配置
2. 使用环境变量覆盖敏感信息
3. 使用 Docker Compose 或 Kubernetes 部署

## 依赖管理

本项目使用 **BOM 模式** + **Go Workspace** 管理依赖。

### 添加新依赖

```bash
# 1. 在 bom/go.mod 中添加依赖
cd bom
go get github.com/example/package@version

# 2. 同步所有模块
cd ..
go work sync
```

### 更新依赖版本

```bash
# 1. 在 bom 中更新依赖版本
cd bom
go get -u github.com/example/package

# 2. 同步到所有模块
cd ..
go work sync
```

### 清理未使用的依赖

```bash
# 在各个模块中运行
cd user/domain && go mod tidy
cd ../infrastructure && go mod tidy
cd ../../api/user-api && go mod tidy
cd ../../cmd/api && go mod tidy
cd ../../share && go mod tidy

# 或使用脚本批量清理（推荐）
find . -name "go.mod" -execdir go mod tidy \;
```

### 查看模块依赖关系

```bash
# 查看工作区配置
cat go.work

# 查看某个模块的依赖
cd user/domain
go mod graph

# 查看为什么需要某个依赖
go mod why github.com/example/package
```

### 验证依赖一致性

```bash
# 同步并验证所有模块
go work sync
go work use -r .

# 验证所有模块可以构建
go build ./...
```

## 常见问题

### 1. 模块依赖版本不一致

运行以下命令同步所有模块：

```bash
go work sync
```

### 2. 数据库连接失败

检查 MySQL/PostgreSQL 是否正在运行：

```bash
docker-compose ps mysql
# 或
docker-compose ps postgres
```

### 3. Redis 连接失败

检查 Redis 是否正在运行：

```bash
docker-compose ps redis
```

### 4. 端口被占用

修改 `config/config.yaml` 中的端口配置或使用环境变量。

### 5. 新添加的模块没有被识别

将模块添加到 `go.work` 文件：

```bash
go work use ./path/to/new-module
```

或重新扫描所有模块：

```bash
go work use -r .
```

## 贡献指南

1. Fork 本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 许可证

本项目采用 MIT 许可证。

## 联系方式

如有问题或建议，请提交 Issue。
