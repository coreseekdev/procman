import { useEffect, useRef, useState, forwardRef, useImperativeHandle } from 'react';
import { message } from 'antd';
import { useWebSocket } from '@/contexts/WebSocketContext';

interface TerminalComponentProps {
  sessionId: string;
  processId: string;
}

const TerminalComponent = forwardRef<any, TerminalComponentProps>(({ sessionId, processId }, ref) => {
  const terminalRef = useRef<HTMLDivElement>(null);
  const [terminal, setTerminal] = useState<any>(null);
  const [fitAddon, setFitAddon] = useState<any>(null);
    const [isInitialized, setIsInitialized] = useState(false);
  const { isConnected, subscribe, unsubscribe, send } = useWebSocket();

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
          fontFamily: 'monospace',
          theme: {
            background: '#1e1e1e',
            foreground: '#d4d4d4',
          },
        });

        const fit = new FitAddon();
        const webLinks = new WebLinksAddon();
        
        setTerminal(term);
        setFitAddon(fit);
        
        term.loadAddon(fit);
        term.loadAddon(webLinks);
        
        if (terminalRef.current) {
        term.open(terminalRef.current);
      }
        fit.fit();
        
        // Handle resize
        const handleResize = () => {
          if (fit) {
            fit.fit();
          }
        };
        
        window.addEventListener('resize', handleResize);
        
        // Write welcome message
        term.writeln('\x1b[1;32mWelcome to Procman Terminal\x1b[0m');
        term.writeln(`Session: ${sessionId}`);
        term.writeln(`Process: ${processId}`);
        term.writeln('');
        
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
    
    const handleMessage = (data: any) => {
      if (data.session_id === sessionId && data.type === 'output') {
        // Write data to terminal
        terminal.write(data.data);
      }
    };
    
    // Set up WebSocket message handler
    subscribe(`terminal:${sessionId}`);
    
    return () => {
      unsubscribe(`terminal:${sessionId}`);
    };
  }, [sessionId, isInitialized, isConnected, terminal, subscribe, unsubscribe]);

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
    
    terminal.onData(handleData);
    
    return () => {
      terminal.offData(handleData);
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
    <div style={{ height: '400px' }}>
      <div
        ref={terminalRef}
        style={{
          height: '100%',
          background: '#1e1e1e',
          borderRadius: '4px',
        }}
      />
    </div>
  );
});

TerminalComponent.displayName = 'TerminalComponent';

export default TerminalComponent;