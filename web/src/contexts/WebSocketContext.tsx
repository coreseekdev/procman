import React, { createContext, useContext, useEffect, useState } from 'react';
import { wsClient } from '@/utils/websocket';
import { WebSocketMessage } from '@/types';

// Context interface
interface WebSocketContextType {
  isConnected: boolean;
  connect: () => void;
  disconnect: () => void;
  subscribe: (topic: string) => void;
  unsubscribe: (topic: string) => void;
  send: (message: any) => void;
  onMessage: (callback: (message: WebSocketMessage) => void) => () => void;
  onProcessUpdate: (callback: (data: any) => void) => () => void;
  onLogEntry: (callback: (data: any) => void) => () => void;
  onTerminal: (callback: (data: any) => void) => () => void;
}

// Create context
const WebSocketContext = createContext<WebSocketContextType | undefined>(undefined);

// Provider component
interface WebSocketProviderProps {
  children: React.ReactNode;
}

export const WebSocketProvider: React.FC<WebSocketProviderProps> = ({ children }) => {
  const [isConnected, setIsConnected] = useState(false);

  // Set up event handlers
  useEffect(() => {
    wsClient.onConnect = () => {
      setIsConnected(true);
    };

    wsClient.onDisconnect = () => {
      setIsConnected(false);
    };

    wsClient.onMaxReconnectReached = () => {
      console.error('WebSocket connection failed permanently');
    };

    // Check for authentication before connecting
    const token = localStorage.getItem('auth_token');
    if (token) {
      wsClient.connect();
    }

    // Cleanup on unmount
    return () => {
      wsClient.disconnect();
    };
  }, []);

  // Listen for authentication changes
  useEffect(() => {
    const handleStorageChange = () => {
      const token = localStorage.getItem('auth_token');
      if (token && !wsClient.connected()) {
        wsClient.connect();
      } else if (!token && wsClient.connected()) {
        wsClient.disconnect();
      }
    };

    window.addEventListener('storage', handleStorageChange);
    
    // Custom event for when auth changes in the same window
    window.addEventListener('authChange', handleStorageChange);

    return () => {
      window.removeEventListener('storage', handleStorageChange);
      window.removeEventListener('authChange', handleStorageChange);
    };
  }, []);

  const connect = () => {
    wsClient.connect();
  };

  const disconnect = () => {
    wsClient.disconnect();
  };

  const subscribe = (topic: string) => {
    wsClient.subscribe(topic);
  };

  const unsubscribe = (topic: string) => {
    wsClient.unsubscribe(topic);
  };

  const send = (message: any) => {
    wsClient.send(message);
  };

  const onMessage = (callback: (message: WebSocketMessage) => void) => {
    wsClient.onMessage = callback;
    return () => {
      wsClient.onMessage = undefined;
    };
  };

  const onProcessUpdate = (callback: (data: any) => void) => {
    wsClient.onProcessUpdate = callback;
    return () => {
      wsClient.onProcessUpdate = undefined;
    };
  };

  const onLogEntry = (callback: (data: any) => void) => {
    wsClient.onLogEntry = callback;
    return () => {
      wsClient.onLogEntry = undefined;
    };
  };

  const onTerminal = (callback: (data: any) => void) => {
    wsClient.onTerminal = callback;
    return () => {
      wsClient.onTerminal = undefined;
    };
  };

  return (
    <WebSocketContext.Provider
      value={{
        isConnected,
        connect,
        disconnect,
        subscribe,
        unsubscribe,
        send,
        onMessage,
        onProcessUpdate,
        onLogEntry,
        onTerminal,
      }}
    >
      {children}
    </WebSocketContext.Provider>
  );
};

// Hook to use WebSocket context
export const useWebSocket = (): WebSocketContextType => {
  const context = useContext(WebSocketContext);
  if (!context) {
    throw new Error('useWebSocket must be used within a WebSocketProvider');
  }
  return context;
};

export default WebSocketContext;