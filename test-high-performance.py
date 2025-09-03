#!/usr/bin/env python3

import time
import subprocess
import threading
import queue
import sys

def worker(port, result_queue, requests_per_worker):
    """工作线程"""
    success = 0
    start_time = time.time()
    
    for i in range(requests_per_worker):
        # 使用更快的 curl 命令
        result = subprocess.run(['curl', '-s', '--noproxy', '*', f'http://localhost:{port}/'], 
                              capture_output=True, text=True)
        if result.returncode == 0:
            success += 1
    
    elapsed = time.time() - start_time
    result_queue.put((success, elapsed))

def test_high_concurrency(port, total_requests=10000, num_workers=50):
    """高并发性能测试"""
    print(f"High Concurrency Test: {total_requests} requests, {num_workers} workers")
    
    requests_per_worker = total_requests // num_workers
    result_queue = queue.Queue()
    threads = []
    
    start_time = time.time()
    
    # 启动工作线程
    for i in range(num_workers):
        t = threading.Thread(target=worker, args=(port, result_queue, requests_per_worker))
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
    
    print(f"Successful requests: {total_success}/{total_requests}")
    print(f"Total time: {total_elapsed:.3f} seconds")
    print(f"Slowest worker time: {max_worker_time:.3f} seconds")
    print(f"Overall RPS: {rps:.2f}")
    
    return rps

def main():
    port = 18088
    
    print("=== High Performance Test ===")
    
    # 启动 daemon
    print("Starting daemon...")
    daemon = subprocess.Popen(['./procman', '-port', str(port), 'run'])
    time.sleep(2)
    
    try:
        # 预热
        print("Warming up...")
        subprocess.run(['curl', '-s', f'http://localhost:{port}/'], 
                      capture_output=True, text=True)
        
        # 逐步增加并发数
        for workers in [10, 25, 50, 100]:
            print(f"\n--- Testing with {workers} workers ---")
            rps = test_high_concurrency(port, num_workers=workers)
            
            if rps < 100:  # 如果性能太低，停止测试
                print("Performance too low, stopping test")
                break
        
    finally:
        # 清理
        daemon.terminate()
        daemon.wait()

if __name__ == "__main__":
    main()