#!/usr/bin/env python3
"""
Simple scheduler for testing procman with dependencies
Runs after web and db are started
"""

import os
import sys
import time
import signal

def signal_handler(signum, frame):
    print(f"[SCHEDULER] Received signal {signum}, shutting down...")
    sys.exit(0)

if __name__ == "__main__":
    print(f"[SCHEDULER] Starting scheduler process")
    print(f"[SCHEDULER] PID: {os.getpid()}")
    
    signal.signal(signal.SIGTERM, signal_handler)
    signal.signal(signal.SIGINT, signal_handler)
    
    # Simulate checking dependencies
    print(f"[SCHEDULER] Checking dependencies...")
    time.sleep(1)
    print(f"[SCHEDULER] All dependencies satisfied, starting scheduler...")
    
    count = 0
    while True:
        count += 1
        print(f"[SCHEDULER] Running scheduled job #{count} at {time.strftime('%Y-%m-%d %H:%M:%S')}")
        time.sleep(5)