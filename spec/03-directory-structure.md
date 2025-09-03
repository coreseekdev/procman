# 目录结构规范

## 最终目录结构

```
procman/
├── cmd/                          # 应用入口点
│   └── procman/                  # 主程序
│       ├── main.go               # CLI 入口
│       ├── commands/             # CLI 命令实现
│       │   ├── start.go
│       │   ├── stop.go
│       │   ├── restart.go
│       │   ├── status.go
│       │   ├── logs.go
│       │   └── run.go
│       └── config.go             # CLI 配置加载
│
├── pkg/                          # 公共库
│   ├── api/                      # HTTP API 服务器
│   │   ├── server.go             # API 服务器主文件
│   │   ├── middleware/           # 中间件
│   │   │   ├── auth.go
│   │   │   ├── cors.go
│   │   │   ├── logging.go
│   │   │   └── ratelimit.go
│   │   ├── handlers/             # 路由处理器
│   │   │   ├── services.go
│   │   │   ├── logs.go
│   │   │   ├── terminal.go
│   │   │   └── system.go
│   │   └── swagger/               # API 文档
│   │
│   ├── procfile/                 # Procfile 解析器
│   │   ├── parser.go             # 解析器实现
│   │   ├── parser_test.go        # 单元测试
│   │   ├── validator.go          # 验证逻辑
│   │   └── types.go              # 类型定义
│   │
│   ├── process/                  # 进程管理
│   │   ├── executor.go           # 进程执行器
│   │   ├── executor_test.go      # 单元测试
│   │   ├── pty.go                # PTY 处理
│   │   ├── monitor.go            # 进程监控
│   │   └── signals.go            # 信号处理
│   │
│   ├── manager/                  # 进程管理器
│   │   ├── manager.go            # 主管理器
│   │   ├── manager_test.go       # 单元测试
│   │   ├── events.go             # 事件系统
│   │   ├── dependencies.go       # 依赖管理
│   │   └── lifecycle.go          # 生命周期管理
│   │
│   ├── websocket/                # WebSocket 处理
│   │   ├── hub.go                # 连接集线器
│   │   ├── hub_test.go           # 单元测试
│   │   ├── client.go             # 客户端连接
│   │   └── protocol.go           # 协议定义
│   │
│   ├── terminal/                 # 终端管理
│   │   ├── terminal.go           # 终端会话
│   │   ├── terminal_test.go      # 单元测试
│   │   ├── session.go            # 会话管理
│   │   ├── pty.go                # PTY 创建
│   │   └── handler.go            # WebSocket 处理
│   │
│   ├── log/                      # 日志系统
│   │   ├── storage.go            # 日志存储
│   │   ├── storage_test.go       # 单元测试
│   │   ├── indexer.go            # 索引管理
│   │   ├── playback.go           # 回放功能
│   │   ├── streamer.go           # 流式传输
│   │   └── rotation.go           # 日志轮转
│   │
│   ├── auth/                     # 认证授权
│   │   ├── auth.go               # 认证逻辑
│   │   ├── jwt.go                # JWT 处理
│   │   ├── users.go              # 用户管理
│   │   └── middleware.go         # 认证中间件
│   │
│   ├── config/                   # 配置管理
│   │   ├── config.go             # 已存在
│   │   ├── loader.go             # 配置加载器
│   │   ├── validator.go          # 配置验证
│   │   └── types.go              # 配置类型
│   │
│   ├── daemon/                   # 已存在
│   │   ├── daemon.go             # 已存在
│   │   └── daemon_test.go        # 单元测试
│   │
│   ├── server/                   # 已存在
│   │   ├── server.go             # 已存在
│   │   └── server_test.go        # 单元测试
│   │
│   ├── storage/                  # 数据存储
│   │   ├── database.go           # 数据库连接
│   │   ├── migrations/           # 数据库迁移
│   │   ├── models.go             # 数据模型
│   │   └── queries.go            # 查询构建器
│   │
│   ├── metrics/                  # 监控指标
│   │   ├── collector.go          # 指标收集
│   │   ├── prometheus.go         # Prometheus 导出
│   │   └── health.go             # 健康检查
│   │
│   └── utils/                    # 工具函数
│       ├── slice.go              # 切片工具
│       ├── map.go                # 映射工具
│       ├── time.go               # 时间工具
│       ├── fs.go                 # 文件系统工具
│       └── errors.go             # 错误处理
│
├── web/                          # 前端应用
│   ├── public/                   # 静态资源
│   │   ├── index.html
│   │   ├── favicon.ico
│   │   └── assets/
│   │
│   ├── src/                      # 源代码
│   │   ├── components/           # 组件
│   │   │   ├── Layout/           # 布局组件
│   │   │   │   ├── MainLayout.tsx
│   │   │   │   ├── Sidebar.tsx
│   │   │   │   └── Header.tsx
│   │   │   ├── Common/           # 通用组件
│   │   │   │   ├── StatusIndicator.tsx
│   │   │   │   ├── LogViewer.tsx
│   │   │   │   ├── Loading.tsx
│   │   │   │   └── ErrorBoundary.tsx
│   │   │   ├── Terminal/         # 终端组件
│   │   │   │   ├── XTermWrapper.tsx
│   │   │   │   ├── TerminalThemeProvider.tsx
│   │   │   │   └── TerminalSettings.tsx
│   │   │   └── Charts/           # 图表组件
│   │   │       ├── LineChart.tsx
│   │   │       └── BarChart.tsx
│   │   │
│   │   ├── pages/                # 页面
│   │   │   ├── Dashboard/
│   │   │   │   ├── Dashboard.tsx
│   │   │   │   └── DashboardCard.tsx
│   │   │   ├── Services/
│   │   │   │   ├── Services.tsx
│   │   │   │   ├── ServiceDetail.tsx
│   │   │   │   ├── ServiceControls.tsx
│   │   │   │   └── ServiceLogs.tsx
│   │   │   ├── Terminal/
│   │   │   │   ├── Terminal.tsx
│   │   │   │   ├── TerminalTabs.tsx
│   │   │   │   └── TerminalSession.tsx
│   │   │   ├── Logs/
│   │   │   │   ├── Logs.tsx
│   │   │   │   ├── LogSearch.tsx
│   │   │   │   └── LogPlayback.tsx
│   │   │   └── Settings/
│   │   │       ├── Settings.tsx
│   │   │       ├── UserSettings.tsx
│   │   │       └── SystemSettings.tsx
│   │   │
│   │   ├── hooks/                # 自定义 Hooks
│   │   │   ├── useWebSocket.ts
│   │   │   ├── useServices.ts
│   │   │   ├── useLogs.ts
│   │   │   ├── useTerminal.ts
│   │   │   ├── useDebounce.ts
│   │   │   └── useHotkeys.ts
│   │   │
│   │   ├── stores/               # 状态管理
│   │   │   ├── index.ts
│   │   │   ├── serviceStore.ts
│   │   │   ├── logStore.ts
│   │   │   ├── terminalStore.ts
│   │   │   └── uiStore.ts
│   │   │
│   │   ├── types/                # 类型定义
│   │   │   ├── index.ts
│   │   │   ├── api.ts
│   │   │   ├── service.ts
│   │   │   ├── log.ts
│   │   │   └── terminal.ts
│   │   │
│   │   ├── utils/                # 工具函数
│   │   │   ├── date.ts
│   │   │   ├── format.ts
│   │   │   ├── storage.ts
│   │   │   └── validation.ts
│   │   │
│   │   ├── api/                  # API 客户端
│   │   │   ├── index.ts
│   │   │   ├── client.ts
│   │   │   └── websocket.ts
│   │   │
│   │   ├── styles/               # 样式
│   │   │   ├── global.css
│   │   │   ├── variables.css
│   │   │   └── components/
│   │   │
│   │   ├── App.tsx               # 应用入口
│   │   ├── main.tsx              # React 入口
│   │   ├── router.tsx            # 路由配置
│   │   └── index.css             # 全局样式
│   │
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── tailwind.config.js
│   └── .env.example
│
├── configs/                      # 配置文件
│   ├── default.yaml
│   ├── development.yaml
│   └── production.yaml
│
├── deployments/                  # 部署相关
│   ├── docker/
│   │   ├── Dockerfile
│   │   └── docker-compose.yml
│   ├── kubernetes/
│   │   ├── Chart.yaml
│   │   ├── values.yaml
│   │   └── templates/
│   └── systemd/
│       └── procman.service
│
├── scripts/                      # 构建和工具脚本
│   ├── build.sh
│   ├── test.sh
│   ├── release.sh
│   ├── migrate.sh
│   └── generate.sh
│
├── test/                         # 测试相关
│   ├── integration/              # 集成测试
│   │   ├── api_test.go
│   │   ├── service_test.go
│   │   └── terminal_test.go
│   ├── e2e/                      # 端到端测试
│   │   ├── auth.spec.ts
│   │   ├── service.spec.ts
│   │   └── terminal.spec.ts
│   └── fixtures/                 # 测试数据
│       ├── Procfile
│       ├── Procfile.yaml
│       └── test.env
│
├── docs/                         # 文档
│   ├── user-guide/
│   ├── api-reference/
│   ├── deployment/
│   └── development/
│
├── spec/                         # 规格说明 (当前目录)
│   ├── 00-overview.md
│   ├── 01-implementation-phases.md
│   ├── 02-technical-specs.md
│   └── 03-directory-structure.md
│
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
├── README.md
├── CHANGELOG.md
└── CLAUDE.md
```

## 包职责说明

### cmd/
应用程序的入口点，每个 cmd 目录对应一个可执行文件。目前只有 procman 主程序。

### pkg/
可重用的库代码，遵循标准 Go 项目布局。

- **api/**: HTTP API 服务器实现
- **procfile/**: Procfile 格式解析和处理
- **process/**: 单个进程的执行和管理
- **manager/**: 多进程协调和生命周期管理
- **websocket/**: WebSocket 连接管理
- **terminal/**: Web 终端功能
- **log/**: 日志收集、存储和检索
- **auth/**: 认证和授权
- **config/**: 配置管理增强
- **storage/**: 数据持久化
- **metrics/**: 监控指标收集
- **utils/**: 通用工具函数

### web/
前端 React 应用，使用现代化的前端工具链。

### configs/
不同环境的配置文件。

### deployments/
部署相关的配置文件和脚本。

### scripts/
构建、测试、部署等自动化脚本。

### test/
测试代码，包括集成测试和端到端测试。

### docs/
项目文档。

### spec/
功能规格和技术规格文档。