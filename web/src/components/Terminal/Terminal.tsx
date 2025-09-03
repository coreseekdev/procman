import React, { useEffect, useRef, useState, forwardRef, useImperativeHandle } from 'react';
import { Card, message } from 'antd';
import { useWebSocket } from '@/contexts/WebSocketContext';

interface TerminalComponentProps {
  sessionId: string;
  processId: string;
}

const TerminalComponent = forwardRef<any, TerminalComponentProps>(({ sessionId, processId }, ref) => {
  const terminalRef = useRef<HTMLDivElement>(null);
  const [fitAddon, setFitAddon] = useState<any>(null);
  const [webLinksAddon, setWebLinksAddon] = useState<any>(null);
  const [isInitialized, setIsInitialized] = useState(false);
  const { isConnected, subscribe, unsubscribe } = useWebSocket();

  // Initialize terminal
  useEffect(() => {
    if (!terminalRef.current || isInitialized) return;

    const initializeTerminal = async () => {
      try {
        // Dynamically import xterm to avoid SSR issues
        const { Terminal } = await import('xterm');
        const { FitAddon } = await import('xterm-addon-fit');
        const { WebLinksAddon } = await import('xterm-addon-web-links');
        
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
        
        setFitAddon(fit);
        setWebLinksAddon(webLinks);
        
        term.loadAddon(fit);
        term.loadAddon(webLinks);
        
        term.open(terminalRef.current);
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
    
    const topic = `terminal:${sessionId}`;
    subscribe(topic);
    
    return () => {
      unsubscribe(topic);
    };
  }, [isInitialized, isConnected, sessionId, subscribe, unsubscribe]);

  // Handle terminal data from WebSocket
  useEffect(() => {
    const handleMessage = (data: any) => {
      if (data.session_id === sessionId && data.type === 'output') {
        // Write data to terminal
        // This will be implemented when we connect the terminal to WebSocket
      }
    };
    
    // Set up WebSocket message handler
    // This will be implemented in the next step
    
    return () => {
      // Cleanup
    };
  }, [sessionId, isInitialized]);

  // Expose terminal methods to parent
  useImperativeHandle(ref, () => ({
    write: (data: string) => {
      // Write data to terminal
    },
    resize: (rows: number, cols: number) => {
      // Resize terminal
      if (fitAddon) {
        fitAddon.fit();
      }
    },
    focus: () => {
      // Focus terminal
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