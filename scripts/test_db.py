#!/usr/bin/env python3
"""
Mock database process for testing procman
"""

import os
import sys
import time
import signal

def signal_handler(signum, frame):
    print(f"[DB] Received signal {signum}, shutting down...")
    sys.exit(0)

if __name__ == "__main__":
    print(f"[DB] Starting mock database process")
    print(f"[DB] PID: {os.getpid()}")
    print(f"[DB] Data directory: /usr/local/var/postgres")
    
    signal.signal(signal.SIGTERM, signal_handler)
    signal.signal(signal.SIGINT, signal_handler)
    
    # Simulate database startup
    print(f"[DB] Initializing database...")
    time.sleep(2)
    print(f"[DB] Database ready for connections")
    
    while True:
        print(f"[DB] Database running at {time.strftime('%Y-%m-%d %H:%M:%S')}")
        time.sleep(10)