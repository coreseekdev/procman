# 测试策略和 E2E 测试规划

## 测试金字塔

```
         ┌─────────────────┐
         │   E2E Tests     │ ← 10%
         │  (Playwright)   │
    ┌────┴─────────────────┴────┐
    │    Integration Tests      │ ← 30%
    │      (HTTP/API)          │
┌───┴─────────────────────────┴───┐
│       Unit Tests                │ ← 60%
│   (Go unit, React component)    │
└─────────────────────────────────┘
```

## 各阶段 E2E 测试方案

### 阶段 0: 基础设施完善

#### E2E 测试目标
验证 daemon 基础功能正常工作

#### 测试用例
1. **Daemon 启动停止测试**
   ```typescript
   test('daemon can start and stop gracefully', async () => {
     await exec('./procman start');
     await expect(exec('./procman status')).resolves.toContain('running');
     await exec('./procman stop');
     await expect(exec('./procman status')).resolves.toContain('not running');
   });
   ```

2. **HTTP 服务健康检查**
   ```typescript
   test('HTTP server responds to health checks', async () => {
     await exec('./procman run &');
     await sleep(2000);
     const response = await fetch('http://localhost:8080/health');
     expect(response.status).toBe(200);
     await expect(response.json()).resolves.toEqual({ status: 'healthy' });
   });
   ```

### 阶段 1: 核心进程管理

#### E2E 测试目标
验证 Procfile 解析和进程管理功能

#### 测试环境准备
```typescript
// fixtures/Procfile
web: echo "web service running" && sleep infinity
worker: echo "worker service running" && sleep infinity
```

#### 测试用例
1. **Procfile 解析和启动**
   ```typescript
   test('can parse and start services from Procfile', async () => {
     // 创建测试 Procfile
     await writeFile('Procfile', 'web: echo "web running"\nworker: echo "worker running"');
     
     // 启动所有服务
     await exec('./procman start');
     
     // 验证服务状态
     const status = await exec('./procman status');
     expect(status).toContain('web: running');
     expect(status).toContain('worker: running');
   });
   ```

2. **单个服务控制**
   ```typescript
   test('can control individual services', async () => {
     await exec('./procman start web');
     
     // 停止单个服务
     await exec('./procman stop web');
     const status = await exec('./procman status');
     expect(status).toContain('web: stopped');
     
     // 重启服务
     await exec('./procman restart web');
     const newStatus = await exec('./procman status');
     expect(newStatus).toContain('web: running');
   });
   ```

3. **日志查看功能**
   ```typescript
   test('can view service logs', async () => {
     await exec('./procman start web');
     await sleep(1000);
     
     const logs = await exec('./procman logs web');
     expect(logs).toContain('web service running');
   });
   ```

4. **进程崩溃恢复**
   ```typescript
   test('auto-restarts crashed processes', async () => {
     // 创建一个会崩溃的服务
     await writeFile('Procfile', 'crashy: exit 1');
     await exec('./procman start');
     
     // 等待重启
     await sleep(5000);
     
     // 检查重启次数
     const status = await exec('./procman status');
     expect(status).toContain('restarts: 1');
   });
   ```

### 阶段 2: Web API 和基础 UI

#### E2E 测试目标
验证 Web 界面和 API 功能

#### 测试用例
1. **Web 界面登录**
   ```typescript
   test('can login to web interface', async ({ page }) => {
     // 创建用户文件
     await writeFile('~/.procman/users.txt', 'testuser');
     
     await page.goto('/login');
     await page.fill('[name="username"]', 'testuser');
     await page.click('button[type="submit"]');
     
     await expect(page).toHaveURL('/');
     await expect(page.locator('.user-profile')).toContainText('testuser');
   });
   ```

2. **服务列表显示**
   ```typescript
   test('displays service list with status', async ({ page }) => {
     await page.goto('/');
     
     // 等待服务加载
     await page.waitForSelector('.service-card');
     
     const cards = await page.locator('.service-card').all();
     expect(cards.length).toBeGreaterThan(0);
     
     // 验证状态指示器
     const statusIndicator = cards[0].locator('.status-indicator');
     await expect(statusIndicator).toHaveClass(/running/);
   });
   ```

3. **服务控制操作**
   ```typescript
   test('can control services from web interface', async ({ page }) => {
     await page.goto('/');
     
     // 找到 web 服务卡片
     const webCard = page.locator('.service-card', { hasText: 'web' });
     
     // 停止服务
     await webCard.locator('button', { hasText: 'Stop' }).click();
     await expect(webCard.locator('.status')).toContainText('stopped');
     
     // 启动服务
     await webCard.locator('button', { hasText: 'Start' }).click();
     await expect(webCard.locator('.status')).toContainText('running');
   });
   ```

4. **实时日志查看**
   ```typescript
   test('can view real-time logs', async ({ page }) => {
     await page.goto('/');
     
     // 打开 web 服务的日志
     await page.click('.service-card:has-text("web") .view-logs-btn');
     
     // 等待日志加载
     await page.waitForSelector('.log-entry');
     
     // 验证新日志出现
     await expect(page.locator('.log-viewer')).toHaveText(/web service running/, { timeout: 5000 });
   });
   ```

### 阶段 3: Web 终端集成

#### E2E 测试目标
验证 Web 终端功能

#### 测试用例
1. **终端会话创建**
   ```typescript
   test('can create terminal session', async ({ page }) => {
     await page.goto('/terminal');
     
     // 点击新建终端
     await page.click('.new-terminal-btn');
     
     // 等待终端初始化
     await page.waitForSelector('.xterm');
     
     // 验证提示符出现
     await expect(page.locator('.xterm-viewport')).toHaveText(/\$|#/);
   });
   ```

2. **命令执行**
   ```typescript
   test('can execute commands in terminal', async ({ page }) => {
     await page.goto('/terminal');
     await page.click('.new-terminal-btn');
     await page.waitForSelector('.xterm');
     
     // 点击终端区域确保焦点
     await page.click('.xterm-viewport');
     
     // 执行命令
     await page.keyboard.type('echo "Hello World"');
     await page.keyboard.press('Enter');
     
     // 验证输出
     await expect(page.locator('.xterm-viewport')).toContainText('Hello World', { timeout: 3000 });
   });
   ```

3. **多终端管理**
   ```typescript
   test('can manage multiple terminal sessions', async ({ page }) => {
     await page.goto('/terminal');
     
     // 创建两个终端
     await page.click('.new-terminal-btn');
     await page.waitForSelector('.xterm');
     await page.click('.new-terminal-btn');
     await page.waitForSelector('.xterm');
     
     // 验证标签页数量
     const tabs = await page.locator('.terminal-tab').all();
     expect(tabs.length).toBe(2);
     
     // 切换终端
     await tabs[0].click();
     await page.keyboard.type('echo "Terminal 1"');
     await page.keyboard.press('Enter');
     
     await tabs[1].click();
     await page.keyboard.type('echo "Terminal 2"');
     await page.keyboard.press('Enter');
     
     // 验证各自独立运行
     await expect(page.locator('.xterm-viewport')).toContainText('Terminal 2');
   });
   ```

4. **终端会话持久化**
   ```typescript
   test('terminal sessions persist after refresh', async ({ page }) => {
     await page.goto('/terminal');
     await page.click('.new-terminal-btn');
     await page.waitForSelector('.xterm');
     
     // 执行命令
     await page.click('.xterm-viewport');
     await page.keyboard.type('echo "Persistent"');
     await page.keyboard.press('Enter');
     
     // 刷新页面
     await page.reload();
     
     // 验证会话恢复
     await expect(page.locator('.xterm-viewport')).toContainText('Persistent');
   });
   ```

### 阶段 4: 高级功能

#### E2E 测试目标
验证日志回放、全局热键等功能

#### 测试用例
1. **日志回放控制**
   ```typescript
   test('can replay historical logs with controls', async ({ page }) => {
     // 生成一些历史日志
     await exec('./procman start web');
     await sleep(3000);
     await exec('./procman stop web');
     
     await page.goto('/logs');
     await page.click('.service:has-text("web")');
     await page.click('.replay-btn');
     
     // 验证回放控制面板
     await expect(page.locator('.playback-controls')).toBeVisible();
     
     // 测试播放/暂停
     await page.click('.play-btn');
     await expect(page.locator('.play-btn')).toHaveClass(/pause/);
     
     // 测试速度控制
     await page.selectOption('.speed-select', '2x');
     
     // 测试时间跳转
     await page.click('.timeline').click({ position: { x: 100, y: 10 } });
   });
   ```

2. **全局热键**
   ```typescript
   test('global hotkeys open command palette', async ({ page }) => {
     await page.goto('/');
     
     // 模拟全局热键 (Ctrl+K)
     await page.keyboard.press('Control+k');
     
     // 验证命令面板打开
     await expect(page.locator('.command-palette')).toBeVisible();
     await expect(page.locator('.command-input')).toBeFocused();
     
     // 测试命令搜索
     await page.keyboard.type('start web');
     await expect(page.locator('.command-item')).toHaveCount(1);
     
     // 执行命令
     await page.keyboard.press('Enter');
     
     // 验证服务启动
     await expect(page.locator('.service-card:has-text("web") .status')).toContainText('running');
   });
   ```

3. **扩展 Procfile 支持**
   ```typescript
   test('supports extended Procfile format', async () => {
     // 创建 YAML 格式的 Procfile
     const extendedProcfile = `
web: npm start
  type: service
  port: 3000
  env:
    NODE_ENV: development
    
dashboard:
  type: link
  url: https://admin.example.com
  description: Admin Panel
     `;
     
     await writeFile('Procfile.yaml', extendedProcfile);
     await exec('./procman start');
     
     // 验证解析结果
     await page.goto('/');
     await expect(page.locator('.service-card')).toHaveCount(1);
     await expect(page.locator('.link-card')).toHaveCount(1);
   });
   ```

### 阶段 5: 生产就绪

#### E2E 测试目标
验证安全性、性能和部署特性

#### 测试用例
1. **安全访问控制**
   ```typescript
   test('restricts access without authentication', async ({ page }) => {
     // 删除用户文件
     await fs.unlink('~/.procman/users.txt');
     
     await page.goto('/');
     
     // 应该重定向到登录页
     await expect(page).toHaveURL('/login');
     
     // 访问受保护的 API
     const response = await page.request.get('/api/v1/services');
     expect(response.status()).toBe(401);
   });
   ```

2. **性能基准测试**
   ```typescript
   test('meets performance requirements', async ({ page }) => {
     // 启动多个服务
     for (let i = 0; i < 10; i++) {
       await writeFile(`Procfile.${i}`, `service${i}: echo "service${i}"`);
       await exec(`./procman start -f Procfile.${i}`);
     }
     
     // 测量页面加载时间
     const startTime = Date.now();
     await page.goto('/');
     await page.waitForSelector('.service-card');
     const loadTime = Date.now() - startTime;
     expect(loadTime).toBeLessThan(3000);
     
     // 测量 API 响应时间
     const apiStart = Date.now();
     const response = await page.request.get('/api/v1/services');
     const apiTime = Date.now() - apiStart;
     expect(apiTime).toBeLessThan(200);
     expect(response.status()).toBe(200);
   });
   ```

3. **并发连接测试**
   ```typescript
   test('handles concurrent connections', async ({ browser }) => {
     // 创建多个浏览器上下文
     const contexts = await Promise.all(
       Array(10).fill(0).map(() => browser.newContext())
     );
     
     // 同时打开终端
     const promises = contexts.map(async (context) => {
       const page = await context.newPage();
       await page.goto('/terminal');
       await page.click('.new-terminal-btn');
       await page.waitForSelector('.xterm');
       
       // 执行命令
       await page.click('.xterm-viewport');
       await page.keyboard.type('echo "Concurrent Test"');
       await page.keyboard.press('Enter');
       
       // 等待输出
       await expect(page.locator('.xterm-viewport')).toContainText('Concurrent Test');
     });
     
     await Promise.all(promises);
     
     // 清理
     await Promise.all(contexts.map(c => c.close()));
   });
   ```

## 测试工具和配置

### Playwright 配置
```typescript
// playwright.config.ts
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './test/e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: 'html',
  use: {
    baseURL: 'http://localhost:8080',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
    {
      name: 'firefox',
      use: { ...devices['Desktop Firefox'] },
    },
    {
      name: 'webkit',
      use: { ...devices['Desktop Safari'] },
    },
  ],
  webServer: {
    command: 'go run ./cmd/procman run',
    port: 8080,
    reuseExistingServer: !process.env.CI,
  },
});
```

### 测试辅助函数
```typescript
// test/utils.ts
import { exec } from 'child_process';
import { promisify } from 'util';

export const execAsync = promisify(exec);

export async function setupTestEnvironment() {
  // 清理测试环境
  await execAsync('rm -rf ~/.procman/test-data');
  await execAsync('mkdir -p ~/.procman/test-data');
  
  // 创建测试用户
  await fs.writeFile('~/.procman/users.txt', 'testuser\nadmin');
}

export async function createTestProcfile(services: Record<string, string>) {
  const content = Object.entries(services)
    .map(([name, command]) => `${name}: ${command}`)
    .join('\n');
  
  await fs.writeFile('Procfile', content);
}
```

## 测试数据管理

### 测试 Fixtures
```
test/fixtures/
├── Procfile.basic          # 基础 Procfile
├── Procfile.dependencies   # 带依赖的 Procfile
├── Procfile.yaml           # 扩展格式 Procfile
├── test-users.txt          # 测试用户列表
└── test-logs/              # 预生成的日志文件
    ├── web_20240101.log
    └── worker_20240101.log
```

### 测试环境变量
```bash
# .env.test
PROCMAN_PORT=8080
PROCMAN_DATA_DIR=/tmp/procman-test
PROCMAN_LOG_FILE=/tmp/procman-test.log
PROCMAN_USERS_FILE=/tmp/users.txt
```

## CI/CD 集成

### GitHub Actions 工作流
```yaml
# .github/workflows/e2e.yml
name: E2E Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.23
    
    - name: Set up Node.js
      uses: actions/setup-node@v3
      with:
        node-version: 18
    
    - name: Install dependencies
      run: |
        npm ci
        go mod download
    
    - name: Run unit tests
      run: go test ./...
    
    - name: Build application
      run: go build -o procman ./cmd/procman
    
    - name: Install Playwright
      run: npx playwright install --with-deps
    
    - name: Run E2E tests
      run: npx playwright test
    
    - name: Upload test results
      uses: actions/upload-artifact@v3
      if: always()
      with:
        name: test-results
        path: test-results/
```

## 测试执行策略

### 本地开发
```bash
# 运行所有测试
npm run test:e2e

# 运行特定测试
npm run test:e2e -- --grep "can control services"

# 调试模式
npm run test:e2e -- --headed --debug
```

### CI/CD
- 并行运行测试套件
- 自动重试失败的测试
- 生成测试报告和截图
- 在失败时上传 artifacts

### 性能测试
```bash
# 使用 k6 进行负载测试
k6 run test/performance/load-test.js

# 使用 autocannon 进行基准测试
autocannon -c 100 -d 30 http://localhost:8080/api/v1/services
```

## 测试覆盖率目标

- **单元测试**: 80% 以上
- **集成测试**: 覆盖所有 API 端点
- **E2E 测试**: 覆盖所有用户场景
- **性能测试**: 关键路径响应时间 < 200ms