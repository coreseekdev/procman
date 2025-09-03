# Procman Project Links and References

## Reference Projects

### Process Management (refer/)

#### Goreman
- **GitHub**: https://github.com/mattn/goreman
- **Key File**: refer/goreman/main.go:139-177
- **Features**: RPC server, colored logging, process supervision
- **Implementation Details**:
  - Uses `github.com/joho/godotenv` for environment variables
  - RPC server on port 8555
  - Simple process lifecycle management

#### Exo
- **GitHub**: https://github.com/exo-exo/exo
- **Key Files**: refer/exo/gui/, refer/exo/pkg/
- **Features**: Web GUI, GraphQL API, Docker integration
- **Implementation Details**:
  - Svelte frontend with TypeScript
  - GraphQL API with subscriptions
  - Comprehensive process monitoring

#### Hivemind
- **GitHub**: https://github.com/DarthSim/hivemind
- **Key File**: refer/hivemind/procfile.go
- **Features**: Minimalist, fast, simple Procfile parsing
- **Implementation Details**:
  - Single binary with no dependencies
  - Basic process supervision
  - ANSI color support

### Web Terminal (refer_terminal/)

#### GoTTY
- **GitHub**: https://github.com/yudai/gotty
- **Key Files**: refer_terminal/gotty/server/, refer_terminal/gotty/backend/
- **Features**: Web terminal sharing, PTY bridge, authentication
- **Implementation Details**:
  - WebSocket bridge to PTY
  - xterm.js integration
  - Binary message protocol

#### WaveTerm
- **GitHub**: https://github.com/wavetermdev/waveterm
- **Key Files**: refer_terminal/waveterm/src/
- **Features**: AI-native, graphical capabilities, modern UI
- **Implementation Details**:
  - Electron + React
  - GPU-accelerated terminal
  - Advanced features (file preview, web browsing)

#### Super Terminal
- **GitHub**: https://github.com/raphael-bonna/super-terminal
- **Key Files**: refer_terminal/super-terminal/src/
- **Features**: Project organization, environment management
- **Implementation Details**:
  - Electron + TypeScript
  - Session restoration
  - Multi-shell support

#### xterm.js
- **GitHub**: https://github.com/xtermjs/xterm.js
- **Website**: https://xtermjs.org/
- **Key Files**: refer_terminal/xterm.js/src/
- **Features**: Terminal emulation, Unicode support, accessibility
- **Implementation Details**:
  - TypeScript implementation
  - WebGL rendering
  - Plugin system

## Key Technologies and Libraries

### Backend (Go)

#### Core Libraries
- **gorilla/mux**: https://github.com/gorilla/mux
  - HTTP router and dispatcher
  - Used in: GoTTY, Exo
  
- **gorilla/websocket**: https://github.com/gorilla/websocket
  - WebSocket library
  - Used in: GoTTY, WebTTY
  
- **creack/pty**: https://github.com/creack/pty
  - PTY handling in Go
  - Used in: GoTTY, most terminal projects
  
- **sirupsen/logrus**: https://github.com/sirupsen/logrus
  - Structured logging
  - Used in: Goreman, Exo
  
- **spf13/cobra**: https://github.com/spf13/cobra
  - CLI framework
  - Used in: Many Go CLI tools

#### Authentication
- **golang-jwt/jwt**: https://github.com/golang-jwt/jwt
  - JWT implementation
  - Standard for Go auth

#### Database
- **mattn/go-sqlite3**: https://github.com/mattn/go-sqlite3
  - SQLite driver
  - Good for embedded applications

### Frontend (React + TypeScript)

#### Core Libraries
- **React**: https://react.dev/
  - UI framework
  - Component-based architecture
  
- **xterm.js**: https://xtermjs.org/
  - Terminal emulation
  - Used in all web terminals
  
- **xterm-addon-fit**: https://github.com/xtermjs/xterm.js/tree/master/addons/xterm-addon-fit
  - Terminal resize support
  - Essential for responsive terminals

#### UI Libraries
- **Ant Design**: https://ant.design/
  - React UI components
  - Professional look and feel
  
- **Material-UI**: https://mui.com/
  - Alternative UI library
  - Good for consistent design

#### State Management
- **Zustand**: https://github.com/pmndrs/zustand
  - Lightweight state management
  - Simple API
  
- **Redux Toolkit**: https://redux-toolkit.js.org/
  - Full-featured state management
  - Good for complex apps

#### Communication
- **GraphQL**: https://graphql.org/
  - API query language
  - Used in Exo
  
- **Socket.io**: https://socket.io/
  - WebSocket library
  - Alternative to raw WebSockets

## Architecture Patterns

### Process Management Patterns

1. **Supervisor Pattern** (Goreman, Hivemind)
   - Central supervisor manages all processes
   - Simple and effective
   - Good for development

2. **Agent Pattern** (Exo)
   - Distributed agents on each machine
   - Central coordinator
   - Good for production

3. **Systemd Integration** (Procsd)
   - Leverage OS process manager
   - Production-ready
   - Platform-specific

### Terminal Patterns

1. **PTY Bridge Pattern** (GoTTY, WebSSH)
   - Bridge PTY to WebSocket
   - Full terminal functionality
   - Requires backend process

2. **SSH Client Pattern** (WebSSH)
   - SSH client in browser
   - Remote access
   - Authentication complexity

3. **WebRTC Pattern** (WebTTY)
   - Peer-to-peer connection
   - No server proxy needed
   - Complex signaling

## Configuration Management

### Procfile Formats

1. **Standard Heroku Procfile**
   ```
   web: bundle exec rails server
   worker: bundle exec sidekiq
   ```

2. **Extended Procfile (YAML)**
   ```yaml
   web:
     command: npm start
     type: service
     port: 3000
     env:
       NODE_ENV: development
   
   admin:
     type: link
     url: https://admin.example.com
     description: Admin dashboard
   ```

### Environment Variables

1. **.env Files** (Goreman, Honcho)
   ```
   PORT=3000
   DATABASE_URL=postgres://localhost/myapp
   ```

2. **Process-specific Env** (Exo)
   ```yaml
   processes:
     web:
       env:
         PORT: 3000
         RAILS_ENV: development
   ```

## Deployment Patterns

### Container-based Deployment
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o procman ./cmd/procman

FROM alpine:latest
RUN apk --no-cache add ca-certificates bash
WORKDIR /root/
COPY --from=builder /app/procman .
COPY --from=builder /app/web ./web
EXPOSE 8080
CMD ["./procman"]
```

### Systemd Service
```ini
[Unit]
Description=Procman Process Manager
After=network.target

[Service]
Type=simple
User=procman
WorkingDirectory=/opt/procman
ExecStart=/opt/procman/procman
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

## Testing Strategies

### Unit Testing
- Go: testing package, testify
- React: Jest, React Testing Library

### Integration Testing
- Test process lifecycle
- Test API endpoints
- Test WebSocket connections

### E2E Testing
- Cypress or Playwright
- Test full user flows
- Test browser compatibility

## Performance Considerations

### Process Management
- Limit concurrent processes
- Monitor resource usage
- Implement process pools

### WebSocket Optimization
- Use binary protocols
- Implement message batching
- Handle connection pooling

### Log Management
- Compress old logs
- Implement log rotation
- Use efficient storage formats

## Security Best Practices

### Authentication
- Use JWT with short expiration
- Implement refresh tokens
- Use HTTPS everywhere

### Process Isolation
- Run as non-root user
- Use Linux namespaces
- Implement resource limits

### Input Validation
- Sanitize all inputs
- Validate command parameters
- Prevent command injection

## Monitoring and Observability

### Metrics Collection
- Prometheus integration
- Process metrics (CPU, memory)
- API metrics
- Error tracking

### Logging
- Structured logging
- Log aggregation (ELK stack)
- Correlation IDs
- Audit trails

### Health Checks
- Process health monitoring
- Dependency health checks
- Storage health checks