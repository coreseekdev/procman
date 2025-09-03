#!/usr/bin/env python3
"""
Simple web server for testing procman
Listens on port from PORT env var (default: 3000)
"""

import os
import sys
import time
import signal
from http.server import HTTPServer, BaseHTTPRequestHandler

class SimpleHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == '/health':
            self.send_response(200)
            self.send_header('Content-type', 'application/json')
            self.end_headers()
            self.wfile.write(b'{"status": "ok"}')
        else:
            self.send_response(200)
            self.send_header('Content-type', 'text/html')
            self.end_headers()
            self.wfile.write(b'<h1>Hello from test web server</h1>')
    
    def log_message(self, format, *args):
        print(f"[WEB] {format % args}")

def signal_handler(signum, frame):
    print(f"[WEB] Received signal {signum}, shutting down...")
    sys.exit(0)

if __name__ == "__main__":
    port = int(os.environ.get('PORT', 3000))
    node_env = os.environ.get('NODE_ENV', 'development')
    
    print(f"[WEB] Starting web server on port {port}")
    print(f"[WEB] NODE_ENV={node_env}")
    
    signal.signal(signal.SIGTERM, signal_handler)
    signal.signal(signal.SIGINT, signal_handler)
    
    server = HTTPServer(('', port), SimpleHandler)
    
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("[WEB] Server stopped")
        sys.exit(0)