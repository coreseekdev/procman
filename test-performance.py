#!/usr/bin/env python3

import time
import subprocess
import threading
import queue
import sys

def test_single_threaded(port, count=100):
    """单线程性能测试"""
    print(f"Test 1: Single-threaded performance ({count} requests)")
    
    start_time = time.time()
    
    for i in range(count):
        subprocess.run(['curl', '-s', f'http://localhost:{port}/'], 
                      capture_output=True, text=True)
    
    end_time = time.time()
    elapsed = end_time - start_time
    rps = count / elapsed
    
    print(f"Time: {elapsed:.3f} seconds")
    print(f"RPS: {rps:.2f}")
    return rps

def worker(port, result_queue, requests_per_worker):
    """工作线程"""
    success = 0
    for i in range(requests_per_worker):
        result = subprocess.run(['curl', '-s', f'http://localhost:{port}/'], 
                              capture_output=True, text=True)
        if result.returncode == 0:
            success += 1
    result_queue.put(success)

def test_concurrent(port, total_requests=1000, num_workers=10):
    """并发性能测试"""
    print(f"\nTest 2: Concurrent performance ({total_requests} requests, {num_workers} workers)")
    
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
    while not result_queue.empty():
        total_success += result_queue.get()
    
    end_time = time.time()
    elapsed = end_time - start_time
    rps = total_success / elapsed
    
    print(f"Successful requests: {total_success}/{total_requests}")
    print(f"Time: {elapsed:.3f} seconds")
    print(f"RPS: {rps:.2f}")
    return rps

def main():
    port = 18087
    
    print("=== Python Performance Test ===")
    
    # 启动 daemon
    print("Starting daemon...")
    daemon = subprocess.Popen(['./procman', '-port', str(port), 'run'])
    time.sleep(2)
    
    try:
        # 测试单线程性能
        single_rps = test_single_threaded(port)
        
        # 测试并发性能
        concurrent_rps = test_concurrent(port)
        
        print(f"\n=== Summary ===")
        print(f"Single-threaded RPS: {single_rps:.2f}")
        print(f"Concurrent RPS: {concurrent_rps:.2f}")
        print(f"Improvement: {concurrent_rps/single_rps:.2f}x")
        
    finally:
        # 清理
        daemon.terminate()
        daemon.wait()

if __name__ == "__main__":
    main()