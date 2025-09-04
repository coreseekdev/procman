import { useEffect, useRef, useState, forwardRef, useImperativeHandle } from 'react';
import { message } from 'antd';
import { useWebSocket } from '@/contexts/WebSocketContext';
import '@/styles/Terminal.css';

interface TerminalComponentProps {
  sessionId: string;
  processId: string;
  onClose?: () => void;
  height?: string;
}

const TerminalComponent = forwardRef<any, TerminalComponentProps>(({ sessionId, processId, onClose, height = '400px' }, ref) => {
  const terminalRef = useRef<HTMLDivElement>(null);
  const [terminal, setTerminal] = useState<any>(null);
  const [fitAddon, setFitAddon] = useState<any>(null);
    const [isInitialized, setIsInitialized] = useState(false);
  const { isConnected, subscribe, unsubscribe, send, onTerminal } = useWebSocket();

  // Initialize terminal
  useEffect(() => {
    if (!terminalRef.current || isInitialized) return;

    const initializeTerminal = async () => {
      try {
        // Dynamically import xterm to avoid SSR issues
        const { Terminal } = await import('@xterm/xterm');
        const { FitAddon } = await import('@xterm/addon-fit');
        const { WebLinksAddon } = await import('@xterm/addon-web-links');
        
        const term = new Terminal({
          cursorBlink: true,
          fontSize: 14,
          fontFamily: '"Fira Code", "Consolas", "Monaco", monospace',
          theme: {
            background: '#1e1e1e',
            foreground: '#d4d4d4',
            cursor: '#d4d4d4',
            black: '#000000',
            red: '#cd3131',
            green: '#0dbc79',
            yellow: '#e5e510',
            blue: '#2472c8',
            magenta: '#bc3fbc',
            cyan: '#11a8cd',
            white: '#e5e5e5',
            brightBlack: '#666666',
            brightRed: '#f14c4c',
            brightGreen: '#23d18b',
            brightYellow: '#f5f543',
            brightBlue: '#3b8eea',
            brightMagenta: '#d670d6',
            brightCyan: '#29b8db',
            brightWhite: '#e5e5e5',
          },
          allowTransparency: false,
          convertEol: true,
          scrollback: 1000,
        });

        const fit = new FitAddon();
        const webLinks = new WebLinksAddon();
        
        setTerminal(term);
        setFitAddon(fit);
        
        term.loadAddon(fit);
        term.loadAddon(webLinks);
        
        if (terminalRef.current) {
          term.open(terminalRef.current);
          // Wait for terminal to be fully rendered before fitting
          setTimeout(() => {
            fit.fit();
          }, 100);
        }
        
        // Handle resize
        const handleResize = () => {
          if (fit) {
            fit.fit();
          }
        };
        
        window.addEventListener('resize', handleResize);
        
        // Write welcome message after terminal is ready
        setTimeout(() => {
          term.writeln('\x1b[1;32mWelcome to Procman Terminal\x1b[0m');
          term.writeln(`Session: ${sessionId}`);
          term.writeln(`Process: ${processId}`);
          term.writeln('');
          term.focus();
        }, 200);
        
        setIsInitialized(true);
        
        // Cleanup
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
  }, [terminalRef, isInitialized, sessionId, processId]);

  // Subscribe to terminal messages
  useEffect(() => {
    if (!isInitialized || !isConnected) return;
    
    subscribe(`terminal:${sessionId}`);
    
    return () => {
      unsubscribe(`terminal:${sessionId}`);
    };
  }, [isInitialized, isConnected, sessionId, subscribe, unsubscribe]);

  // Handle terminal data from WebSocket
  useEffect(() => {
    if (!isInitialized || !isConnected || !terminal) return;
    
    const handleTerminalMessage = (data: any) => {
      if (data.session_id === sessionId && data.type === 'output') {
        // Write data to terminal
        terminal.write(data.data);
      }
    };
    
    // Set up WebSocket message handler
    const unsubscribeTerminal = onTerminal(handleTerminalMessage);
    subscribe(`terminal:${sessionId}`);
    
    return () => {
      unsubscribe(`terminal:${sessionId}`);
      unsubscribeTerminal();
    };
  }, [sessionId, isInitialized, isConnected, terminal, subscribe, unsubscribe, onTerminal]);

  // Handle terminal input
  useEffect(() => {
    if (!isInitialized || !isConnected || !terminal) return;
    
    const handleData = (data: string) => {
      // Send terminal input to server
      send({
        type: 'terminal_input',
        session_id: sessionId,
        data: data,
      });
    };
    
    const disposable = terminal.onData(handleData);
    
    return () => {
      disposable.dispose();
    };
  }, [isInitialized, isConnected, terminal, sessionId, send]);

  // Expose terminal methods to parent
  useImperativeHandle(ref, () => ({
    write: (data: string) => {
      if (terminal) {
        terminal.write(data);
      }
    },
    resize: (rows: number, cols: number) => {
      if (fitAddon) {
        fitAddon.fit();
        // Notify server of resize
        send({
          type: 'terminal_resize',
          session_id: sessionId,
          rows: rows,
          cols: cols,
        });
      }
    },
    focus: () => {
      if (terminal) {
        terminal.focus();
      }
    },
  }));

  return (
    <div className="terminal-container" style={{ height, width: '100%' }}>
      <div
        ref={terminalRef}
        className="terminal-wrapper"
        style={{
          height: '100%',
          width: '100%',
          minHeight: '300px',
        }}
      />
    </div>
  );
});

TerminalComponent.displayName = 'TerminalComponent';

export default TerminalComponent;