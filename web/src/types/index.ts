// Process types
export interface Process {
  id: string;
  name: string;
  state: 'running' | 'stopped' | 'failed' | 'restarting';
  pid?: number;
  port?: number;
  uptime: string;
  command: string;
  exitCode?: number;
  restartCount: number;
  startTime: string;
  endTime?: string;
  dependencies?: string[];
  env?: Record<string, string>;
}

// Process log entry
export interface LogEntry {
  id: string;
  process_id: string;
  timestamp: string;
  stream: 'stdout' | 'stderr';
  content: string;
  level?: 'error' | 'warn' | 'info' | 'debug';
}

// Terminal session
export interface TerminalSession {
  id: string;
  process_id: string;
  command: string;
  working_dir: string;
  rows: number;
  cols: number;
  is_active: boolean;
  created_time: string;
  last_activity: string;
  uptime: string;
}

// WebSocket message types
export type WebSocketMessageType = 
  | 'process_update'
  | 'log_entry'
  | 'terminal'
  | 'error'
  | 'pong';

export interface WebSocketMessage {
  type: WebSocketMessageType;
  timestamp: string;
  data: any;
  topic?: string;
}

// API response types
export interface ApiResponse<T = any> {
  success: boolean;
  data?: T;
  error?: string;
  message?: string;
}

export interface ProcessListResponse {
  processes: Process[];
  count: number;
}

export interface LogsResponse {
  message: string;
  process: string;
  logs: string;
  totalLines: number;
  shownLines?: number;
  entries?: LogEntry[];
}

// Terminal session creation request
export interface CreateTerminalRequest {
  process_id: string;
  command: string;
  env?: string[];
  rows?: number;
  cols?: number;
  working_dir?: string;
}

// Terminal resize request
export interface TerminalResizeRequest {
  rows: number;
  cols: number;
}

// Terminal input message
export interface TerminalInputMessage {
  type: 'input' | 'resize';
  data: string | TerminalResizeRequest;
}

// App state
export interface AppState {
  processes: Process[];
  terminalSessions: TerminalSession[];
  selectedProcess: string | null;
  selectedTerminal: string | null;
  isConnected: boolean;
}