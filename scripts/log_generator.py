#!/usr/bin/env python3
"""
随机日志生成器 - 用于测试 procman 的日志收集功能
"""

import sys
import time
import random
import datetime
from threading import Thread
import json

# 日志级别和对应的颜色
LOG_LEVELS = {
    'INFO': {'color': '\033[92m', 'weight': 0.4},    # 绿色
    'DEBUG': {'color': '\033[94m', 'weight': 0.3},   # 蓝色
    'WARN': {'color': '\033[93m', 'weight': 0.2},    # 黄色
    'ERROR': {'color': '\033[91m', 'weight': 0.1},   # 红色
}

# 消息模板
MESSAGES = {
    'INFO': [
        "用户登录成功: user_{id}",
        "处理请求: {endpoint}",
        "数据库连接建立",
        "缓存更新完成",
        "任务开始执行: {task_id}",
        "文件上传成功: {filename}",
        "配置重新加载",
        "健康检查通过",
    ],
    'DEBUG': [
        "调试信息: {variable} = {value}",
        "SQL查询: {query}",
        "API调用: {method} {url}",
        "内存使用: {mb}MB",
        "处理时间: {time}ms",
        "缓存命中: {key}",
        "会话ID: {session_id}",
    ],
    'WARN': [
        "即将达到连接数限制",
        "响应时间较慢: {time}ms",
        "磁盘空间不足: {free}GB",
        "重试操作: {attempt}/{max_attempts}",
        "配置项即将过期",
        "检测到异常流量",
    ],
    'ERROR': [
        "数据库连接失败",
        "权限拒绝: {action}",
        "文件不存在: {path}",
        "网络超时",
        "内部服务器错误",
        "验证失败: {field}",
        "服务不可用: {service}",
    ],
}

class LogGenerator:
    def __init__(self, process_name, use_stderr=False, interval_range=(1, 3)):
        self.process_name = process_name
        self.use_stderr = use_stderr
        self.interval_range = interval_range
        self.running = False
        
    def generate_message(self, level):
        """生成随机日志消息"""
        template = random.choice(MESSAGES[level])
        
        # 替换模板中的变量
        variables = {
            'id': random.randint(1000, 9999),
            'endpoint': random.choice(['/api/users', '/api/orders', '/api/products', '/health']),
            'task_id': f"task_{random.randint(1, 100)}",
            'filename': f"file_{random.randint(1, 100)}.txt",
            'variable': random.choice(['user_id', 'session_token', 'request_id']),
            'value': random.randint(1, 1000),
            'query': f"SELECT * FROM table_{random.randint(1, 10)}",
            'method': random.choice(['GET', 'POST', 'PUT', 'DELETE']),
            'url': random.choice(['/api/data', '/api/status', '/api/health']),
            'mb': random.randint(10, 500),
            'time': random.randint(50, 5000),
            'key': f"cache_key_{random.randint(1, 100)}",
            'session_id': f"sess_{random.randint(10000, 99999)}",
            'free': round(random.uniform(1.0, 10.0), 1),
            'attempt': random.randint(1, 3),
            'max_attempts': 3,
            'field': random.choice(['email', 'password', 'username']),
            'path': f"/path/to/file_{random.randint(1, 100)}",
            'service': random.choice(['database', 'cache', 'storage', 'auth']),
        }
        
        try:
            message = template.format(**variables)
        except KeyError:
            message = template
            
        return message
    
    def write_log(self, level, message):
        """写入日志到stdout或stderr"""
        timestamp = datetime.datetime.now().strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]
        color = LOG_LEVELS[level]['color']
        reset_color = '\033[0m'
        
        # 格式化日志
        log_entry = f"[{timestamp}] {level}: {message}\n"
        
        # 写入到指定的输出流
        if self.use_stderr:
            sys.stderr.write(f"{color}{log_entry}{reset_color}")
            sys.stderr.flush()
        else:
            sys.stdout.write(f"{color}{log_entry}{reset_color}")
            sys.stdout.flush()
    
    def run(self):
        """运行日志生成器"""
        self.running = True
        print(f"启动日志生成器: {self.process_name} (输出到: {'stderr' if self.use_stderr else 'stdout'})")
        
        while self.running:
            # 根据权重选择日志级别
            levels = list(LOG_LEVELS.keys())
            weights = [LOG_LEVELS[level]['weight'] for level in levels]
            level = random.choices(levels, weights=weights)[0]
            
            # 生成并写入日志
            message = self.generate_message(level)
            self.write_log(level, message)
            
            # 随机等待
            interval = random.uniform(*self.interval_range)
            time.sleep(interval)
    
    def stop(self):
        """停止日志生成器"""
        self.running = False

def main():
    if len(sys.argv) < 2:
        print("用法: python log_generator.py <进程名> [stderr] [最小间隔] [最大间隔]")
        print("示例: python log_generator.py web stderr 1 3")
        sys.exit(1)
    
    process_name = sys.argv[1]
    use_stderr = len(sys.argv) > 2 and sys.argv[2] == 'stderr'
    min_interval = float(sys.argv[3]) if len(sys.argv) > 3 else 1
    max_interval = float(sys.argv[4]) if len(sys.argv) > 4 else 3
    
    if min_interval > max_interval:
        min_interval, max_interval = max_interval, min_interval
    
    generator = LogGenerator(process_name, use_stderr, (min_interval, max_interval))
    
    try:
        generator.run()
    except KeyboardInterrupt:
        print("\n停止日志生成器...")
        generator.stop()

if __name__ == "__main__":
    main()