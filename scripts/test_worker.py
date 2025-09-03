#!/usr/bin/env python3
"""
Simple worker script for testing procman
Prints messages periodically
"""

import os
import sys
import time
import signal

def signal_handler(signum, frame):
    print(f"[WORKER] Received signal {signum}, shutting down...")
    sys.exit(0)

if __name__ == "__main__":
    node_env = os.environ.get('NODE_ENV', 'development')
    
    print(f"[WORKER] Starting worker process")
    print(f"[WORKER] NODE_ENV={node_env}")
    print(f"[WORKER] PID: {os.getpid()}")
    
    signal.signal(signal.SIGTERM, signal_handler)
    signal.signal(signal.SIGINT, signal_handler)
    
    count = 0
    while True:
        count += 1
        print(f"[WORKER] Processing task #{count} at {time.strftime('%Y-%m-%d %H:%M:%S')}")
        time.sleep(2)