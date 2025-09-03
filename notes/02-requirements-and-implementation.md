# Procman Requirements and Implementation Plan

## Core Requirements

### 1. Procfile Service Management
- **Parse Procfile**: Support standard Heroku Procfile format (`name: command`)
- **Start/Stop Services**: Individual and bulk service control
- **Service Status**: Real-time status monitoring (running, stopped, crashed)
- **Environment Variables**: Support for `.env` files and service-specific env vars
- **Port Management**: Automatic port assignment and conflict resolution
- **Process Dependencies**: Define and manage service startup order

### 2. Log Aggregation and Viewing
- **Log Collection**: Gather stdout/stderr from all processes
- **Log Storage**: Separate log files per process instance/startup
- **Log Viewing**: Real-time log streaming in web interface
- **Log Search**: Filter logs by process, time, or content
- **Log Playback**: Replay historical logs with timeline control
- **Log Export**: Download logs in various formats

### 3. Web Shell/Terminal
- **Multiple Terminals**: Support concurrent terminal sessions
- **Ad-hoc Commands**: Execute commands without Procfile entries
- **Terminal Sharing**: Share terminal sessions with team members
- **Session Persistence**: Restore terminal sessions after disconnect
- **Authentication**: Secure access to terminal sessions

### 4. Command Line Interface
- **Log Viewing**: View logs in terminal with color coding
- **Log Playback**: Replay logs with speed control
- **Service Control**: Start/stop services from CLI
- **Status Monitoring**: Real-time status updates
- **Remote Access**: Control services remotely

### 5. Global Hotkeys
- **Quick Access**: Global keyboard shortcuts to activate command mode
- **Customizable**: User-configurable hotkey combinations
- **Context Awareness**: Different hotkeys for different contexts
- **Visual Feedback**: UI indication when hotkey mode is active

### 6. Extended Procfile
- **URL Entries**: Support for URL entries as quick links
- **Categorization**: Group entries by type (service, link, etc.)
- **Metadata**: Additional configuration for each entry
- **Dynamic Loading**: Reload Procfile changes without restart

## Implementation Phases

### Phase 1: Core Process Manager (Week 1-2)
**Goal**: Basic Procfile parsing and process management

1. **Procfile Parser**
   - Parse `name: command` format
   - Support environment variable expansion
   - Validate command syntax

2. **Process Supervisor**
   - Start/stop individual processes
   - Monitor process status
   - Handle process exits and restarts

3. **Basic Logging**
   - Capture stdout/stderr
   - Write to log files with timestamps
   - Simple log rotation

4. **CLI Interface**
   - `procman start` - Start all services
   - `procman stop` - Stop all services
   - `procman status` - Show service status
   - `procman logs` - View logs

**Verification**:
- [ ] Can parse sample Procfile
- [ ] Can start a simple web server
- [ ] Logs are captured and stored
- [ ] CLI commands work as expected

### Phase 2: Web API and Basic UI (Week 3-4)
**Goal**: REST API and simple web interface for monitoring

1. **REST API Server**
   - Service endpoints (list, start, stop, status)
   - Log streaming endpoints
   - WebSocket for real-time updates

2. **Basic Web UI**
   - Service list with status
   - Real-time log viewer
   - Start/stop controls

3. **Authentication**
   - JWT-based authentication
   - User management
   - Session management

**Verification**:
- [ ] API endpoints respond correctly
- [ ] Web UI displays service status
- [ ] Logs stream in real-time
- [ ] Authentication works

### Phase 3: Web Terminal Integration (Week 5-6)
**Goal**: Web shell functionality with xterm.js

1. **Terminal Backend**
   - PTY handling for shell sessions
   - WebSocket bridge for terminal data
   - Session management

2. **Terminal Frontend**
   - xterm.js integration
   - Multiple terminal tabs
   - Terminal resizing and fit

3. **Security Features**
   - Command execution sandboxing
   - Session timeout
   - Access control

**Verification**:
- [ ] Can open terminal in browser
- [ ] Commands execute correctly
- [ ] Multiple terminals work
- [ ] Session isolation works

### Phase 4: Advanced Features (Week 7-8)
**Goal**: Log playback, hotkeys, and extended Procfile

1. **Log Playback System**
   - Log indexing and storage
   - Timeline controls
   - Speed adjustment
   - Jump to specific time

2. **Global Hotkeys**
   - Keyboard event handling
   - Hotkey registration system
   - Visual mode indicator
   - Configuration persistence

3. **Extended Procfile**
   - URL entry support
   - Metadata parsing
   - Dynamic reloading
   - Categorization UI

**Verification**:
- [ ] Can replay historical logs
- [ ] Hotkeys activate command mode
- [ ] URL entries appear in UI
- [ ] Procfile reloads without restart

### Phase 5: Polish and Production Readiness (Week 9-10)
**Goal**: Performance optimization, testing, documentation

1. **Performance Optimization**
   - Log storage optimization
   - WebSocket connection pooling
   - UI performance tuning

2. **Testing**
   - Unit tests for core components
   - Integration tests for API
   - E2E tests for UI

3. **Documentation**
   - User guide
   - API documentation
   - Deployment guide

4. **Deployment**
   - Docker containerization
   - Production configuration
   - Monitoring setup

**Verification**:
- [ ] Performance benchmarks meet targets
- [ ] All tests pass
- [ ] Documentation is complete
- [ ] Can deploy to production

## Technology Stack Details

### Backend (Go)
```go
// Core dependencies
github.com/gorilla/mux      // HTTP router
github.com/gorilla/websocket // WebSocket
github.com/creack/pty        // PTY handling
github.com/sirupsen/logrus   // Logging
github.com/spf13/cobra       // CLI framework
github.com/golang-jwt/jwt    // JWT authentication
```

### Frontend (React + TypeScript)
```json
{
  "dependencies": {
    "react": "^18.0.0",
    "xterm": "^5.0.0",
    "xterm-addon-fit": "^0.8.0",
    "antd": "^5.0.0",
    "axios": "^1.0.0",
    "zustand": "^4.0.0"
  }
}
```

### Data Models
```typescript
// Service
interface Service {
  id: string;
  name: string;
  command: string;
  status: 'running' | 'stopped' | 'crashed';
  port?: number;
  env: Record<string, string>;
  dependencies: string[];
  metadata: {
    type: 'service' | 'link';
    url?: string;
    [key: string]: any;
  };
}

// Log Entry
interface LogEntry {
  id: string;
  serviceId: string;
  timestamp: Date;
  stream: 'stdout' | 'stderr';
  content: string;
  sessionId: string; // For instance identification
}

// Terminal Session
interface TerminalSession {
  id: string;
  userId: string;
  created: Date;
  lastActive: Date;
  ptyPid: number;
  workingDirectory: string;
}
```

## Key Implementation Patterns

### 1. Process Management
```go
// Process supervisor pattern
type ProcessSupervisor struct {
    processes map[string]*Process
    procfile  *Procfile
    logger    *logrus.Logger
    events    chan ProcessEvent
}

func (s *ProcessSupervisor) Start(name string) error {
    // Start process with PTY
    // Monitor for changes
    // Broadcast events
}
```

### 2. Log Streaming
```typescript
// WebSocket log streaming
class LogStreamer {
  private ws: WebSocket;
  private listeners: Map<string, LogListener>;

  subscribe(serviceId: string, callback: LogCallback) {
    // Subscribe to service logs
    // Handle reconnection
    // Buffer messages during disconnect
  }
}
```

### 3. Terminal Session
```go
// Terminal session management
type TerminalManager struct {
    sessions map[string]*TerminalSession
    mutex    sync.RWMutex
}

func (m *TerminalManager) CreateSession(userId string) (*TerminalSession, error) {
    // Create PTY
    // Setup WebSocket handlers
    // Manage lifecycle
}
```

## Security Considerations

1. **Authentication**
   - JWT tokens with expiration
   - Refresh token rotation
   - Rate limiting on auth endpoints

2. **Authorization**
   - Role-based access control
   - Service-level permissions
   - Terminal access restrictions

3. **Process Isolation**
   - Run processes as non-root user
   - Limit process capabilities
   - Resource usage limits

4. **Input Validation**
   - Sanitize all inputs
   - Validate command parameters
   - Prevent command injection

## Monitoring and Metrics

1. **Process Metrics**
   - CPU and memory usage
   - Restart counts
   - Uptime tracking

2. **System Metrics**
   - WebSocket connections
   - API response times
   - Log storage usage

3. **Business Metrics**
   - Active users
   - Terminal sessions
   - Service usage patterns