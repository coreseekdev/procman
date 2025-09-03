package procfile

import (
	"strings"
	"testing"
)

func TestParseSimpleProcfile(t *testing.T) {
	content := `
web: npm start
worker: node worker.js
scheduler: python scheduler.py
`

	procfile, err := ParseString(content)
	if err != nil {
		t.Fatalf("Failed to parse procfile: %v", err)
	}

	if len(procfile.Entries) != 3 {
		t.Errorf("Expected 3 entries, got %d", len(procfile.Entries))
	}

	// 检查 web 服务
	if web, exists := procfile.GetEntry("web"); exists {
		if web.Command != "npm start" {
			t.Errorf("Expected command 'npm start', got '%s'", web.Command)
		}
		if web.Scale != 1 {
			t.Errorf("Expected scale 1, got %d", web.Scale)
		}
	} else {
		t.Error("Web service not found")
	}
}

func TestParseProcfileWithExtensions(t *testing.T) {
	content := `
web: npm start # port:3000, env:NODE_ENV=production, depends:redis,db
worker-: node worker.js # scale:3, env:NODE_ENV=worker
cache: redis-server # port:6379
`

	procfile, err := ParseString(content)
	if err != nil {
		t.Fatalf("Failed to parse procfile: %v", err)
	}

	// 检查 web 服务
	if web, exists := procfile.GetEntry("web"); exists {
		if web.Port != 3000 {
			t.Errorf("Expected port 3000, got %d", web.Port)
		}
		if web.Env["NODE_ENV"] != "production" {
			t.Errorf("Expected NODE_ENV=production, got %s", web.Env["NODE_ENV"])
		}
		expectedDeps := []string{"redis", "db"}
		if len(web.Depends) != 2 || web.Depends[0] != expectedDeps[0] || web.Depends[1] != expectedDeps[1] {
			t.Errorf("Expected dependencies %v, got %v", expectedDeps, web.Depends)
		}
	} else {
		t.Error("Web service not found")
	}

	// 检查 worker 进程（多实例）
	if worker, exists := procfile.GetEntry("worker-"); exists {
		if worker.Scale != 3 {
			t.Errorf("Expected scale 3, got %d", worker.Scale)
		}
		if worker.Env["NODE_ENV"] != "worker" {
			t.Errorf("Expected NODE_ENV=worker, got %s", worker.Env["NODE_ENV"])
		}
	} else {
		t.Error("Worker service not found")
	}
}

func TestParseProcfileWithHealthCheck(t *testing.T) {
	content := `
web: npm start # health:path:/health,interval:30s
api: node api.js # health:path:/api/health,timeout:10s,retries:5
`

	procfile, err := ParseString(content)
	if err != nil {
		t.Fatalf("Failed to parse procfile: %v", err)
	}

	// 检查 web 服务健康检查
	if web, exists := procfile.GetEntry("web"); exists {
		if web.Health == nil {
			t.Error("Health check not parsed")
		} else {
			if web.Health.Path != "/health" {
				t.Errorf("Expected path /health, got %s", web.Health.Path)
			}
			if web.Health.Interval != "30s" {
				t.Errorf("Expected interval 30s, got %s", web.Health.Interval)
			}
		}
	}

	// 检查 api 服务健康检查
	if api, exists := procfile.GetEntry("api"); exists {
		if api.Health == nil {
			t.Error("Health check not parsed")
		} else {
			if api.Health.Path != "/api/health" {
				t.Errorf("Expected path /api/health, got %s", api.Health.Path)
			}
			if api.Health.Timeout != "10s" {
				t.Errorf("Expected timeout 10s, got %s", api.Health.Timeout)
			}
			if api.Health.Retries != 5 {
				t.Errorf("Expected retries 5, got %d", api.Health.Retries)
			}
		}
	}
}

func TestStringRepresentation(t *testing.T) {
	content := `web: npm start # port:3000, env:NODE_ENV=production
worker-: node worker.js # scale:2`

	procfile, err := ParseString(content)
	if err != nil {
		t.Fatalf("Failed to parse procfile: %v", err)
	}

	str := procfile.String()
	if str == "" {
		t.Error("String() returned empty string")
	}
	
	// 简单验证包含关键信息
	if !strings.Contains(str, "web: npm start") {
		t.Error("String representation missing web entry")
	}
	if !strings.Contains(str, "port:3000") {
		t.Error("String representation missing port directive")
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name: "valid procfile",
			content: `web: npm start
worker: node worker.js`,
			wantErr: false,
		},
		{
			name:    "empty procfile",
			content: ``,
			wantErr: true,
		},
		{
			name: "circular dependency",
			content: `web: npm start # depends:worker
worker: node worker.js # depends:web`,
			wantErr: true,
		},
		{
			name: "port conflict",
			content: `web: npm start # port:3000
api: node api.js # port:3000`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			procfile, err := ParseString(tt.content)
			if err != nil {
				t.Fatalf("Failed to parse procfile: %v", err)
			}

			err = procfile.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetProcessNames(t *testing.T) {
	content := `
web: npm start
worker-: node worker.js
api: node api.js
`

	procfile, err := ParseString(content)
	if err != nil {
		t.Fatalf("Failed to parse procfile: %v", err)
	}

	names := procfile.GetProcessNames()
	expected := []string{"api", "web", "worker-"}
	
	if len(names) != len(expected) {
		t.Errorf("Expected %d names, got %d", len(expected), len(names))
	}
	
	for i, name := range expected {
		if names[i] != name {
			t.Errorf("Expected name %s at index %d, got %s", name, i, names[i])
		}
	}
}