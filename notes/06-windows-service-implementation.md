# Windows Service Implementation for Procman

## Overview
在 Windows 上实现守护进程功能与 Linux 不同，需要使用 Windows Service 机制。以下是几种实现方案。

## 方案一：Windows Native Service (推荐)

### 实现步骤

#### 1. 使用 Go 的 `golang.org/x/sys/windows/svc` 包

```go
// pkg/service/windows.go
package service

import (
    "golang.org/x/sys/windows/svc"
    "golang.org/x/sys/windows/svc/debug"
    "golang.org/x/sys/windows/svc/eventlog"
)

var elog debug.Log

type myservice struct{}

func (m *myservice) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (ssec bool, errno uint32) {
    const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPauseAndContinue
    changes <- svc.Status{State: svc.StartPending}
    
    // 启动 Procman 主逻辑
    go startProcman()
    
    changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
loop:
    for {
        select {
        case c := <-r:
            switch c.Cmd {
            case svc.Interrogate:
                changes <- c.CurrentStatus
            case svc.Stop, svc.Shutdown:
                changes <- svc.Status{State: svc.StopPending}
                stopProcman()
                break loop
            case svc.Pause:
                changes <- svc.Status{State: svc.Paused, Accepts: cmdsAccepted}
            case svc.Continue:
                changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
            default:
                elog.Error(1, fmt.Sprintf("unexpected control request #%d", c))
            }
        }
    }
    changes <- svc.Status{State: svc.Stopped}
    return false, 0
}

func startProcman() {
    // 启动 Procman 的实际逻辑
    // 启动 Process Manager
    // 启动 Web 服务器
    // 启动 WebSocket 服务
}

func stopProcman() {
    // 停止所有服务
    // 清理资源
}

func installService(name, desc, exePath string) error {
    // 安装服务
}

func removeService(name string) error {
    // 移除服务
}
```

#### 2. 主程序修改

```go
// cmd/procman/main.go
package main

import (
    "flag"
    "fmt"
    "os"
    "path/filepath"
    
    "github.com/your-org/procman/pkg/service"
    "golang.org/x/sys/windows/svc/mgr"
)

func main() {
    flag.Parse()
    
    if len(os.Args) < 2 {
        usage()
        return
    }
    
    cmd := os.Args[1]
    switch cmd {
    case "install":
        installService()
    case "remove":
        removeService()
    case "start":
        startService()
    case "stop":
        stopService()
    case "debug":
        runDebug()
    case "service":
        runService()
    default:
        usage()
    }
}

func installService() {
    exePath, err := os.Executable()
    if err != nil {
        fmt.Printf("Failed to get executable path: %v\n", err)
        os.Exit(1)
    }
    
    err = service.Install("Procman", "Procman Process Manager", exePath+" service")
    if err != nil {
        fmt.Printf("Failed to install service: %v\n", err)
        os.Exit(1)
    }
    
    fmt.Println("Service installed successfully")
}

func runService() {
    // 以服务模式运行
    err := svc.Run("Procman", &service.Myservice{})
    if err != nil {
        elog.Error(1, fmt.Sprintf("svc.Run failed: %v", err))
    }
}
```

## 方案二：使用 NSSM (Non-Sucking Service Manager)

### 1. 下载 NSSM
从 https://nssm.cc/download 下载对应版本的 NSSM

### 2. 创建安装脚本

```powershell
# install-service.ps1
$nssmPath = "C:\tools\nssm\nssm.exe"
$procmanPath = "C:\path\to\procman.exe"
$serviceName = "Procman"

# 安装服务
& $nssmPath install $serviceName $procmanPath

# 设置服务参数
& $nssmPath set $serviceName AppDirectory "C:\path\to\procman"
& $nssmPath set $serviceName AppEnvironmentExtra "PROCMAN_ENV=production"
& $nssmPath set $serviceName AppStdout "C:\logs\procman\stdout.log"
& $nssmPath set $serviceName AppStderr "C:\logs\procman\stderr.log"

# 设置服务自动启动
& $nssmPath set $serviceName Start SERVICE_AUTO_START

# 启动服务
& $nssmPath start $serviceName
```

## 方案三：使用 winsw (Windows Service Wrapper)

### 1. 下载 winsw
从 https://github.com/winsw/winsw 下载

### 2. 创建配置文件

```xml
<!-- procman.xml -->
<service>
    <id>procman</id>
    <name>Procman Service</name>
    <description>Procman Process Manager Service</description>
    <executable>procman.exe</executable>
    <arguments>run</arguments>
    <logmode>rotate</logmode>
    <env name="PROCMAN_HOME" value="%BASE%"/>
    <workingdirectory>%BASE%</workingdirectory>
    <onfailure action="restart" delay="10 sec"/>
</service>
```

### 3. 安装脚本

```batch
@echo off
REM install.bat
winsw.exe install procman.xml
net start procman
```

## 方案四：后台进程模式 (简单方案)

如果不需要真正的 Windows Service，可以使用以下方法：

```go
// cmd/procman/background.go
package main

import (
    "os"
    "os/exec"
    "syscall"
)

func runInBackground() {
    // 获取当前可执行文件路径
    exePath, err := os.Executable()
    if err != nil {
        return
    }
    
    // 创建新进程
    cmd := exec.Command(exePath, "daemon")
    cmd.SysProcAttr = &syscall.SysProcAttr{
        CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
    }
    
    // 启动进程但不等待
    err = cmd.Start()
    if err != nil {
        return
    }
    
    // 主进程退出
    os.Exit(0)
}

func runDaemon() {
    // 后台运行逻辑
    // 可以创建一个控制台窗口隐藏
    // 或者使用 Windows Job API
}
```

## 推荐方案

对于生产环境，推荐使用 **方案一：Windows Native Service**，因为：

1. **原生支持**：使用 Windows API，最稳定可靠
2. **完全控制**：可以处理所有服务事件（启动、停止、暂停等）
3. **系统集成**：与 Windows 服务管理器完全集成
4. **无需依赖**：不需要第三方工具

## 实现建议

1. **开发阶段**：使用 `procman debug` 模式运行，便于调试
2. **生产环境**：安装为 Windows Service
3. **日志管理**：将日志输出到 Windows 事件日志或文件
4. **配置管理**：将配置文件放在标准位置（如 `%ProgramData%\procman\`）

## 命令行接口设计

```bash
# 安装服务
procman service install

# 启动服务
procman service start

# 停止服务
procman service stop

# 查看状态
procman service status

# 卸载服务
procman service remove

# 调试模式（前台运行）
procman debug

# 直接运行（非服务模式）
procman run
```

## 注意事项

1. **权限问题**：安装服务需要管理员权限
2. **防火墙**：如果使用 Web 界面，需要配置防火墙规则
3. **账户权限**：服务运行账户需要有足够的权限启动子进程
4. **会话隔离**：Windows 服务运行在 Session 0，无法访问用户界面