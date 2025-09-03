package procfile

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ProcEntry 表示 Procfile 中的一个条目
type ProcEntry struct {
	Name     string            // 进程名称
	Command  string            // 执行命令
	Env      map[string]string // 环境变量
	Port     int               // 端口号
	Depends  []string          // 依赖的服务
	Health   *HealthCheck      // 健康检查配置
	Line     int               // 在文件中的行号
	Scale    int               // 进程数量（根据名称约定）
}

// HealthCheck 健康检查配置
type HealthCheck struct {
	Path     string // 检查路径
	Interval string // 检查间隔
	Timeout  string // 超时时间
	Retries  int    // 重试次数
}

// Procfile 表示解析后的 Procfile
type Procfile struct {
	Entries map[string]*ProcEntry // 所有服务条目
	Raw     string                // 原始内容
	Path    string                // 文件路径
}

// New 创建一个新的空 Procfile
func New() *Procfile {
	return &Procfile{
		Entries: make(map[string]*ProcEntry),
	}
}

// Parse 解析 Procfile 文件
func Parse(path string) (*Procfile, error) {
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("procfile not found: %s", path)
	}

	// 读取文件内容
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read procfile: %w", err)
	}

	procfile := &Procfile{
		Entries: make(map[string]*ProcEntry),
		Raw:     string(content),
		Path:    path,
	}

	// 解析内容
	if err := procfile.parseContent(string(content)); err != nil {
		return nil, err
	}

	return procfile, nil
}

// ParseString 从字符串解析 Procfile
func ParseString(content string) (*Procfile, error) {
	procfile := &Procfile{
		Entries: make(map[string]*ProcEntry),
		Raw:     content,
	}

	if err := procfile.parseContent(content); err != nil {
		return nil, err
	}

	return procfile, nil
}

// parseContent 解析 Procfile 内容
func (p *Procfile) parseContent(content string) error {
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0
	
	// 预编译正则表达式
	entryPattern := regexp.MustCompile(`^([a-zA-Z0-9_-]+):\s*(.+)$`)
	commentPattern := regexp.MustCompile(`^\s*#`)
	emptyPattern := regexp.MustCompile(`^\s*$`)

	var entries []*ProcEntry

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// 跳过注释和空行
		if commentPattern.MatchString(line) || emptyPattern.MatchString(line) {
			continue
		}

		// 检查是否是条目
		if matches := entryPattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			command := strings.TrimSpace(matches[2])
			
			// 创建条目
			entry := &ProcEntry{
				Name:    name,
				Command: command,
				Env:     make(map[string]string),
				Line:    lineNum,
			}
			
			// 处理进程数量约定
			if strings.HasSuffix(name, "-") {
				entry.Scale = 2 // 默认2个实例
			} else {
				entry.Scale = 1 // 单实例
			}
			
			// 检查行尾是否有注释指令
			if commentIdx := strings.Index(line, "#"); commentIdx > 0 {
				commentPart := line[commentIdx:]
				// 移除开头的 # 号
				if strings.HasPrefix(commentPart, "#") {
					commentPart = strings.TrimSpace(commentPart[1:])
				}
				
				// 特殊处理 health 指令，因为它内部包含逗号
				var directives []string
				
				if strings.Contains(commentPart, "health:") {
					// 找到 health: 的位置
					healthIdx := strings.Index(commentPart, "health:")
					if healthIdx >= 0 {
						// 提取 health 前面的部分
						if healthIdx > 0 {
							beforeHealth := strings.TrimSpace(commentPart[:healthIdx])
							if beforeHealth != "" {
								directives = append(directives, beforeHealth)
							}
						}
						// 提取 health 指令及其所有值
						healthPart := strings.TrimSpace(commentPart[healthIdx:])
						directives = append(directives, healthPart)
					}
				} else {
					// 处理普通指令，用逗号分隔
					parts := strings.Split(commentPart, ",")
					var currentDirective strings.Builder
					
					for i, part := range parts {
						part = strings.TrimSpace(part)
						if i == 0 {
							currentDirective.WriteString(part)
						} else {
							// 如果当前部分包含冒号，那么这是一个新的指令
							if strings.Contains(part, ":") {
								directives = append(directives, currentDirective.String())
								currentDirective.Reset()
								currentDirective.WriteString(part)
							} else {
								// 否则，这是前一个指令值的延续
								currentDirective.WriteString(",")
								currentDirective.WriteString(part)
							}
						}
					}
					// 添加最后一个指令
					if currentDirective.Len() > 0 {
						directives = append(directives, currentDirective.String())
					}
				}
				
				// 解析每个指令
				for _, directive := range directives {
					directive = strings.TrimSpace(directive)
					if strings.Contains(directive, ":") {
						parts := strings.SplitN(directive, ":", 2)
						if len(parts) == 2 {
							key := strings.TrimSpace(parts[0])
							value := strings.TrimSpace(parts[1])
							
							switch key {
							case "port":
								if port, err := parsePort(value); err == nil {
									entry.Port = port
								}
							case "env":
								if envMap, err := parseEnv(value); err == nil {
									for k, v := range envMap {
										entry.Env[k] = v
									}
								}
							case "depends":
								entry.Depends = parseDepends(value)
							case "health":
								if health, err := parseHealth(value); err == nil {
									entry.Health = health
								}
							case "scale":
								if scale, err := parseScale(value); err == nil {
									entry.Scale = scale
								}
							}
						}
					}
				}
			}
			
			entries = append(entries, entry)
		}
	}

	// 检查重复的进程名
	names := make(map[string]bool)
	for _, entry := range entries {
		baseName := strings.TrimSuffix(entry.Name, "-")
		if names[baseName] {
			return fmt.Errorf("duplicate process name: %s", baseName)
		}
		names[baseName] = true
		p.Entries[entry.Name] = entry
	}

	return scanner.Err()
}

// parsePort 解析端口号
func parsePort(s string) (int, error) {
	var port int
	_, err := fmt.Sscanf(s, "%d", &port)
	return port, err
}

// parseEnv 解析环境变量
func parseEnv(s string) (map[string]string, error) {
	env := make(map[string]string)
	
	pairs := strings.Split(s, ",")
	for _, pair := range pairs {
		kv := strings.SplitN(strings.TrimSpace(pair), "=", 2)
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])
			env[key] = value
		}
	}
	
	return env, nil
}

// parseDepends 解析依赖
func parseDepends(s string) []string {
	deps := strings.Split(s, ",")
	for i, dep := range deps {
		deps[i] = strings.TrimSpace(dep)
	}
	return deps
}

// parseHealth 解析健康检查配置
func parseHealth(s string) (*HealthCheck, error) {
	health := &HealthCheck{
		Retries:  3,
		Timeout:  "5s",
		Interval: "30s",
		Path:     "/health",
	}
	
	// 简单格式: path:/health,interval:30s
	pairs := strings.Split(s, ",")
	for _, pair := range pairs {
		kv := strings.SplitN(strings.TrimSpace(pair), ":", 2)
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])
			switch key {
			case "path":
				health.Path = value
			case "interval":
				health.Interval = value
			case "timeout":
				health.Timeout = value
			case "retries":
				if retries, err := parseScale(value); err == nil {
					health.Retries = retries
				}
			}
		}
	}
	
	return health, nil
}

// parseScale 解析进程数量
func parseScale(s string) (int, error) {
	var scale int
	_, err := fmt.Sscanf(s, "%d", &scale)
	if err != nil {
		return 1, err
	}
	if scale < 1 {
		scale = 1
	}
	return scale, nil
}

// GetEntry 获取指定的服务条目
func (p *Procfile) GetEntry(name string) (*ProcEntry, bool) {
	entry, exists := p.Entries[name]
	return entry, exists
}

// GetEntries 获取所有服务条目
func (p *Procfile) GetEntries() map[string]*ProcEntry {
	return p.Entries
}

// GetProcessNames 获取所有进程名（按字母顺序）
func (p *Procfile) GetProcessNames() []string {
	var names []string
	for name := range p.Entries {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Validate 验证 Procfile 配置
func (p *Procfile) Validate() error {
	if len(p.Entries) == 0 {
		return fmt.Errorf("no entries found in procfile")
	}

	// 检查循环依赖
	if err := p.checkCircularDependencies(); err != nil {
		return err
	}

	// 检查端口冲突
	if err := p.checkPortConflicts(); err != nil {
		return err
	}

	return nil
}

// checkCircularDependencies 检查循环依赖
func (p *Procfile) checkCircularDependencies() error {
	visited := make(map[string]bool)
	recursionStack := make(map[string]bool)

	var visit func(name string) error
	visit = func(name string) error {
		visited[name] = true
		recursionStack[name] = true

		// 获取基础名称（去掉 - 后缀）
		baseName := strings.TrimSuffix(name, "-")
		if entry, exists := p.Entries[name]; exists {
			for _, dep := range entry.Depends {
				if !visited[dep] {
					if err := visit(dep); err != nil {
						return err
					}
				} else if recursionStack[dep] {
					return fmt.Errorf("circular dependency detected involving service: %s", baseName)
				}
			}
		}

		recursionStack[name] = false
		return nil
	}

	for name := range p.Entries {
		if !visited[name] {
			if err := visit(name); err != nil {
				return err
			}
		}
	}

	return nil
}

// checkPortConflicts 检查端口冲突
func (p *Procfile) checkPortConflicts() error {
	portMap := make(map[int]string)
	
	for name, entry := range p.Entries {
		if entry.Port > 0 {
			if existing, exists := portMap[entry.Port]; exists {
				return fmt.Errorf("port conflict: %s and %s both use port %d", existing, name, entry.Port)
			}
			portMap[entry.Port] = name
		}
	}
	
	return nil
}

// String 返回 Procfile 的字符串表示
func (p *Procfile) String() string {
	var sb strings.Builder
	
	names := p.GetProcessNames()
	for _, name := range names {
		entry := p.Entries[name]
		sb.WriteString(fmt.Sprintf("%s: %s", name, entry.Command))
		
		// 添加注释指令
		var directives []string
		if entry.Port > 0 {
			directives = append(directives, fmt.Sprintf("port:%d", entry.Port))
		}
		if len(entry.Env) > 0 {
			envStr := make([]string, 0, len(entry.Env))
			for k, v := range entry.Env {
				envStr = append(envStr, fmt.Sprintf("%s=%s", k, v))
			}
			directives = append(directives, fmt.Sprintf("env:%s", strings.Join(envStr, ",")))
		}
		if len(entry.Depends) > 0 {
			directives = append(directives, fmt.Sprintf("depends:%s", strings.Join(entry.Depends, ",")))
		}
		if entry.Health != nil {
			healthParts := []string{fmt.Sprintf("path:%s", entry.Health.Path)}
			if entry.Health.Interval != "30s" {
				healthParts = append(healthParts, fmt.Sprintf("interval:%s", entry.Health.Interval))
			}
			directives = append(directives, fmt.Sprintf("health:%s", strings.Join(healthParts, ",")))
		}
		if entry.Scale > 1 || strings.HasSuffix(name, "-") {
			directives = append(directives, fmt.Sprintf("scale:%d", entry.Scale))
		}
		
		if len(directives) > 0 {
			sb.WriteString(" # ")
			sb.WriteString(strings.Join(directives, ", "))
		}
		
		sb.WriteString("\n")
	}
	
	return sb.String()
}

// FindProcfile 在当前目录及其父目录中查找 Procfile
func FindProcfile() (string, error) {
	// 支持的文件名
	filenames := []string{"Procfile", "procfile"}
	
	// 从当前目录开始
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	
	for {
		for _, filename := range filenames {
			path := filepath.Join(dir, filename)
			if _, err := os.Stat(path); err == nil {
				return path, nil
			}
		}
		
		// 到达根目录
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	
	return "", fmt.Errorf("no Procfile found")
}