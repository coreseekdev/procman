import React, { useEffect, useState } from 'react';
import { Table, Button, Space, Tag, Modal, message, Popconfirm } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useApp } from '@/contexts/AppContext';
import { Process } from '@/types';
import {
  PlayCircleOutlined,
  PauseCircleOutlined,
  ReloadOutlined,
  DeleteOutlined,
  EyeOutlined,
} from '@ant-design/icons';

const Processes: React.FC = () => {
  const { state, refreshProcesses, startProcess, stopProcess, restartProcess } = useApp();
  const [loading, setLoading] = useState(false);
  const [selectedProcess, setSelectedProcess] = useState<Process | null>(null);
  const [logsModalVisible, setLogsModalVisible] = useState(false);
  const [logsLoading, setLogsLoading] = useState(false);
  const [logs, setLogs] = useState<string>('');

  const handleRefresh = async () => {
    setLoading(true);
    try {
      await refreshProcesses();
    } finally {
      setLoading(false);
    }
  };

  const handleStart = async (id: string) => {
    try {
      await startProcess(id);
      message.success('Process started successfully');
    } catch (error) {
      message.error('Failed to start process');
    }
  };

  const handleStop = async (id: string) => {
    try {
      await stopProcess(id);
      message.success('Process stopped successfully');
    } catch (error) {
      message.error('Failed to stop process');
    }
  };

  const handleRestart = async (id: string) => {
    try {
      await restartProcess(id);
      message.success('Process restarted successfully');
    } catch (error) {
      message.error('Failed to restart process');
    }
  };

  const handleViewLogs = async (process: Process) => {
    setSelectedProcess(process);
    setLogsModalVisible(true);
    setLogsLoading(true);
    
    try {
      // Import api dynamically to avoid circular dependency
      const { api } = await import('@/utils/api');
      const response = await api.getProcessLogs(process.id);
      setLogs(response.logs);
    } catch (error) {
      message.error('Failed to fetch logs');
      setLogs('No logs available');
    } finally {
      setLogsLoading(false);
    }
  };

  const getStatusColor = (state: string) => {
    switch (state) {
      case 'running':
        return 'green';
      case 'stopped':
        return 'red';
      case 'failed':
        return 'orange';
      case 'restarting':
        return 'blue';
      default:
        return 'default';
    }
  };

  const columns: ColumnsType<Process> = [
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
      render: (text, record) => (
        <div>
          <div style={{ fontWeight: 'bold' }}>{text}</div>
          <div style={{ fontSize: '12px', color: '#666' }}>
            PID: {record.pid || '-'}
          </div>
        </div>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'state',
      key: 'state',
      render: (state: string) => (
        <Tag color={getStatusColor(state)}>{state}</Tag>
      ),
    },
    {
      title: 'Port',
      dataIndex: 'port',
      key: 'port',
      render: (port: number) => port || '-',
    },
    {
      title: 'Uptime',
      dataIndex: 'uptime',
      key: 'uptime',
    },
    {
      title: 'Command',
      dataIndex: 'command',
      key: 'command',
      ellipsis: true,
      render: (command: string) => (
        <div style={{ 
          fontFamily: 'monospace', 
          fontSize: '12px',
          maxWidth: '300px',
          overflow: 'hidden',
          textOverflow: 'ellipsis',
          whiteSpace: 'nowrap'
        }}>
          {command}
        </div>
      ),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Space size="middle">
          {record.state === 'stopped' || record.state === 'failed' ? (
            <Button
              type="primary"
              size="small"
              icon={<PlayCircleOutlined />}
              onClick={() => handleStart(record.id)}
            >
              Start
            </Button>
          ) : (
            <Button
              size="small"
              icon={<PauseCircleOutlined />}
              onClick={() => handleStop(record.id)}
            >
              Stop
            </Button>
          )}
          <Button
            size="small"
            icon={<ReloadOutlined />}
            onClick={() => handleRestart(record.id)}
          >
            Restart
          </Button>
          <Button
            size="small"
            icon={<EyeOutlined />}
            onClick={() => handleViewLogs(record)}
          >
            Logs
          </Button>
        </Space>
      ),
    },
  ];

  // Auto-refresh every 5 seconds
  useEffect(() => {
    const interval = setInterval(handleRefresh, 5000);
    return () => clearInterval(interval);
  }, []);

  return (
    <div>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between' }}>
        <h2>Process Management</h2>
        <Button
          type="primary"
          icon={<ReloadOutlined />}
          onClick={handleRefresh}
          loading={loading}
        >
          Refresh
        </Button>
      </div>

      <Table
        columns={columns}
        dataSource={state.processes}
        rowKey="id"
        loading={loading}
        pagination={{
          showSizeChanger: true,
          showQuickJumper: true,
          showTotal: (total, range) =>
            `${range[0]}-${range[1]} of ${total} processes`,
        }}
      />

      <Modal
        title={`Logs for ${selectedProcess?.name}`}
        open={logsModalVisible}
        onCancel={() => setLogsModalVisible(false)}
        footer={null}
        width={800}
      >
        <div className="log-viewer" style={{ height: 400, overflow: 'auto' }}>
          {logsLoading ? (
            <div className="loading-container">
              Loading logs...
            </div>
          ) : (
            <pre style={{ margin: 0, whiteSpace: 'pre-wrap' }}>{logs}</pre>
          )}
        </div>
      </Modal>
    </div>
  );
};

export default Processes;