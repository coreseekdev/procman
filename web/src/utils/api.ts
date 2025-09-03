import axios, { AxiosInstance, AxiosResponse } from 'axios';
import { Process, LogEntry, TerminalSession, CreateTerminalRequest, ApiResponse, ProcessListResponse, LogsResponse } from '@/types';

class ApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: '/api/v1',
      timeout: 10000,
    });

    // Request interceptor
    this.client.interceptors.request.use(
      (config) => {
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

    // Response interceptor
    this.client.interceptors.response.use(
      (response: AxiosResponse) => {
        return response;
      },
      (error) => {
        if (error.response?.status === 401) {
          // Handle unauthorized
          localStorage.removeItem('auth_token');
          window.location.href = '/login';
        }
        return Promise.reject(error);
      }
    );
  }

  // Process management
  async getProcesses(): Promise<Process[]> {
    const response = await this.client.get<ProcessListResponse>('/processes');
    return response.data.processes;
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
}

export const api = new ApiClient();
export default api;