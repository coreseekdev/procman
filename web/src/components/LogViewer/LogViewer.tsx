import React, { useEffect, useState, useRef } from 'react';
import { 
  Card, 
  Select, 
  Button, 
  Space, 
  Tag, 
  Typography, 
  Spin, 
  Empty,
  Badge,
  Switch,
  InputNumber,
  Divider
} from 'antd';
import { 
  PlayCircleOutlined, 
  PauseCircleOutlined, 
  ClearOutlined,
  DownloadOutlined,
  EyeOutlined,
  FileTextOutlined
} from '@ant-design/icons';
import { useWebSocket } from '@/contexts/WebSocketContext';
import { useApp } from '@/contexts/AppContext';

const { Option } = Select;
const { Text } = Typography;

interface LogEntry {
  timestamp: string;
  level: 'info' | 'warn' | 'error' | 'debug';
  message: string;
  process?: string;
}

const LogViewer: React.FC = () => {
  const [selectedProcess, setSelectedProcess] = useState<string>('all');
  const [logLevel, setLogLevel] = useState<string>('all');
  const [isAutoScroll, setIsAutoScroll] = useState<boolean>(true);
  const [maxLines, setMaxLines] = useState<number>(1000);
  const [isPaused, setIsPaused] = useState<boolean>(false);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const logContainerRef = useRef<HTMLDivElement>(null);
  const { isConnected, subscribe, unsubscribe, onLogEntry } = useWebSocket();
  const { state } = useApp();

  // Process options
  const processOptions = [
    { value: 'all', label: 'All Processes' },
    ...state.processes.map(proc => ({
      value: proc.id,
      label: proc.name
    }))
  ];

  // Subscribe to log updates
  useEffect(() => {
    if (!isConnected) return;

    // Subscribe to all logs
    subscribe('logs:all');
    
    // Subscribe to individual process logs
    state.processes.forEach(proc => {
      subscribe(`logs:${proc.id}`);
    });

    return () => {
      unsubscribe('logs:all');
      state.processes.forEach(proc => {
        unsubscribe(`logs:${proc.id}`);
      });
    };
  }, [isConnected, state.processes, subscribe, unsubscribe]);

  // Handle incoming log messages
  useEffect(() => {
    const handleLogMessage = (data: any) => {
      if (isPaused) return;

      // The backend wraps log entries in an 'entry' field
      const entry = data.entry || data;
      
      const logEntry: LogEntry = {
        timestamp: entry.timestamp || data.timestamp || new Date().toISOString(),
        level: entry.level || data.level || 'info',
        message: entry.content || entry.message || data.content || data.message || '',
        process: data.process_id || entry.process_id || data.process || entry.process || 'unknown'
      };

      setLogs(prevLogs => {
        const newLogs = [...prevLogs, logEntry];
        
        // Limit the number of logs
        if (newLogs.length > maxLines) {
          return newLogs.slice(-maxLines);
        }
        
        return newLogs;
      });
    };

    // Set up WebSocket message handler for logs
    const cleanup = onLogEntry(handleLogMessage);
    
    return () => {
      cleanup();
    };
  }, [isPaused, maxLines, onLogEntry]);

  // Auto-scroll to bottom
  useEffect(() => {
    if (isAutoScroll && logContainerRef.current) {
      logContainerRef.current.scrollTop = logContainerRef.current.scrollHeight;
    }
  }, [logs, isAutoScroll]);

  const clearLogs = () => {
    setLogs([]);
  };

  const downloadLogs = () => {
    const logText = logs
      .map(log => `[${log.timestamp}] [${log.level.toUpperCase()}]${log.process ? ` [${log.process}]` : ''} ${log.message}`)
      .join('\n');
    
    const blob = new Blob([logText], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `procman-logs-${new Date().toISOString().split('T')[0]}.log`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const filteredLogs = logs.filter(log => {
    if (selectedProcess !== 'all' && log.process !== selectedProcess) {
      return false;
    }
    if (logLevel !== 'all' && log.level !== logLevel) {
      return false;
    }
    return true;
  });

  const getLogLevelColor = (level: string) => {
    switch (level) {
      case 'error': return 'red';
      case 'warn': return 'orange';
      case 'info': return 'blue';
      case 'debug': return 'gray';
      default: return 'default';
    }
  };

  return (
    <Card 
      title={
        <Space>
          <FileTextOutlined />
          Real-time Log Viewer
          <Badge 
            count={filteredLogs.length} 
            overflowCount={9999}
            style={{ backgroundColor: '#52c41a' }}
          />
        </Space>
      }
      extra={
        <Space>
          <Button 
            icon={isPaused ? <PlayCircleOutlined /> : <PauseCircleOutlined />}
            onClick={() => setIsPaused(!isPaused)}
            type={isPaused ? 'primary' : 'default'}
          >
            {isPaused ? 'Resume' : 'Pause'}
          </Button>
          <Button icon={<ClearOutlined />} onClick={clearLogs}>
            Clear
          </Button>
          <Button icon={<DownloadOutlined />} onClick={downloadLogs}>
            Export
          </Button>
        </Space>
      }
    >
      <div style={{ marginBottom: 16 }}>
        <Space wrap>
          <Select
            value={selectedProcess}
            onChange={setSelectedProcess}
            style={{ width: 200 }}
            placeholder="Select process"
          >
            {processOptions.map(option => (
              <Option key={option.value} value={option.value}>
                {option.label}
              </Option>
            ))}
          </Select>
          
          <Select
            value={logLevel}
            onChange={setLogLevel}
            style={{ width: 120 }}
            placeholder="Log level"
          >
            <Option value="all">All Levels</Option>
            <Option value="debug">Debug</Option>
            <Option value="info">Info</Option>
            <Option value="warn">Warning</Option>
            <Option value="error">Error</Option>
          </Select>
          
          <div style={{ display: 'flex', alignItems: 'center' }}>
            <Text style={{ marginRight: 8 }}>Auto-scroll:</Text>
            <Switch checked={isAutoScroll} onChange={setIsAutoScroll} />
          </div>
          
          <div style={{ display: 'flex', alignItems: 'center' }}>
            <Text style={{ marginRight: 8 }}>Max lines:</Text>
            <InputNumber
              value={maxLines}
              onChange={(value) => setMaxLines(value || 1000)}
              min={100}
              max={10000}
              step={100}
              style={{ width: 100 }}
            />
          </div>
        </Space>
      </div>

      <Divider />

      <div
        ref={logContainerRef}
        style={{
          height: 'calc(100vh - 350px)',
          overflow: 'auto',
          backgroundColor: '#000',
          color: '#fff',
          padding: '16px',
          fontFamily: 'monospace',
          fontSize: '13px',
          lineHeight: '1.5',
          borderRadius: '4px'
        }}
      >
        {filteredLogs.length === 0 ? (
          <div style={{ 
            display: 'flex', 
            justifyContent: 'center', 
            alignItems: 'center', 
            height: '100%' 
          }}>
            <Empty description="No logs available" />
          </div>
        ) : (
          filteredLogs.map((log, index) => (
            <div key={index} style={{ marginBottom: '4px' }}>
              <Text code style={{ 
                color: '#666', 
                fontSize: '11px',
                marginRight: '8px' 
              }}>
                {new Date(log.timestamp).toLocaleTimeString()}
              </Text>
              <Tag color={getLogLevelColor(log.level)} style={{ marginRight: '8px' }}>
                {log.level.toUpperCase()}
              </Tag>
              {log.process && (
                <Tag style={{ marginRight: '8px' }}>
                  {log.process}
                </Tag>
              )}
              <Text style={{ color: '#fff', wordBreak: 'break-word' }}>
                {log.message}
              </Text>
            </div>
          ))
        )}
      </div>
    </Card>
  );
};

export default LogViewer;