import React, { useEffect, useRef, useState } from 'react';
import { message } from 'antd';

interface TerminalPanelProps {
  sessionKey: string;
  title?: string;
  onClose?: () => void;
}

const TerminalPanel: React.FC<TerminalPanelProps> = ({ sessionKey, title = "Terminal", onClose }) => {
  const terminalRef = useRef<HTMLDivElement>(null);
  const [terminal, setTerminal] = useState<any>(null);
  const [fitAddon, setFitAddon] = useState<any>(null);
  const [ws, setWs] = useState<WebSocket | null>(null);
  const [isConnected, setIsConnected] = useState(false);

  // Initialize terminal
  useEffect(() => {
    if (!terminalRef.current) return;

    const initializeTerminal = async () => {
      try {
        // Dynamically import xterm
        const { Terminal } = await import('@xterm/xterm');
        const { FitAddon } = await import('@xterm/addon-fit');
        
        const term = new Terminal({
          cursorBlink: true,
          fontSize: 14,
          fontFamily: '"DejaVu Sans Mono", "Everson Mono", FreeMono, "Menlo", "Terminal", monospace',
          theme: {
            background: '#1a1a1a',
            foreground: '#00ff00',
            cursor: '#00ff00'
          },
          rows: 24,
          cols: 80,
          allowTransparency: false,
          convertEol: true,
          scrollback: 1000,
        });

        const fit = new FitAddon();
        term.loadAddon(fit);
        
        if (terminalRef.current) {
          term.open(terminalRef.current);
          fit.fit();
        }
        
        setTerminal(term);
        setFitAddon(fit);

        // Handle resize
        const handleResize = () => {
          if (fit) {
            fit.fit();
          }
        };
        
        window.addEventListener('resize', handleResize);
        
        return () => {
          term.dispose();
          window.removeEventListener('resize', handleResize);
        };
      } catch (error) {
        console.error('Failed to initialize terminal:', error);
        message.error('Failed to initialize terminal');
      }
    };

    initializeTerminal();
  }, []);

  // Connect to WebSocket
  useEffect(() => {
    if (!terminal || !sessionKey) return;

    const connectWebSocket = () => {
      try {
        // Get token from localStorage
        const token = localStorage.getItem('procman_token');
        if (!token) {
          message.error('No authentication token found');
          return;
        }

        // Build WebSocket URL
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const host = window.location.hostname;
        const port = window.location.port || (window.location.protocol === 'https:' ? '443' : '80');
        
        let wsUrl = `${protocol}//${host}`;
        if (port !== '80' && port !== '443') {
          wsUrl += `:${port}`;
        }
        wsUrl += `/terminal/ws`;
        
        // Add query parameters
        const params = new URLSearchParams();
        params.set('rows', terminal.rows.toString());
        params.set('cols', terminal.cols.toString());
        params.set('command', 'bash');
        params.set('session_key', sessionKey);
        
        const fullUrl = `${wsUrl}?${params.toString()}`;
        
        // Create WebSocket with token in subprotocol
        const websocket = new WebSocket(fullUrl, ['token', token]);
        
        websocket.onopen = () => {
          setIsConnected(true);
          terminal.focus();
        };
        
        websocket.onmessage = (event) => {
          handleMessage(event.data);
        };
        
        websocket.onclose = () => {
          setIsConnected(false);
        };
        
        websocket.onerror = (error) => {
          console.error('WebSocket error:', error);
          message.error('Terminal connection failed');
        };
        
        setWs(websocket);
        
        return () => {
          websocket.close();
        };
      } catch (error) {
        console.error('Failed to connect WebSocket:', error);
        message.error('Failed to connect to terminal');
      }
    };

    connectWebSocket();
  }, [terminal, sessionKey]);

  // Handle WebSocket messages
  const handleMessage = (data: string) => {
    try {
      if (data.length > 0) {
        const messageType = data[0];
        const messageData = data.substring(1);
        
        switch (messageType) {
          case '1': // Output
            try {
              const binaryData = atob(messageData);
              const bytes = new Uint8Array(binaryData.length);
              for (let i = 0; i < binaryData.length; i++) {
                bytes[i] = binaryData.charCodeAt(i);
              }
              const decoder = new TextDecoder('utf-8', { fatal: false });
              const decodedText = decoder.decode(bytes);
              terminal.write(decodedText);
            } catch (decodeError) {
              console.error('UTF-8 decode error:', decodeError);
              try {
                const decodedData = atob(messageData);
                terminal.write(decodedData);
              } catch (fallbackError) {
                console.error('Fallback decode error:', fallbackError);
                terminal.write(`\r\n[Decode Error]\r\n`);
              }
            }
            break;
          case '2': // Pong
            break;
          case '3': // Window title
            break;
          default:
            console.log('Unknown message type:', messageType, messageData);
        }
      }
    } catch (error) {
      console.error('Error handling message:', error);
      terminal.write(`\r\nError: ${error}\r\n`);
    }
  };

  // Handle terminal input
  useEffect(() => {
    if (!terminal || !ws) return;

    const handleData = (data: string) => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        try {
          const encoder = new TextEncoder();
          const encodedData = encoder.encode(data);
          const binaryString = String.fromCharCode.apply(null, Array.from(encodedData));
          const message = '1' + btoa(binaryString);
          ws.send(message);
        } catch (encodeError) {
          console.error('UTF-8 encode error:', encodeError);
          const message = '1' + btoa(data);
          ws.send(message);
        }
      }
    };

    const handleResize = (size: { rows: number; cols: number }) => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        const resizeData = JSON.stringify({ rows: size.rows, cols: size.cols });
        const message = '3' + btoa(resizeData);
        ws.send(message);
      }
    };

    terminal.onData(handleData);
    terminal.onResize(handleResize);

    return () => {
      // Clean up event listeners
    };
  }, [terminal, ws]);

  return (
    <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      <div style={{ 
        padding: '8px 12px', 
        background: '#333', 
        borderBottom: '1px solid #555',
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center'
      }}>
        <span style={{ color: '#fff', fontSize: '14px' }}>{title}</span>
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <div style={{ 
            width: '8px', 
            height: '8px', 
            borderRadius: '50%', 
            backgroundColor: isConnected ? '#00ff00' : '#ff0000' 
          }} />
          {onClose && (
            <button
              onClick={onClose}
              style={{
                background: 'none',
                border: 'none',
                color: '#fff',
                cursor: 'pointer',
                padding: '2px 6px',
                fontSize: '12px'
              }}
            >
              ×
            </button>
          )}
        </div>
      </div>
      <div
        ref={terminalRef}
        style={{
          flex: 1,
          background: '#1a1a1a',
        }}
      />
    </div>
  );
};

export default TerminalPanel;
