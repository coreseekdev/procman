# Procman Implementation Path: Simple to Complex

## Overview
This document outlines a step-by-step implementation approach, starting with a minimal viable product and progressively adding complexity.

## Step 1: Basic Process Manager (MVP)

### Goal
Create a command-line tool that can parse a Procfile and manage processes.

### Components to Build

#### 1.1 Procfile Parser
```go
// pkg/procfile/parser.go
type Procfile struct {
    Entries map[string]ProcEntry
}

type ProcEntry struct {
    Name    string
    Command string
    Env     map[string]string
}
```

**Implementation Steps**:
1. Parse `name: command` format
2. Support environment variable substitution
3. Handle comments and empty lines
4. Validate commands exist

**Reference**: `refer/hivemind/procfile.go`

#### 1.2 Process Runner
```go
// pkg/process/runner.go
type ProcessRunner struct {
    cmd     *exec.Cmd
    pty     *os.File
    logFile *os.File
}

func (r *ProcessRunner) Start() error
func (r *ProcessRunner) Stop() error
func (r *ProcessRunner) Status() ProcessStatus
```

**Implementation Steps**:
1. Use `os/exec` for basic process execution
2. Add PTY support for terminal apps
3. Capture stdout/stderr to files
4. Handle process signals gracefully

**Reference**: `refer/goreman/proc.go`

#### 1.3 Process Manager
```go
// pkg/manager/manager.go
type ProcessManager struct {
    processes map[string]*ProcessRunner
    procfile  *procfile.Procfile
    logger    *log.Logger
}

func (m *ProcessManager) StartAll() error
func (m *ProcessManager) StartProcess(name string) error
func (m *ProcessManager) StopProcess(name string) error
```

**Implementation Steps**:
1. Manage multiple processes
2. Track process status
3. Handle dependencies
4. Implement restart on crash

**Verification**:
- [ ] Can start a simple Node.js server
- [ ] Process status is tracked correctly
- [ ] Logs are written to files
- [ ] Ctrl+C stops all processes

## Step 2: Web API Layer

### Goal
Add HTTP API for remote control and monitoring.

### Components to Build

#### 2.1 HTTP Server
```go
// cmd/server/main.go
type Server struct {
    manager *manager.ProcessManager
    router  *mux.Router
}

func (s *Server) Start(port int) error
```

**Implementation Steps**:
1. Create REST endpoints:
   - GET /api/services - List all services
   - POST /api/services/:name/start - Start service
   - POST /api/services/:name/stop - Stop service
   - GET /api/services/:name/logs - Stream logs

**Reference**: `refer/exo/pkg/api/`

#### 2.2 WebSocket Support
```go
// pkg/websocket/hub.go
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}

func (h *Hub) run()
```

**Implementation Steps**:
1. Create WebSocket hub for log streaming
2. Connect process output to WebSocket
3. Handle client connections/disconnections
4. Add authentication middleware

**Reference**: `refer_terminal/gotty/server/websocket.go`

#### 2.3 Basic Web UI
```typescript
// src/App.tsx
function App() {
  const [services, setServices] = useState<Service[]>([]);
  
  return (
    <div>
      <ServiceList services={services} />
      <LogViewer serviceId={selectedService} />
    </div>
  );
}
```

**Implementation Steps**:
1. Create React app with Vite
2. Fetch services from API
3. Display service status
4. Show real-time logs via WebSocket

**Verification**:
- [ ] API endpoints return correct data
- [ ] WebSocket connects and streams logs
- [ ] UI updates in real-time
- [ ] Start/stop buttons work

## Step 3: Web Terminal Integration

### Goal
Add web shell functionality for ad-hoc command execution.

### Components to Build

#### 3.1 Terminal Backend
```go
// pkg/terminal/terminal.go
type Terminal struct {
    pty     *os.File
    session *TerminalSession
    wsConn  *websocket.Conn
}

func NewTerminal(cols, rows uint16) (*Terminal, error)
func (t *Terminal) Start() error
func (t *Terminal) Write(data []byte) error
func (t *Terminal) Resize(cols, rows uint16) error
```

**Implementation Steps**:
1. Create PTY for shell session
2. Bridge PTY to WebSocket
3. Handle terminal resize
4. Support multiple concurrent sessions

**Reference**: `refer_terminal/gotty/backend/localcommand/`

#### 3.2 Terminal Frontend
```typescript
// src/components/Terminal.tsx
import { Terminal as XTerm } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';

function Terminal() {
  const terminalRef = useRef<HTMLDivElement>(null);
  const [ws, setWs] = useState<WebSocket>();
  
  useEffect(() => {
    const term = new XTerm();
    const fitAddon = new FitAddon();
    term.loadAddon(fitAddon);
    
    // Setup WebSocket and event handlers
  }, []);
}
```

**Implementation Steps**:
1. Integrate xterm.js
2. Connect to WebSocket backend
3. Handle terminal input/output
4. Add resize support
5. Implement multiple tabs

**Reference**: `refer_terminal/gotty/js/src/gotty.ts`

#### 3.3 Session Management
```go
// pkg/session/manager.go
type SessionManager struct {
    sessions map[string]*TerminalSession
    mutex    sync.RWMutex
}

func (m *SessionManager) CreateSession(userID string) (*TerminalSession, error)
func (m *SessionManager) GetSession(id string) (*TerminalSession, error)
func (m *SessionManager) Cleanup()
```

**Implementation Steps**:
1. Track active terminal sessions
2. Handle session lifecycle
3. Implement session timeout
4. Add session persistence

**Verification**:
- [ ] Can open terminal in browser
- [ ] Commands execute and output shows
- [ ] Multiple terminals work independently
- [ ] Terminal resizes properly

## Step 4: Advanced Features

### Goal
Add log playback, hotkeys, and extended Procfile support.

#### 4.1 Log Storage and Playback
```go
// pkg/log/storage.go
type LogStorage struct {
    basePath string
    index    *LogIndex
}

func (s *LogStorage) WriteEntry(entry *LogEntry) error
func (s *LogStorage) Query(service string, start, end time.Time) ([]*LogEntry, error)
```

**Implementation Steps**:
1. Structured log storage (JSONL format)
2. Build index for fast queries
3. Implement time-based playback
4. Add speed controls
5. Support filtering and search

#### 4.2 Global Hotkeys
```typescript
// src/hooks/useHotkeys.ts
function useHotkeys(hotkeyMap: Record<string, () => void>) {
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      // Check for hotkey combinations
      // Execute callback
    };
    
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [hotkeyMap]);
}
```

**Implementation Steps**:
1. Register global keyboard listeners
2. Support configurable hotkeys
3. Add visual mode indicator
4. Handle conflicts with browser shortcuts
5. Implement command palette

#### 4.3 Extended Procfile
```yaml
# Extended Procfile format
web: npm start
  type: service
  port: 3000
  env:
    NODE_ENV: development
    
admin:
  type: link
  url: https://admin.example.com
  description: Admin dashboard
```

**Implementation Steps**:
1. Extend parser to support YAML
2. Add metadata support
3. Implement URL entry type
4. Add dynamic reloading
5. Create categorization UI

**Verification**:
- [ ] Can replay historical logs with controls
- [ ] Global hotkeys activate command mode
- [ ] Extended Procfile parses correctly
- [ ] URL entries show as links in UI

## Step 5: Production Features

### Goal
Add security, monitoring, and deployment features.

#### 5.1 Security Hardening
```go
// pkg/auth/auth.go
type Authenticator struct {
    jwtSecret   []byte
    users       map[string]User
    sessions    map[string]Session
}

func (a *Authenticator) Authenticate(username, password string) (string, error)
func (a *Authenticator) ValidateToken(token string) (*Claims, error)
```

**Implementation Steps**:
1. Implement JWT authentication
2. Add role-based access control
3. Secure WebSocket connections
4. Add rate limiting
5. Implement CORS properly

#### 5.2 Monitoring and Metrics
```go
// pkg/metrics/collector.go
type Collector struct {
    processStats map[string]*ProcessStats
    systemStats  *SystemStats
}

func (c *Collector) Collect() error
func (c *Collector) ExportPrometheus() []byte
```

**Implementation Steps**:
1. Collect process metrics
2. Track system resource usage
3. Expose Prometheus metrics
4. Add health check endpoints
5. Create monitoring dashboard

#### 5.3 Deployment Support
```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o procman ./cmd/procman

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/procman .
COPY --from=builder /app/web ./web
CMD ["./procman"]
```

**Implementation Steps**:
1. Create Docker image
2. Add Helm chart for Kubernetes
3. Write systemd service file
4. Create production configuration
5. Add backup and restore scripts

## Testing Strategy

### Unit Tests
```go
// pkg/procfile/parser_test.go
func TestParseProcfile(t *testing.T) {
    tests := []struct {
        name    string
        content string
        want    *Procfile
        wantErr bool
    }{
        // Test cases
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ParseProcfile(strings.NewReader(tt.content))
            // Assertions
        })
    }
}
```

### Integration Tests
```go
// integration/procman_test.go
func TestProcessLifecycle(t *testing.T) {
    // Start procman server
    // Create test Procfile
    // Start process via API
    // Verify status
    // Stop process
    // Verify logs
}
```

### E2E Tests
```typescript
// e2e/terminal.spec.ts
test('can execute commands in web terminal', async ({ page }) => {
  await page.goto('/terminal');
  await page.locator('.xterm-viewport').click();
  await page.keyboard.type('echo "Hello World"');
  await page.keyboard.press('Enter');
  await expect(page.locator('.xterm-viewport')).toContainText('Hello World');
});
```

## Performance Considerations

### 1. Log Storage Optimization
- Use compression for old logs
- Implement log rotation
- Consider time-series database for large scale

### 2. WebSocket Optimization
- Use connection pooling
- Implement message batching
- Add binary protocol for efficiency

### 3. Process Management
- Limit concurrent processes
- Implement resource quotas
- Add process health checks

## Deployment Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Load Balancer │    │   Reverse Proxy │    │   Process Manager│
│     (Nginx)     │────│     (Nginx)     │────│    (Go App)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                       ┌─────────────────┐
                       │   Log Storage    │
                       │ (Filesystem/S3)  │
                       └─────────────────┘
```

## Rollout Plan

### Week 1-2: MVP
- Basic CLI tool
- Procfile parsing
- Process management

### Week 3-4: Web API
- REST API server
- Basic web UI
- Real-time logs

### Week 5-6: Web Terminal
- Terminal backend
- xterm.js integration
- Session management

### Week 7-8: Advanced Features
- Log playback
- Global hotkeys
- Extended Procfile

### Week 9-10: Production
- Security hardening
- Monitoring
- Deployment

This progressive approach ensures each step builds on the previous one, with working software at every stage.