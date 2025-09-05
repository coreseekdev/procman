import axios, { AxiosInstance, AxiosResponse } from 'axios';
import { Process, LogEntry, TerminalSession, CreateTerminalRequest, ApiResponse, ProcessListResponse, LogsResponse } from '@/types';

// Authentication types
export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user: {
    id: string;
    username: string;
    role: string;
  };
}

export interface User {
  id: string;
  username: string;
  role: string;
}

class ApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: '/api/v1',
      timeout: 10000,
    });

    // Request interceptor
    this.client.interceptors.request.use(
      async (config) => {
        // Add auth token if available
        const token = localStorage.getItem('auth_token');
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => {
        return Promise.reject(error);
      }
    );

    // Response interceptor with token refresh
    this.client.interceptors.response.use(
      (response: AxiosResponse) => {
        return response;
      },
      async (error) => {
        const originalRequest = error.config;
        
        // If error is 401 and we haven't tried to refresh the token yet
        if (error.response?.status === 401 && !originalRequest._retry) {
          originalRequest._retry = true;
          
          try {
            // Try to refresh the token
            const { token: newToken } = await this.refreshToken();
            localStorage.setItem('auth_token', newToken);
            
            // Update the authorization header
            originalRequest.headers.Authorization = `Bearer ${newToken}`;
            
            // Retry the original request
            return this.client(originalRequest);
          } catch (refreshError) {
            // If refresh fails, clear token and redirect to login
            localStorage.removeItem('auth_token');
            localStorage.removeItem('user');
            window.location.href = '/login';
            return Promise.reject(refreshError);
          }
        }
        
        return Promise.reject(error);
      }
    );
  }

  // Process management
  async getProcesses(): Promise<Process[]> {
    const response = await this.client.get<ProcessListResponse>('/processes');
    // Convert processes object to array
    const processesObj = response.data.processes;
    if (Array.isArray(processesObj)) {
      return processesObj;
    }
    // If processes is an object, convert to array
    return Object.values(processesObj || {});
  }

  async getProcess(id: string): Promise<Process> {
    const response = await this.client.get<Process>(`/processes/${id}`);
    return response.data;
  }

  async startProcess(id: string): Promise<void> {
    await this.client.post(`/processes/${id}/start`);
  }

  async stopProcess(id: string): Promise<void> {
    await this.client.post(`/processes/${id}/stop`);
  }

  async restartProcess(id: string): Promise<void> {
    await this.client.post(`/processes/${id}/restart`);
  }

  async getProcessLogs(id: string, lines?: number): Promise<LogsResponse> {
    const params = lines ? { lines } : {};
    const response = await this.client.get<LogsResponse>(`/processes/${id}/logs`, { params });
    return response.data;
  }

  // Terminal management
  async createTerminal(request: CreateTerminalRequest): Promise<{ session_id: string; info: TerminalSession }> {
    const response = await this.client.post('/terminal/sessions', request);
    return response.data;
  }

  async getTerminals(): Promise<TerminalSession[]> {
    const response = await this.client.get<{ sessions: TerminalSession[] }>('/terminal/sessions');
    return response.data.sessions;
  }

  async getTerminal(id: string): Promise<TerminalSession> {
    const response = await this.client.get<{ session: TerminalSession }>(`/terminal/sessions/${id}`);
    return response.data.session;
  }

  async closeTerminal(id: string): Promise<void> {
    await this.client.delete(`/terminal/sessions/${id}`);
  }

  async resizeTerminal(id: string, rows: number, cols: number): Promise<void> {
    await this.client.post(`/terminal/sessions/${id}/resize`, { rows, cols });
  }

  async sendTerminalInput(id: string, data: string): Promise<void> {
    await this.client.post(`/terminal/sessions/${id}/input`, { data });
  }

  // Health check
  async healthCheck(): Promise<{ status: string }> {
    const response = await this.client.get<{ status: string }>('/health');
    return response.data;
  }

  // Authentication
  async login(username: string, password: string): Promise<LoginResponse> {
    // Create a new axios instance without auth interceptor for login
    const authClient = axios.create({
      baseURL: '/',
      timeout: 10000,
    });
    
    const response = await authClient.post<LoginResponse>('/auth/login', {
      username,
      password,
    });
    return response.data;
  }

  async refreshToken(): Promise<{ token: string }> {
    const token = localStorage.getItem('auth_token');
    if (!token) {
      throw new Error('No refresh token available');
    }

    // Create a new axios instance without auth interceptor for refresh
    const authClient = axios.create({
      baseURL: '/',
      timeout: 10000,
    });

    const response = await authClient.post<{ token: string }>('/auth/refresh', {}, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
    return response.data;
  }

  async getCurrentUser(): Promise<User> {
    const response = await this.client.get<User>('/auth/me');
    return response.data;
  }

  async logout(): Promise<void> {
    await this.client.post('/auth/logout');
  }

  // User management (admin only)
  async getUsers(): Promise<{ users: User[] }> {
    const response = await this.client.get<{ users: User[] }>('/admin/users');
    return response.data;
  }

  async createUser(userData: {
    username: string;
    password: string;
    email: string;
    role: string;
  }): Promise<User> {
    const response = await this.client.post<User>('/admin/users', userData);
    return response.data;
  }

  async updateUser(id: string, userData: {
    username?: string;
    email?: string;
    role?: string;
    isActive?: boolean;
  }): Promise<User> {
    const response = await this.client.put<User>(`/admin/users/${id}`, userData);
    return response.data;
  }

  async deleteUser(id: string): Promise<void> {
    await this.client.delete(`/admin/users/${id}`);
  }

  async changePassword(id: string, passwordData: {
    currentPassword: string;
    newPassword: string;
  }): Promise<void> {
    await this.client.post(`/users/${id}/password`, passwordData);
  }

  // Environment file management
  async getEnvFile(): Promise<{ content: string; filePath: string }> {
    const response = await this.client.get<{ content: string; filePath: string }>('/env');
    return response.data;
  }

  async saveEnvFile(content: string): Promise<{ message: string; filePath: string }> {
    const response = await this.client.post<{ message: string; filePath: string }>('/env', { content });
    return response.data;
  }

  // Terminal session management
  async getTerminalSessions(): Promise<{ sessions: any[]; count: number }> {
    const response = await this.client.get<{ sessions: any[]; count: number }>('/terminal/sessions');
    return response.data;
  }

  async createNewTerminal(rows: number = 24, cols: number = 80): Promise<{ session_id: string; session_key: string; info: any }> {
    const response = await this.client.post<{ session_id: string; session_key: string; info: any }>('/terminal/sessions/new', { rows, cols });
    return response.data;
  }

  async closeTerminalSession(sessionId: string): Promise<{ message: string }> {
    const response = await this.client.delete<{ message: string }>(`/terminal/sessions/${sessionId}`);
    return response.data;
  }
}

export const api = new ApiClient();
export default api;