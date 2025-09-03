import { WebSocketMessage, TerminalSession } from '@/types';

export class WebSocketClient {
  private socket: WebSocket | null = null;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 1000;
  private isConnected = false;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private messageQueue: any[] = [];

  constructor(private url: string = 'ws://localhost:8080/ws') {}

  connect(): void {
    if (this.socket?.readyState === WebSocket.OPEN) {
      return;
    }

    // Get auth token
    const token = localStorage.getItem('auth_token');
    const wsUrl = token ? `${this.url}?token=${token}` : this.url;
    
    this.socket = new WebSocket(wsUrl);

    this.socket.onopen = () => {
      console.log('WebSocket connected');
      this.isConnected = true;
      this.reconnectAttempts = 0;
      this.onConnect?.();
      
      // Send any queued messages
      this.messageQueue.forEach(message => {
        this.send(message);
      });
      this.messageQueue = [];
    };

    this.socket.onclose = (event) => {
      console.log('WebSocket disconnected:', event.code, event.reason);
      this.isConnected = false;
      this.onDisconnect?.(event.reason);
      
      // Don't reconnect on clean close or authentication failure
      if (event.code !== 1000 && event.code !== 1008) {
        this.attemptReconnect();
      }
    };

    this.socket.onerror = (error) => {
      console.error('WebSocket error:', error);
      this.isConnected = false;
      this.onError?.(new Error('WebSocket error'));
    };

    this.socket.onmessage = (event) => {
      try {
        const message: WebSocketMessage = JSON.parse(event.data);
        
        // Route message based on type
        switch (message.type) {
          case 'process_update':
            this.onProcessUpdate?.(message.data);
            break;
          case 'log_entry':
            this.onLogEntry?.(message.data);
            break;
          case 'terminal':
            this.onTerminal?.(message.data);
            break;
          default:
            this.onMessage?.(message);
        }
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };
  }

  disconnect(): void {
    if (this.socket) {
      this.socket.close(1000, 'Client disconnect');
      this.socket = null;
      this.isConnected = false;
      if (this.reconnectTimer) {
        clearTimeout(this.reconnectTimer);
        this.reconnectTimer = null;
      }
    }
  }

  private attemptReconnect(): void {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('Max reconnection attempts reached');
      this.onMaxReconnectReached?.();
      return;
    }

    this.reconnectAttempts++;
    console.log(`Attempting to reconnect... (${this.reconnectAttempts}/${this.maxReconnectAttempts})`);

    this.reconnectTimer = setTimeout(() => {
      this.connect();
    }, this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1));
  }

  // Send a message
  send(message: any): void {
    if (this.socket?.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify(message));
    } else {
      // Queue message if not connected
      this.messageQueue.push(message);
    }
  }

  // Subscription methods
  subscribe(topic: string): void {
    this.send({
      type: 'subscribe',
      data: { topic }
    });
  }

  unsubscribe(topic: string): void {
    this.send({
      type: 'unsubscribe',
      data: { topic }
    });
  }

  // Terminal subscriptions
  subscribeToTerminal(sessionId: string): void {
    this.subscribe(`terminal:${sessionId}`);
  }

  unsubscribeFromTerminal(sessionId: string): void {
    this.unsubscribe(`terminal:${sessionId}`);
  }

  subscribeToLogs(processId: string): void {
    this.subscribe(`logs:${processId}`);
  }

  unsubscribeFromLogs(processId: string): void {
    this.unsubscribe(`logs:${processId}`);
  }

  // Send terminal input
  sendTerminalInput(sessionId: string, data: string): void {
    this.send({
      type: 'terminal_input',
      data: {
        session_id: sessionId,
        data: data,
      }
    });
  }

  // Send terminal resize
  resizeTerminal(sessionId: string, rows: number, cols: number): void {
    this.send({
      type: 'terminal_resize',
      data: {
        session_id: sessionId,
        rows: rows,
        cols: cols,
      }
    });
  }

  // Connection status
  connected(): boolean {
    return this.isConnected;
  }

  // Event handlers
  onConnect?: () => void;
  onDisconnect?: (reason: string) => void;
  onError?: (error: Error) => void;
  onMessage?: (message: WebSocketMessage) => void;
  onProcessUpdate?: (data: any) => void;
  onLogEntry?: (data: any) => void;
  onTerminal?: (data: any) => void;
  onMaxReconnectReached?: () => void;
}

// Global WebSocket client instance
export const wsClient = new WebSocketClient();
export default wsClient;