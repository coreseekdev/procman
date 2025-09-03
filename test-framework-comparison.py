#!/usr/bin/env python3

import time
import subprocess
import threading
import queue
import sys
import os

def worker(port, binary, result_queue, requests_per_worker):
    """工作线程"""
    success = 0
    start_time = time.time()
    
    for i in range(requests_per_worker):
        result = subprocess.run(['curl', '-s', f'http://localhost:{port}/'], 
                              capture_output=True, text=True)
        if result.returncode == 0:
            success += 1
    
    elapsed = time.time() - start_time
    result_queue.put((success, elapsed))

def test_performance(binary, port, total_requests=1000, num_workers=10, name=""):
    """性能测试"""
    print(f"\n=== Testing {name} ===")
    print(f"Binary: {binary}")
    print(f"Port: {port}")
    print(f"Requests: {total_requests}, Workers: {num_workers}")
    
    # 启动服务器
    print("Starting server...")
    server = subprocess.Popen([binary, '-port', str(port), 'run'])
    time.sleep(2)
    
    try:
        # 预热
        print("Warming up...")
        subprocess.run(['curl', '-s', f'http://localhost:{port}/'], 
                      capture_output=True, text=True)
        
        requests_per_worker = total_requests // num_workers
        result_queue = queue.Queue()
        threads = []
        
        start_time = time.time()
        
        # 启动工作线程
        for i in range(num_workers):
            t = threading.Thread(target=worker, args=(port, binary, result_queue, requests_per_worker))
            t.start()
            threads.append(t)
        
        # 等待所有线程完成
        for t in threads:
            t.join()
        
        # 统计结果
        total_success = 0
        max_worker_time = 0
        
        while not result_queue.empty():
            success, elapsed = result_queue.get()
            total_success += success
            max_worker_time = max(max_worker_time, elapsed)
        
        end_time = time.time()
        total_elapsed = end_time - start_time
        rps = total_success / total_elapsed
        
        print(f"Results:")
        print(f"  Successful requests: {total_success}/{total_requests}")
        print(f"  Total time: {total_elapsed:.3f} seconds")
        print(f"  Slowest worker: {max_worker_time:.3f} seconds")
        print(f"  RPS: {rps:.2f}")
        
        return {
            'name': name,
            'rps': rps,
            'success_rate': total_success / total_requests * 100,
            'total_time': total_elapsed
        }
        
    finally:
        # 清理
        server.terminate()
        server.wait()

def main():
    # 检查二进制文件
    fasthttp_binary = "./procman"
    gin_binary = "./procman-gin"
    
    if not os.path.exists(fasthttp_binary):
        print(f"Building {fasthttp_binary}...")
        subprocess.run(['go', 'build', '-o', fasthttp_binary, './cmd/procman'])
    
    if not os.path.exists(gin_binary):
        print(f"Building {gin_binary}...")
        subprocess.run(['go', 'build', '-o', gin_binary, './cmd/procman'])
    
    print("=== Performance Comparison: fasthttp vs Gin ===")
    
    # 测试 fasthttp
    fasthttp_results = test_performance(fasthttp_binary, 18090, name="fasthttp")
    
    # 等待端口释放
    time.sleep(1)
    
    # 测试 Gin
    gin_results = test_performance(gin_binary, 18091, name="Gin")
    
    # 输出对比结果
    print("\n" + "="*50)
    print("COMPARISON RESULTS")
    print("="*50)
    print(f"{'Framework':<12} {'RPS':<10} {'Success %':<10} {'Time (s)':<10}")
    print("-"*50)
    print(f"{fasthttp_results['name']:<12} {fasthttp_results['rps']:<10.2f} {fasthttp_results['success_rate']:<10.1f} {fasthttp_results['total_time']:<10.3f}")
    print(f"{gin_results['name']:<12} {gin_results['rps']:<10.2f} {gin_results['success_rate']:<10.1f} {gin_results['total_time']:<10.3f}")
    
    # 计算性能差异
    if fasthttp_results['rps'] > 0:
        improvement = (gin_results['rps'] / fasthttp_results['rps'] - 1) * 100
        if improvement > 0:
            print(f"\nGin is {improvement:.1f}% faster than fasthttp")
        else:
            print(f"\nfasthttp is {-improvement:.1f}% faster than Gin")
    
    # 更多测试场景
    print("\n" + "="*50)
    print("ADDITIONAL TESTS")
    print("="*50)
    
    # 测试更高并发
    print("\nTesting with higher concurrency (50 workers)...")
    fasthttp_high = test_performance(fasthttp_binary, 18092, num_workers=50, name="fasthttp (50)")
    time.sleep(1)
    gin_high = test_performance(gin_binary, 18093, num_workers=50, name="Gin (50)")
    
    # 测试更多请求
    print("\nTesting with more requests (5000)...")
    fasthttp_more = test_performance(fasthttp_binary, 18094, total_requests=5000, name="fasthttp (5k)")
    time.sleep(1)
    gin_more = test_performance(gin_binary, 18095, total_requests=5000, name="Gin (5k)")

if __name__ == "__main__":
    main()