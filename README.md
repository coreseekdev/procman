# Procman

A simple process manager with HTTP server capabilities.

## Features

- Cross-platform daemon support (Linux and Windows)
- HTTP server with fasthttp
- Configuration management
- PID file management
- Logging

## Building

```bash
# Build for current platform
go build -o procman ./cmd/procman

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o procman-linux ./cmd/procman

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o procman.exe ./cmd/procman
```

## Usage

### Start daemon
```bash
./procman start
./procman -port 8080 start
```

### Stop daemon
```bash
./procman stop
```

### Check status
```bash
./procman status
```

### Run in foreground (for debugging)
```bash
./procman run
```

### Configuration

You can specify configuration via:
- Command line flags
- Environment variables
- Config file

#### Environment Variables
- `PROCMAN_PORT` - Port to listen on (default: 8080)
- `PROCMAN_PID_FILE` - Path to PID file
- `PROCMAN_LOG_FILE` - Path to log file
- `PROCMAN_DATA_DIR` - Data directory path

#### Config File
Create a JSON config file (default: ~/.procman/config.json):
```json
{
  "port": 8080,
  "pid_file": "/path/to/pidfile",
  "log_file": "/path/to/logfile",
  "data_dir": "/path/to/datadir"
}
```

## Testing

After starting the daemon, you can test the HTTP server:
```bash
curl http://localhost:8080/
# Output: Hello World

curl http://localhost:8080/health
# Output: {"status": "healthy"}
```