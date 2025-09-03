# 技术规格说明

## 1. 数据结构设计

### 1.1 服务定义 (Service)
```go
type Service struct {
    ID           string            `json:"id"`
    Name         string            `json:"name"`
    Command      string            `json:"command"`
    Status       ServiceStatus     `json:"status"`
    Port         int               `json:"port,omitempty"`
    Env          map[string]string `json:"env"`
    Dependencies []string          `json:"dependencies"`
    Metadata     ServiceMetadata   `json:"metadata"`
    CreatedAt    time.Time         `json:"createdAt"`
    UpdatedAt    time.Time         `json:"updatedAt"`
}

type ServiceStatus string

const (
    StatusStopped    ServiceStatus = "stopped"
    StatusStarting   ServiceStatus = "starting"
    StatusRunning   ServiceStatus = "running"
    StatusStopping  ServiceStatus = "stopping"
    StatusCrashed   ServiceStatus = "crashed"
    StatusRestarting ServiceStatus = "restarting"
)

type ServiceMetadata struct {
    Type        string            `json:"type"`
    URL         string            `json:"url,omitempty"`
    Description string            `json:"description,omitempty"`
    Icon        string            `json:"icon,omitempty"`
    Tags        []string          `json:"tags,omitempty"`
    HealthCheck *HealthCheck      `json:"healthCheck,omitempty"`
    Custom      map[string]interface{} `json:"custom,omitempty"`
}

type HealthCheck struct {
    Path     string        `json:"path"`
    Interval time.Duration `json:"interval"`
    Timeout  time.Duration `json:"timeout"`
    Method   string        `json:"method"`
    Headers  map[string]string `json:"headers"`
}
```

### 1.2 日志条目 (LogEntry)
```go
type LogEntry struct {
    ID        string    `json:"id"`
    ServiceID string    `json:"serviceId"`
    SessionID string    `json:"sessionId"`
    Timestamp time.Time `json:"timestamp"`
    Stream    string    `json:"stream"` // stdout, stderr
    Content   string    `json:"content"`
    Level     LogLevel  `json:"level"`
    Tags      map[string]string `json:"tags,omitempty"`
}

type LogLevel int

const (
    LevelDebug LogLevel = iota
    LevelInfo
    LevelWarn
    LevelError
    LevelFatal
)
```

### 1.3 终端会话 (TerminalSession)
```go
type TerminalSession struct {
    ID           string    `json:"id"`
    UserID       string    `json:"userId"`
    PID          int       `json:"pid"`
    WorkingDir   string    `json:"workingDir"`
    Env          map[string]string `json:"env"`
    Size         TerminalSize `json:"size"`
    CreatedAt    time.Time `json:"createdAt"`
    LastActivity time.Time `json:"lastActivity"`
    Status       SessionStatus `json:"status"`
}

type TerminalSize struct {
    Cols uint16 `json:"cols"`
    Rows uint16 `json:"rows"`
}

type SessionStatus string

const (
    SessionActive   SessionStatus = "active"
    SessionInactive SessionStatus = "inactive"
    SessionClosed   SessionStatus = "closed"
)
```

### 1.4 配置结构 (Config)
```go
type Config struct {
    Server      ServerConfig      `json:"server" yaml:"server"`
    Procfile    ProcfileConfig    `json:"procfile" yaml:"procfile"`
    Logging     LoggingConfig     `json:"logging" yaml:"logging"`
    Terminal    TerminalConfig    `json:"terminal" yaml:"terminal"`
    Auth        AuthConfig        `json:"auth" yaml:"auth"`
    Storage     StorageConfig     `json:"storage" yaml:"storage"`
}

type ServerConfig struct {
    Port         int           `json:"port" yaml:"port"`
    Host         string        `json:"host" yaml:"host"`
    ReadTimeout  time.Duration `json:"readTimeout" yaml:"readTimeout"`
    WriteTimeout time.Duration `json:"writeTimeout" yaml:"writeTimeout"`
    IdleTimeout  time.Duration `json:"idleTimeout" yaml:"idleTimeout"`
    TLS          *TLSConfig    `json:"tls,omitempty" yaml:"tls,omitempty"`
}

type LoggingConfig struct {
    Level      string `json:"level" yaml:"level"`
    Format     string `json:"format" yaml:"format"`
    Output     string `json:"output" yaml:"output"`
    MaxSize    int    `json:"maxSize" yaml:"maxSize"`    // MB
    MaxBackups int    `json:"maxBackups" yaml:"maxBackups"`
    MaxAge     int    `json:"maxAge" yaml:"maxAge"`       // days
    Compress   bool   `json:"compress" yaml:"compress"`
}

type AuthConfig struct {
    Enabled    bool   `json:"enabled" yaml:"enabled"`
    UsersFile  string `json:"usersFile" yaml:"usersFile"`
    SessionTTL int    `json:"sessionTTL" yaml:"sessionTTL"` // minutes
}

type TerminalConfig struct {
    MaxSessions   int           `json:"maxSessions" yaml:"maxSessions"`
    Timeout       time.Duration `json:"timeout" yaml:"timeout"`
    Shell         string        `json:"shell" yaml:"shell"`
    AllowedUsers  []string      `json:"allowedUsers" yaml:"allowedUsers"`
}

type StorageConfig struct {
    DataDir     string `json:"dataDir" yaml:"dataDir"`
    LogDir      string `json:"logDir" yaml:"logDir"`
    UseSQLite   bool   `json:"useSQLite" yaml:"useSQLite"`
    DBPath      string `json:"dbPath" yaml:"dbPath"`
}
```

## 2. API 接口设计

### 2.1 服务管理 API
```go
// 获取所有服务
GET /api/v1/services
Response: {
    "data": []Service,
    "total": int
}

// 获取单个服务
GET /api/v1/services/{name}
Response: Service

// 启动服务
POST /api/v1/services/{name}/start
Request: {
    "env": map[string]string (optional)
}
Response: {
    "status": "starting",
    "message": string
}

// 停止服务
POST /api/v1/services/{name}/stop
Request: {
    "timeout": int (optional, seconds)
}
Response: {
    "status": "stopping",
    "message": string
}

// 重启服务
POST /api/v1/services/{name}/restart
Request: {
    "timeout": int (optional, seconds)
}
Response: {
    "status": "restarting",
    "message": string
}

// 获取服务状态
GET /api/v1/services/{name}/status
Response: {
    "status": ServiceStatus,
    "pid": int,
    "uptime": int,
    "restarts": int,
    "memory": int,
    "cpu": float64
}
```

### 2.2 日志 API
```go
// 获取服务日志
GET /api/v1/services/{name}/logs
Query: {
    "limit": int,
    "offset": int,
    "start": time,
    "end": time,
    "level": string,
    "stream": string
}
Response: {
    "data": []LogEntry,
    "total": int,
    "hasMore": bool
}

// 流式日志
GET /api/v1/services/{name}/logs/stream
Upgrade: WebSocket
Message: {
    "type": "log",
    "data": LogEntry
}

// 搜索日志
POST /api/v1/logs/search
Request: {
    "query": string,
    "services": []string,
    "start": time,
    "end": time,
    "level": string,
    "limit": int
}
Response: {
    "data": []LogEntry,
    "total": int
}
```

### 2.3 终端 API
```go
// 创建终端会话
POST /api/v1/terminals
Request: {
    "workingDir": string (optional),
    "env": map[string]string (optional)
}
Response: TerminalSession

// 获取终端会话列表
GET /api/v1/terminals
Response: {
    "data": []TerminalSession
}

// 连接到终端
GET /api/v1/terminals/{id}/ws
Upgrade: WebSocket

// 调整终端大小
POST /api/v1/terminals/{id}/resize
Request: TerminalSize

// 关闭终端会话
DELETE /api/v1/terminals/{id}
```

### 2.4 系统 API
```go
// 获取系统状态
GET /api/v1/system/status
Response: {
    "version": string,
    "uptime": int,
    "goroutines": int,
    "memory": {
        "allocated": int,
        "total": int,
        "sys": int
    },
    "services": {
        "total": int,
        "running": int,
        "stopped": int
    }
}

// 获取系统指标
GET /api/v1/system/metrics
Response: PrometheusMetrics

// 健康检查
GET /health
Response: {
    "status": "healthy",
    "timestamp": time,
    "checks": map[string]bool
}
```

## 3. WebSocket 协议

### 3.1 日志流协议
```typescript
type LogMessage = {
    type: 'log';
    data: LogEntry;
}

type LogSubscribeMessage = {
    type: 'subscribe';
    service: string;
    level?: LogLevel;
    since?: string; // ISO timestamp
}

type LogUnsubscribeMessage = {
    type: 'unsubscribe';
    service: string;
}
```

### 3.2 终端协议
```typescript
type TerminalInputMessage = {
    type: 'input';
    data: string; // Base64 encoded binary data
}

type TerminalOutputMessage = {
    type: 'output';
    data: string; // Base64 encoded binary data
}

type TerminalResizeMessage = {
    type: 'resize';
    cols: number;
    rows: number;
}

type TerminalPongMessage = {
    type: 'pong';
    timestamp: number;
}
```

### 3.3 事件广播
```typescript
type ServiceEventMessage = {
    type: 'service_event';
    event: 'started' | 'stopped' | 'crashed' | 'restarted';
    service: string;
    data: any;
}

type SystemEventMessage = {
    type: 'system_event';
    event: string;
    data: any;
}
```

## 4. 数据库 Schema (SQLite)

### 4.1 服务表
```sql
CREATE TABLE services (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    command TEXT NOT NULL,
    status TEXT NOT NULL,
    port INTEGER,
    dependencies TEXT, -- JSON
    metadata TEXT,    -- JSON
    created_at DATETIME,
    updated_at DATETIME
);
```

### 4.2 日志索引表
```sql
CREATE TABLE log_entries (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL,
    session_id TEXT,
    timestamp DATETIME NOT NULL,
    stream TEXT NOT NULL,
    level INTEGER NOT NULL,
    content TEXT,
    tags TEXT, -- JSON
    file_path TEXT,
    file_offset INTEGER,
    
    INDEX idx_service_time (service_id, timestamp),
    INDEX idx_level (level),
    INDEX idx_session (session_id)
);
```

### 4.3 会话表
```sql
CREATE TABLE terminal_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT,
    pid INTEGER,
    working_dir TEXT,
    env TEXT, -- JSON
    size TEXT, -- JSON
    created_at DATETIME,
    last_activity DATETIME,
    status TEXT
);
```

### 4.4 用户认证（文件存储）
用户认证使用简单的文件存储机制：

```
~/.procman/users.txt (每行一个用户名)
admin
developer
viewer
```

无需密码验证，仅验证用户名是否存在。

## 5. 前端组件架构

### 5.1 页面组件
```
src/
├── pages/
│   ├── Dashboard/
│   │   ├── Dashboard.tsx
│   │   └── components/
│   ├── Services/
│   │   ├── Services.tsx
│   │   ├── ServiceDetail.tsx
│   │   └── components/
│   │       ├── ServiceCard.tsx
│   │       ├── ServiceControls.tsx
│   │       └── ServiceLogs.tsx
│   ├── Terminal/
│   │   ├── Terminal.tsx
│   │   └── components/
│   │       ├── TerminalTabs.tsx
│   │       ├── TerminalSession.tsx
│   │       └── TerminalSettings.tsx
│   ├── Logs/
│   │   ├── Logs.tsx
│   │   ├── LogSearch.tsx
│   │   └── LogPlayback.tsx
│   └── Settings/
│       ├── Settings.tsx
│       └── components/
├── components/
│   ├── Layout/
│   │   ├── MainLayout.tsx
│   │   ├── Sidebar.tsx
│   │   └── Header.tsx
│   ├── Common/
│   │   ├── StatusIndicator.tsx
│   │   ├── LogViewer.tsx
│   │   └── Loading.tsx
│   └── Terminal/
│       ├── XTermWrapper.tsx
│       └── TerminalThemeProvider.tsx
└── hooks/
    ├── useWebSocket.ts
    ├── useServices.ts
    ├── useLogs.ts
    └── useHotkeys.ts
```

### 5.2 状态管理 (Zustand)
```typescript
interface AppState {
  // 服务状态
  services: Record<string, Service>;
  servicesLoading: boolean;
  fetchServices: () => Promise<void>;
  
  // 日志状态
  logs: Record<string, LogEntry[]>;
  logSubscriptions: Set<string>;
  
  // 终端状态
  terminals: Record<string, TerminalSession>;
  activeTerminal: string | null;
  
  // UI 状态
  sidebarCollapsed: boolean;
  theme: 'light' | 'dark';
  commandPaletteOpen: boolean;
}
```

## 6. 错误处理

### 6.1 错误类型
```go
type ErrorCode string

const (
    ErrServiceNotFound    ErrorCode = "SERVICE_NOT_FOUND"
    ErrServiceRunning     ErrorCode = "SERVICE_ALREADY_RUNNING"
    ErrInvalidCommand     ErrorCode = "INVALID_COMMAND"
    ErrPortConflict       ErrorCode = "PORT_CONFLICT"
    ErrPermissionDenied   ErrorCode = "PERMISSION_DENIED"
    ErrTimeout           ErrorCode = "TIMEOUT"
    ErrInternal          ErrorCode = "INTERNAL_ERROR"
)

type APIError struct {
    Code    ErrorCode `json:"code"`
    Message string    `json:"message"`
    Details interface{} `json:"details,omitempty"`
}
```

### 6.2 错误响应格式
```json
{
    "error": {
        "code": "SERVICE_NOT_FOUND",
        "message": "Service 'web' not found",
        "details": {
            "service": "web"
        }
    },
    "timestamp": "2024-01-01T00:00:00Z"
}
```

## 7. 性能考虑

### 7.1 缓存策略
- 服务列表: 30秒缓存
- 日志索引: 查询结果缓存 5分钟
- 静态资源: 永久缓存 (带版本)

### 7.2 限流配置
- API: 1000 requests/minute
- WebSocket: 100 messages/second
- 登录: 5 attempts/minute

### 7.3 资源限制
- 单个日志文件: 100MB
- 并发终端: 20 sessions/user
- WebSocket 连接: 1000 total