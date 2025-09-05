import React, { useEffect, useRef, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Button, message } from 'antd';
import Sidebar from '../components/Layout/Sidebar';
import '../styles/Terminal.css';

interface TerminalPageProps {
  user: any;
  onLogout: () => void;
}

const Terminal: React.FC<TerminalPageProps> = ({ user, onLogout }) => {
  const { sessionKey } = useParams<{ sessionKey: string }>();
  const navigate = useNavigate();
  const terminalRef = useRef<HTMLDivElement>(null);
  const [terminal, setTerminal] = useState<any>(null);
  const [fitAddon, setFitAddon] = useState<any>(null);
  const [ws, setWs] = useState<WebSocket | null>(null);
  const [isConnected, setIsConnected] = useState(false);
  const [terminalTitle, setTerminalTitle] = useState('Terminal');

  // Initialize terminal
  useEffect(() => {
    if (!terminalRef.current || !sessionKey) return;

    const initializeTerminal = async () => {
      try {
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
  }, [sessionKey]);

  // Connect to WebSocket
  useEffect(() => {
    if (!terminal || !sessionKey) return;

    const connectWebSocket = () => {
      try {
        const token = localStorage.getItem('procman_token') || localStorage.getItem('auth_token');
        if (!token) {
          message.error('No authentication token found');
          return;
        }

        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const host = window.location.hostname;
        const port = window.location.port || (window.location.protocol === 'https:' ? '443' : '80');
        
        let wsUrl = `${protocol}//${host}`;
        if (port !== '80' && port !== '443') {
          wsUrl += `:${port}`;
        }
        wsUrl += `/terminal/ws`;
        
        const params = new URLSearchParams();
        params.set('rows', terminal.rows.toString());
        params.set('cols', terminal.cols.toString());
        params.set('command', 'bash');
        params.set('session_key', sessionKey);
        
        const fullUrl = `${wsUrl}?${params.toString()}`;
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
  }, [terminal, ws]);

  const sendHotkey = (key: string) => {
    if (!terminal || !ws || ws.readyState !== WebSocket.OPEN) return;
    
    let keyCode = '';
    switch (key) {
      case 'esc':
        keyCode = '\x1b';
        break;
      case 'ctrl+c':
        keyCode = '\x03';
        break;
      case 'ctrl+d':
        keyCode = '\x04';
        break;
      case 'ctrl+z':
        keyCode = '\x1a';
        break;
      case 'tab':
        keyCode = '\t';
        break;
      case 'enter':
        keyCode = '\r';
        break;
      default:
        return;
    }
    
    try {
      const encoder = new TextEncoder();
      const encodedData = encoder.encode(keyCode);
      const binaryString = String.fromCharCode.apply(null, Array.from(encodedData));
      const message = '1' + btoa(binaryString);
      ws.send(message);
    } catch (error) {
      console.error('Failed to send hotkey:', error);
    }
  };

  const handleViewChange = (view: string, data?: any) => {
    if (view === 'dashboard') {
      navigate('/dashboard');
    } else if (view === 'terminal' && data?.sessionKey) {
      navigate(`/terminal/${data.sessionKey}`);
    }
  };

  if (!sessionKey) {
    return <div className="terminal-error">No session key provided</div>;
  }

  return (
    <div className="terminal-page">
      <Sidebar 
        user={user} 
        onLogout={onLogout}
        onViewChange={handleViewChange}
        currentView="terminal"
      />
      <div className="terminal-content">
        <div className="terminal-left-panel">
          {/* Reserved for future use - currently hidden */}
        </div>
        <div className="terminal-main">
          <div className="terminal-toolbar">
            <div className="terminal-info">
              <div className="connection-status">
                <div className={`status-indicator ${isConnected ? 'connected' : 'disconnected'}`}></div>
                <span>{isConnected ? 'Connected' : 'Disconnected'}</span>
              </div>
              <div className="terminal-title">{terminalTitle} ({sessionKey})</div>
            </div>
            <div className="terminal-hotkeys">
              <Button size="small" onClick={() => sendHotkey('esc')}>Esc</Button>
              <Button size="small" onClick={() => sendHotkey('ctrl+c')}>Ctrl+C</Button>
              <Button size="small" onClick={() => sendHotkey('ctrl+d')}>Ctrl+D</Button>
              <Button size="small" onClick={() => sendHotkey('ctrl+z')}>Ctrl+Z</Button>
              <Button size="small" onClick={() => sendHotkey('tab')}>Tab</Button>
              <Button size="small" onClick={() => sendHotkey('enter')}>Enter</Button>
            </div>
          </div>
          <div className="terminal-container">
            <div ref={terminalRef} className="terminal-instance" />
          </div>
        </div>
      </div>
    </div>
  );
};

export default Terminal;