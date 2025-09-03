import React, { useState, useEffect } from 'react';
import { Card, Select, Button, Input, Spin } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import { useApp } from '@/contexts/AppContext';
import { Process } from '@/types';

const { Option } = Select;
const { TextArea } = Input;

const Logs: React.FC = () => {
  const { state } = useApp();
  const [selectedProcess, setSelectedProcess] = useState<string>('');
  const [logs, setLogs] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [autoRefresh, setAutoRefresh] = useState(false);

  const fetchLogs = async (processId: string, lines?: number) => {
    setLoading(true);
    try {
      const { api } = await import('@/utils/api');
      const response = await api.getProcessLogs(processId, lines);
      setLogs(response.logs);
    } catch (error) {
      setLogs('Failed to fetch logs');
    } finally {
      setLoading(false);
    }
  };

  const handleProcessChange = (processId: string) => {
    setSelectedProcess(processId);
    if (processId) {
      fetchLogs(processId);
    } else {
      setLogs('');
    }
  };

  const handleRefresh = () => {
    if (selectedProcess) {
      fetchLogs(selectedProcess);
    }
  };

  // Auto-refresh logs
  useEffect(() => {
    let interval: NodeJS.Timeout;
    if (autoRefresh && selectedProcess) {
      interval = setInterval(() => {
        fetchLogs(selectedProcess);
      }, 2000);
    }
    return () => {
      if (interval) {
        clearInterval(interval);
      }
    };
  }, [autoRefresh, selectedProcess]);

  return (
    <div>
      <Card title="Process Logs" size="small" style={{ marginBottom: 16 }}>
        <Select
          style={{ width: 200, marginRight: 16 }}
          placeholder="Select a process"
          value={selectedProcess}
          onChange={handleProcessChange}
          allowClear
        >
          {state.processes.map(process => (
            <Option key={process.id} value={process.id}>
              {process.name}
            </Option>
          ))}
        </Select>
        
        <Button
          type="primary"
          icon={<ReloadOutlined />}
          onClick={handleRefresh}
          loading={loading}
          disabled={!selectedProcess}
          style={{ marginRight: 16 }}
        >
          Refresh
        </Button>
        
        <Button
          type={autoRefresh ? 'primary' : 'default'}
          onClick={() => setAutoRefresh(!autoRefresh)}
          disabled={!selectedProcess}
        >
          {autoRefresh ? 'Stop Auto' : 'Auto Refresh'}
        </Button>
      </Card>

      <Card title="Log Output">
        <Spin spinning={loading}>
          <div className="log-viewer">
            {selectedProcess ? (
              <pre style={{ margin: 0, whiteSpace: 'pre-wrap' }}>{logs || 'No logs available'}</pre>
            ) : (
              <div className="empty-state">
                <div className="empty-state-icon">📄</div>
                <div className="empty-state-text">Select a process to view logs</div>
              </div>
            )}
          </div>
        </Spin>
      </Card>
    </div>
  );
};

export default Logs;