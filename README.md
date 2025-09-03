# Procman

A modern process manager with web interface, real-time monitoring, and comprehensive user management.

## Features

- **Process Management**: Start, stop, monitor, and restart processes
- **Web Interface**: React-based dashboard with real-time updates
- **Terminal Access**: Web-based terminal with multi-tab support
- **Log Management**: Real-time log streaming and filtering
- **User Management**: Role-based access control (admin, user, viewer)
- **Health Checks**: Automatic process health monitoring
- **WebSocket Support**: Real-time communication
- **Cross-platform**: Linux and Windows support
- **RESTful API**: Complete HTTP API for all operations

## Prerequisites

- Go 1.23 or later
- Node.js 18 or later (for frontend development)

## Building

### Backend

```bash
# Clone the repository
git clone <repository-url>
cd procman

# Build for current platform
go build -o procman ./cmd/procman

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o procman-linux ./cmd/procman

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o procman.exe ./cmd/procman

# Or use the build script
./build.sh
```

### Frontend

```bash
# Navigate to web directory
cd web

# Install dependencies
npm install

# Build for production
npm run build

# Start development server
npm run dev
```

## Running

### Quick Start

1. **Start the server**:
```bash
# Run in foreground (recommended for first time)
./procman run

# Or start as daemon
./procman start
```

2. **Access the web interface**:
   - Open your browser and go to `http://localhost:8080`
   - Default login: username `admin`, password `secret`

### Command Line Options

```bash
# Start with custom port
./procman -port 9090 run

# Start with custom data directory
./procman -data-dir /path/to/data run

# Start as daemon
./procman start

# Stop daemon
./procman stop

# Check status
./procman status

# Show help
./procman --help
```

### Daemon Mode

```bash
# Start in background
./procman start

# Stop the daemon
./procman stop

# Check if running
./procman status

# Restart daemon
./procman restart
```

### Foreground Mode (for development)

```bash
# Run in foreground with logging
./procman run

# Run with verbose logging
./procman -v run
```

### Configuration

Configuration can be specified via (in order of precedence):

1. Command line flags
2. Environment variables
3. Configuration file

#### Command Line Flags
```bash
./procman -port 8080 -data-dir /path/to/data run
```

#### Environment Variables
- `PROCMAN_PORT` - HTTP server port (default: 8080)
- `PROCMAN_DATA_DIR` - Data directory path (default: ~/.procman)
- `PROCMAN_PID_FILE` - PID file path
- `PROCMAN_LOG_FILE` - Log file path

#### Configuration File
Create a JSON config file at `~/.procman/config.json`:

```json
{
  "server": {
    "port": 8080
  },
  "storage": {
    "dataDir": "/path/to/data"
  },
  "logging": {
    "level": "info",
    "output": "stdout"
  },
  "terminal": {
    "maxSessions": 10,
    "shell": "/bin/bash"
  }
}
```

## Web Interface

### Accessing the Web UI

After starting the server:
1. Open your browser
2. Navigate to `http://localhost:8080`
3. Login with default credentials:
   - Username: `admin`
   - Password: `secret`

### Features

- **Dashboard**: System overview and statistics
- **Service Manager**: Process management with real-time monitoring
- **Terminal**: Web-based terminal with multiple tabs
- **Logs**: Real-time log viewing and filtering
- **User Management** (Admin only): Create and manage users
- **Settings**: Configure application preferences

### User Roles

- **Admin**: Full access to all features including user management
- **User**: Can manage processes and view logs
- **Viewer**: Read-only access to dashboard and logs

## API Documentation

### Authentication

All API endpoints (except login) require JWT authentication:

```bash
# Login to get token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"secret"}'

# Response
{
  "token": "jwt-token-here",
  "user": {
    "id": "admin-001",
    "username": "admin",
    "role": "admin"
  }
}
```

### Using the Token

```bash
# Include token in subsequent requests
curl -H "Authorization: Bearer jwt-token-here" \
  http://localhost:8080/api/v1/processes
```

### Endpoints

- `GET /api/v1/processes` - List all processes
- `POST /api/v1/processes/:id/start` - Start a process
- `POST /api/v1/processes/:id/stop` - Stop a process
- `GET /api/v1/processes/:id/logs` - Get process logs
- `GET /api/v1/terminal/sessions` - List terminal sessions
- `POST /api/v1/terminal/sessions` - Create new terminal session
- `GET /api/v1/admin/users` - List users (admin only)
- `POST /api/v1/admin/users` - Create user (admin only)

## Testing

After starting the daemon, you can test the HTTP server:
```bash
curl http://localhost:8080/
# Output: Hello World

curl http://localhost:8080/health
# Output: {"status": "healthy"}
```