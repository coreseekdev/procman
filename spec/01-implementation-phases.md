# 实施阶段规划

## 阶段 0: 基础设施完善 (当前)

### 目标
完善现有的 daemon 基础，为后续功能开发做准备

### 任务列表

#### 0.1 代码结构优化
- [ ] 规范化包结构
- [ ] 添加错误处理机制
- [ ] 实现日志系统
- [ ] 添加配置管理增强

#### 0.2 依赖管理
- [ ] 整理第三方依赖清单
- [ ] 创建 vendor 目录（可选）
- [ ] 版本锁定策略

#### 0.3 测试框架搭建
- [ ] 单元测试框架
- [ ] 集成测试环境
- [ ] CI/CD 流水线基础

## 阶段 1: 核心进程管理 (Week 1-2)

### 目标
实现基础的 Procfile 解析和进程管理功能

### 1.1 Procfile 解析器
**文件**: `pkg/procfile/`
- [ ] 实现 `parser.go` - 解析标准 Procfile 格式
- [ ] 支持 `name: command` 基础格式
- [ ] 环境变量替换 `${VAR}` 和 `$VAR`
- [ ] 注释和空行处理
- [ ] 命令有效性验证
- [ ] 编写 `parser_test.go`

**接口设计**:
```go
type Procfile struct {
    Entries map[string]*ProcEntry
    Raw     string
}

type ProcEntry struct {
    Name    string
    Command string
    Env     map[string]string
    Line    int
}
```

### 1.2 进程执行器
**文件**: `pkg/process/`
- [ ] 实现 `executor.go` - 单进程执行
- [ ] PTY 支持实现
- [ ] stdout/stderr 捕获
- [ ] 信号处理 (SIGTERM, SIGKILL)
- [ ] 进程状态监控
- [ ] 自动重启机制
- [ ] 编写 `executor_test.go`

**接口设计**:
```go
type Executor struct {
    cmd     *exec.Cmd
    pty     *os.File
    logs    *log.Logger
    state   ProcessState
}

type ProcessState struct {
    PID       int
    Status    string // running, stopped, crashed
    ExitCode  *int
    StartedAt time.Time
    StoppedAt *time.Time
    Restarts  int
}
```

### 1.3 进程管理器
**文件**: `pkg/manager/`
- [ ] 实现 `manager.go` - 多进程协调
- [ ] 进程依赖图构建
- [ ] 按序启动机制
- [ ] 批量操作支持
- [ ] 进程状态广播
- [ ] 事件系统实现
- [ ] 编写 `manager_test.go`

**接口设计**:
```go
type Manager struct {
    processes map[string]*Executor
    procfile  *procfile.Procfile
    events    chan Event
    mutex     sync.RWMutex
}

type Event struct {
    Type    EventType
    Service string
    Payload interface{}
    Time    time.Time
}
```

### 1.4 CLI 增强
**文件**: `cmd/procman/`
- [ ] 添加 `procfile` 子命令
- [ ] 实现 `start [service]` 命令
- [ ] 实现 `stop [service]` 命令
- [ ] 实现 `restart [service]` 命令
- [ ] 实现 `list` 命令
- [ ] 彩色日志输出
- [ ] 进程状态实时显示

### 1.5 验收标准
- [ ] 能解析包含 5 个服务的 Procfile
- [ ] 能正确启动带依赖的服务链
- [ ] 进程崩溃后自动重启
- [ ] Ctrl+C 优雅关闭所有进程
- [ ] 日志正确分文件存储
- [ ] 单元测试覆盖率 > 80%

## 阶段 2: Web API 和基础 UI (Week 3-4)

### 目标
构建 REST API 和简单的 Web 界面

### 2.1 HTTP API 服务器
**文件**: `pkg/api/`
- [ ] 实现 `server.go` - API 服务器
- [ ] 服务管理端点
  - [ ] GET /api/v1/services
  - [ ] GET /api/v1/services/:name
  - [ ] POST /api/v1/services/:name/start
  - [ ] POST /api/v1/services/:name/stop
  - [ ] POST /api/v1/services/:name/restart
- [ ] 日志相关端点
  - [ ] GET /api/v1/services/:name/logs
  - [ ] GET /api/v1/services/:name/logs/stream
- [ ] 系统信息端点
  - [ ] GET /api/v1/system/status
  - [ ] GET /api/v1/system/metrics
- [ ] CORS 中间件
- [ ] 请求限流
- [ ] API 文档 (Swagger)

### 2.2 WebSocket 集线器
**文件**: `pkg/websocket/`
- [ ] 实现 `hub.go` - WebSocket 连接管理
- [ ] 实现日志广播机制
- [ ] 客户端注册/注销
- [ ] 消息路由系统
- [ ] 连接心跳检测
- [ ] 编写 `hub_test.go`

### 2.3 前端项目初始化
**文件**: `web/`
- [ ] 使用 Vite 创建 React 项目
- [ ] 配置 TypeScript
- [ ] 添加路由系统 (React Router)
- [ ] 状态管理 (Zustand)
- [ ] UI 组件库 (Ant Design)
- [ ] HTTP 客户端 (Axios)
- [ ] WebSocket 客户端

### 2.4 服务列表页面
**组件**: `web/src/pages/Services/`
- [ ] ServiceList 组件
- [ ] ServiceCard 组件
- [ ] StatusIndicator 组件
- [ ] 实时状态更新
- [ ] 操作按钮 (启动/停止/重启)
- [ ] 加载和错误状态

### 2.5 日志查看器
**组件**: `web/src/pages/Logs/`
- [ ] LogViewer 组件
- [ ] 自动滚动
- [ ] 日志着色
- [ ] 搜索功能
- [ ] 下载按钮
- [ ] 实时流式更新

### 2.6 基础认证
**后端**: `pkg/auth/`
- [ ] JWT 实现
- [ ] 用户管理 (内存存储)
- [ ] 登录端点
- [ ] 中间件保护

**前端**: `web/src/auth/`
- [ ] 登录页面
- [ ] Token 管理
- [ ] 路由保护

### 2.7 验收标准
- [ ] API 响应时间 < 100ms
- [ ] WebSocket 连接稳定
- [ ] 日志实时延迟 < 1s
- [ ] UI 响应式适配
- [ ] 支持至少 100 并发连接

## 阶段 3: Web 终端集成 (Week 5-6)

### 目标
实现 Web Shell 功能

### 3.1 PTY 后端
**文件**: `pkg/terminal/`
- [ ] 实现 `pty.go` - PTY 创建和管理
- [ ] Shell 会话管理
- [ ] 多会话支持
- [ ] 会话超时处理
- [ ] 资源清理机制
- [ ] 编写 `pty_test.go`

### 3.2 终端 WebSocket 处理器
**文件**: `pkg/terminal/`
- [ ] 实现 `handler.go`
- [ ] 二进制协议设计
- [ ] 消息类型定义
  - [ ] 输入 (stdin)
  - [ ] 输出 (stdout/stderr)
  - [ ] 调整大小
  - [ ] 关闭
- [ ] 缓冲区管理
- [ ] 错误恢复

### 3.3 终端前端
**依赖**: 添加 xterm.js
- [ ] 安装 xterm.js 和插件
- [ ] 实现 Terminal 组件
- [ ] 多标签支持
- [ ] 全屏模式
- [ ] 字体和主题配置
- [ ] 复制粘贴功能
- [ ] 快捷键支持

### 3.4 会话管理
**后端**: `pkg/session/`
- [ ] SessionManager 实现
- [ ] 会话列表 API
- [ ] 会话创建/销毁
- [ ] 权限检查
- [ ] 活动监控

**前端**: `web/src/pages/Terminal/`
- [ ] 会话列表侧边栏
- [ ] 新建终端按钮
- [ ] 会话重命名
- [ ] 会话搜索

### 3.5 安全增强
- [ ] 命令白名单
- [ ] 路径限制
- [ ] 资源限制
- [ ] 审计日志
- [ ] 会话录制

### 3.6 验收标准
- [ ] 支持 10 个并发终端会话
- [ ] 终端响应延迟 < 50ms
- [ ] 支持常见 Unix 命令
- [ ] 正确处理 Ctrl+C
- [ ] 会话隔离安全

## 阶段 4: 高级功能 (Week 7-8)

### 目标
实现日志回放、全局热键和扩展 Procfile

### 4.1 日志存储系统
**文件**: `pkg/log/`
- [ ] 实现 `storage.go`
- [ ] 结构化日志格式 (JSONL)
- [ ] 日志索引 (SQLite)
- [ ] 压缩和归档
- [ ] 清理策略
- [ ] 编写 `storage_test.go`

### 4.2 日志回放功能
**后端**: `pkg/log/`
- [ ] 实现 `playback.go`
- [ ] 时间范围查询
- [ ] 速度控制
- [ ] 暂停/继续
- [ ] 跳转到时间点

**前端**: `web/src/components/LogPlayback/`
- [ ] 时间轴组件
- [ ] 播放控制
- [ ] 速度选择器
- [ ] 进度条
- [ ] 时间标记

### 4.3 全局热键系统
**前端**: `web/src/hooks/`
- [ ] 实现 `useHotkey.ts`
- [ ] 全局事件监听
- [ ] 冲突检测
- [ ] 可视化指示器
- [ ] 命令面板

**组件**: `web/src/components/CommandPalette/`
- [ ] 模糊搜索
- [ ] 命令分类
- [ ] 快捷键提示
- [ ] 历史记录

### 4.4 扩展 Procfile 支持
**解析器**: `pkg/procfile/`
- [ ] YAML 格式支持
- [ ] 元数据解析
- [ ] 类型区分 (service/link)
- [ ] 验证规则

**格式示例**:
```yaml
# Procfile.yaml
web: npm start
  type: service
  port: 3000
  env:
    NODE_ENV: development
  healthcheck:
    path: /health
    interval: 30s
    
dashboard:
  type: link
  url: https://dashboard.example.com
  description: Main Dashboard
  icon: chart
```

### 4.5 动态配置重载
- [ ] 文件监控 (fsnotify)
- [ ] 热重载机制
- [ ] 配置验证
- [ ] 渐进式更新
- [ ] 回滚机制

### 4.6 验收标准
- [ ] 日志查询响应 < 500ms (100万条)
- [ ] 回放控制流畅
- [ ] 全局热键响应 < 100ms
- [ ] 配置重载无服务中断

## 阶段 5: 生产就绪 (Week 9-10)

### 目标
安全加固、性能优化和部署支持

### 5.1 安全强化
**认证**: `pkg/auth/`
- [ ] 持久化用户存储
- [ ] 角色权限 (RBAC)
- [ ] OAuth2 集成
- [ ] 会话管理
- [ ] 密码策略

**安全**: `pkg/security/`
- [ ] TLS 配置
- [ ] CSP 头
- [ ] XSS 防护
- [ ] CSRF 保护
- [ ] 速率限制

### 5.2 监控和指标
**指标**: `pkg/metrics/`
- [ ] Prometheus 集成
- [ ] 进程指标收集
- [ ] 系统指标
- [ ] 业务指标
- [ ] 健康检查

**日志**: `pkg/log/`
- [ ] 结构化日志
- [ ] 日志级别
- [ ] 输出格式
- [ ] 外部集成

### 5.3 性能优化
**后端优化**:
- [ ] 连接池
- [ ] 缓存策略
- [ ] 零拷贝优化
- [ ] 并发控制
- [ ] 内存优化

**前端优化**:
- [ ] 代码分割
- [ ] 懒加载
- [ ] 缓存策略
- [ ] 虚拟滚动
- [ ] Service Worker

### 5.4 部署支持
**容器化**:
- [ ] Dockerfile 多阶段构建
- [ ] docker-compose.yml
- [ ] 健康检查
- [ ] 配置管理

**Kubernetes**:
- [ ] Helm Chart
- [ ] 部署清单
- [ ] 服务配置
- [ ] Ingress 规则

**系统服务**:
- [ ] systemd 服务文件
- [ ] init 脚本
- [ ] 日志轮转
- [ ] 监控配置

### 5.5 文档和测试
**文档**:
- [ ] 用户手册
- [ ] API 文档
- [ ] 部署指南
- [ ] 开发指南
- [ ] FAQ

**测试**:
- [ ] E2E 测试 (Playwright)
- [ ] 性能测试
- [ ] 负载测试
- [ ] 安全测试
- [ ] 混沌测试

### 5.6 验收标准
- [ ] 支持 1000+ 并发连接
- [ ] 99.9% 可用性
- [ ] 响应时间 SLA
- [ ] 安全扫描通过
- [ ] 文档完整性

## 总体验收标准

### 功能完整性
- [ ] 所有核心功能实现
- [ ] 集成测试全部通过
- [ ] 用户场景覆盖

### 性能指标
- [ ] 启动时间 < 3s
- [ ] API P95 < 200ms
- [ ] 内存使用 < 512MB
- [ ] CPU 使用率 < 50%

### 质量标准
- [ ] 代码覆盖率 > 85%
- [ ] 无安全漏洞
- [ ] 文档完整
- [ ] 向后兼容