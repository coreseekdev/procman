import { io, Socket } from 'socket.io-client';
import { WebSocketMessage, TerminalSession } from '@/types';

export class WebSocketClient {
  private socket: Socket | null = null;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 1000;
  private isConnected = false;

  constructor(private url: string = '') {}

  connect(): void {
    if (this.socket?.connected) {
      return;
    }

    this.socket = io(this.url, {
      transports: ['websocket'],
      upgrade: false,
      rememberUpgrade: false,
    });

    this.socket.on('connect', () => {
      console.log('WebSocket connected');
      this.isConnected = true;
      this.reconnectAttempts = 0;
      this.onConnect?.();
    });

    this.socket.on('disconnect', (reason) => {
      console.log('WebSocket disconnected:', reason);
      this.isConnected = false;
      this.onDisconnect?.(reason);
      
      if (reason === 'io server disconnect') {
        // Server initiated disconnect, don't reconnect
        return;
      }
      
      this.attemptReconnect();
    });

    this.socket.on('connect_error', (error) => {
      console.error('WebSocket connection error:', error);
      this.isConnected = false;
      this.onError?.(error);
      this.attemptReconnect();
    });

    // Default message handlers
    this.socket.on('message', (message: WebSocketMessage) => {
      this.onMessage?.(message);
    });

    // Process update handler
    this.socket.on('process_update', (data: any) => {
      this.onProcessUpdate?.(data);
    });

    // Log entry handler
    this.socket.on('log_entry', (data: any) => {
      this.onLogEntry?.(data);
    });

    // Terminal handler
    this.socket.on('terminal', (data: any) => {
      this.onTerminal?.(data);
    });
  }

  disconnect(): void {
    if (this.socket) {
      this.socket.disconnect();
      this.socket = null;
      this.isConnected = false;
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

    setTimeout(() => {
      this.connect();
    }, this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1));
  }

  // Subscription methods
  subscribe(topic: string): void {
    if (this.socket?.connected) {
      this.socket.emit('subscribe', { topic });
    }
  }

  unsubscribe(topic: string): void {
    if (this.socket?.connected) {
      this.socket.emit('unsubscribe', { topic });
    }
  }

  send(message: any): void {
    if (this.socket?.connected) {
      this.socket.emit('message', message);
    }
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
    if (this.socket?.connected) {
      this.socket.emit('terminal_input', {
        session_id: sessionId,
        data,
      });
    }
  }

  // Send terminal resize
  resizeTerminal(sessionId: string, rows: number, cols: number): void {
    if (this.socket?.connected) {
      this.socket.emit('terminal_resize', {
        session_id: sessionId,
        rows,
        cols,
      });
    }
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