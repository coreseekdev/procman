#!/usr/bin/env python3
"""
Mock Redis process for testing procman
"""

import os
import sys
import time
import signal

def signal_handler(signum, frame):
    print(f"[REDIS] Received signal {signum}, shutting down...")
    sys.exit(0)

if __name__ == "__main__":
    port = 6379
    print(f"[REDIS] Starting mock Redis server")
    print(f"[REDIS] PID: {os.getpid()}")
    print(f"[REDIS] Port: {port}")
    
    signal.signal(signal.SIGTERM, signal_handler)
    signal.signal(signal.SIGINT, signal_handler)
    
    # Simulate Redis startup
    print(f"[REDIS] Redis server started")
    
    while True:
        print(f"[REDIS] Redis running on port {port} at {time.strftime('%Y-%m-%d %H:%M:%S')}")
        time.sleep(15)