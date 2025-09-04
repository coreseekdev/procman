import React, { useEffect, useState } from 'react';
import { 
  Card, 
  Table, 
  Button, 
  Space, 
  Tag, 
  Modal, 
  message, 
  Popconfirm,
  Descriptions,
  Progress,
  Tabs,
  Statistic,
  Row,
  Col,
  Alert,
  Input,
  Select,
  Badge,
  Tooltip
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useApp } from '@/contexts/AppContext';
import { Process } from '@/types';
import {
  PlayCircleOutlined,
  PauseCircleOutlined,
  ReloadOutlined,
  DeleteOutlined,
  EyeOutlined,
  SettingOutlined,
  InfoCircleOutlined,
  DashboardOutlined,
  LineChartOutlined,
  BugOutlined,
  WarningOutlined
} from '@ant-design/icons';

const { Option } = Select;
const { TabPane } = Tabs;
const { Search } = Input;

interface ProcessMetrics {
  cpu: number;
  memory: number;
  uptime: string;
  restarts: number;
}

const ServiceManager: React.FC = () => {
  const { state, refreshProcesses, startProcess, stopProcess, restartProcess } = useApp();
  const [loading, setLoading] = useState(false);
  const [selectedProcess, setSelectedProcess] = useState<Process | null>(null);
  const [detailModalVisible, setDetailModalVisible] = useState(false);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [metrics, setMetrics] = useState<{ [key: string]: ProcessMetrics }>({});

  // Simulate metrics updates
  useEffect(() => {
    const interval = setInterval(() => {
      const newMetrics: { [key: string]: ProcessMetrics } = {};
      state.processes.forEach(proc => {
        if (proc.state === 'running') {
          newMetrics[proc.id] = {
            cpu: Math.random() * 100,
            memory: Math.random() * 1024,
            uptime: proc.startTime ? formatUptimeFromStartTime(proc.startTime) : '0d 0h 0m',
            restarts: proc.restartCount || 0
          };
        }
      });
      setMetrics(newMetrics);
    }, 5000);

    return () => clearInterval(interval);
  }, [state.processes]);

  const formatUptime = (seconds: number) => {
    const days = Math.floor(seconds / 86400);
    const hours = Math.floor((seconds % 86400) / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    return `${days}d ${hours}h ${minutes}m`;
  };

  const formatUptimeFromStartTime = (startTime: string) => {
    try {
      const start = new Date(startTime);
      const now = new Date();
      const uptimeMs = now.getTime() - start.getTime();
      
      if (uptimeMs < 0) return '0d 0h 0m';
      
      const seconds = Math.floor(uptimeMs / 1000);
      return formatUptime(seconds);
    } catch {
      return '0d 0h 0m';
    }
  };

  const handleRefresh = async () => {
    setLoading(true);
    try {
      await refreshProcesses();
      message.success('Processes refreshed');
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

  const showDetails = (process: Process) => {
    setSelectedProcess(process);
    setDetailModalVisible(true);
  };

  const filteredProcesses = state.processes.filter(proc => {
    const matchesSearch = proc.name.toLowerCase().includes(searchText.toLowerCase()) ||
                         proc.id.toLowerCase().includes(searchText.toLowerCase());
    const matchesStatus = statusFilter === 'all' || proc.state === statusFilter;
    return matchesSearch && matchesStatus;
  });

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'running': return 'green';
      case 'stopped': return 'red';
      case 'error': return 'orange';
      default: return 'default';
    }
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'running': return <PlayCircleOutlined />;
      case 'stopped': return <PauseCircleOutlined />;
      case 'error': return <WarningOutlined />;
      default: return <InfoCircleOutlined />;
    }
  };

  const columns: ColumnsType<Process> = [
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
      render: (text, record) => (
        <Space>
          {getStatusIcon(record.state)}
          <span>{text}</span>
        </Space>
      ),
      sorter: (a, b) => a.name.localeCompare(b.name),
    },
    {
      title: 'Status',
      dataIndex: 'state',
      key: 'state',
      render: (state) => (
        <Badge 
          status={getStatusColor(state) as any} 
          text={state.charAt(0).toUpperCase() + state.slice(1)} 
        />
      ),
      filters: [
        { text: 'Running', value: 'running' },
        { text: 'Stopped', value: 'stopped' },
        { text: 'Error', value: 'error' },
      ],
      onFilter: (value, record) => record.state === value,
    },
    {
      title: 'CPU',
      key: 'cpu',
      render: (_, record) => {
        const metric = metrics[record.id];
        return metric ? (
          <Progress 
            percent={Math.round(metric.cpu)} 
            size="small" 
            status={metric.cpu > 80 ? 'exception' : 'normal'}
            showInfo={false}
          />
        ) : '-';
      },
    },
    {
      title: 'Memory',
      key: 'memory',
      render: (_, record) => {
        const metric = metrics[record.id];
        return metric ? `${Math.round(metric.memory)} MB` : '-';
      },
    },
    {
      title: 'Restarts',
      key: 'restarts',
      render: (_, record) => {
        const metric = metrics[record.id];
        return metric ? metric.restarts : '-';
      },
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Space>
          {record.state === 'stopped' ? (
            <Button
              type="primary"
              icon={<PlayCircleOutlined />}
              size="small"
              onClick={() => handleStart(record.id)}
            >
              Start
            </Button>
          ) : (
            <>
              <Button
                icon={<PauseCircleOutlined />}
                size="small"
                onClick={() => handleStop(record.id)}
              >
                Stop
              </Button>
              <Button
                icon={<ReloadOutlined />}
                size="small"
                onClick={() => handleRestart(record.id)}
              >
                Restart
              </Button>
            </>
          )}
          <Button
            icon={<EyeOutlined />}
            size="small"
            onClick={() => showDetails(record)}
          >
            Details
          </Button>
          <Popconfirm
            title="Are you sure to delete this process?"
            onConfirm={() => {
              // Handle delete
              message.success('Process deleted');
            }}
          >
            <Button
              danger
              icon={<DeleteOutlined />}
              size="small"
            >
              Delete
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  // Calculate statistics
  const runningCount = state.processes.filter(p => p.state === 'running').length;
  const stoppedCount = state.processes.filter(p => p.state === 'stopped').length;
  const errorCount = state.processes.filter(p => p.state === 'failed').length;

  return (
    <div style={{ padding: '24px' }}>
      <Row gutter={[16, 16]} style={{ marginBottom: '24px' }}>
        <Col span={6}>
          <Card>
            <Statistic
              title="Total Services"
              value={state.processes.length}
              prefix={<DashboardOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="Running"
              value={runningCount}
              valueStyle={{ color: '#3f8600' }}
              prefix={<PlayCircleOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="Stopped"
              value={stoppedCount}
              valueStyle={{ color: '#cf1322' }}
              prefix={<PauseCircleOutlined />}
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="Errors"
              value={errorCount}
              valueStyle={{ color: '#d46b08' }}
              prefix={<WarningOutlined />}
            />
          </Card>
        </Col>
      </Row>

      <Card>
        <div style={{ marginBottom: '16px', display: 'flex', justifyContent: 'space-between' }}>
          <Space>
            <Search
              placeholder="Search processes..."
              allowClear
              style={{ width: 300 }}
              onChange={(e) => setSearchText(e.target.value)}
            />
            <Select
              value={statusFilter}
              onChange={setStatusFilter}
              style={{ width: 120 }}
            >
              <Option value="all">All Status</Option>
              <Option value="running">Running</Option>
              <Option value="stopped">Stopped</Option>
              <Option value="error">Error</Option>
            </Select>
          </Space>
          <Button
            type="primary"
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={handleRefresh}
          >
            Refresh
          </Button>
        </div>

        <Table
          columns={columns}
          dataSource={filteredProcesses}
          rowKey="id"
          loading={loading}
          pagination={{
            pageSize: 10,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `Total ${total} processes`,
          }}
        />
      </Card>

      <Modal
        title={
          <Space>
            <InfoCircleOutlined />
            Process Details - {selectedProcess?.name}
          </Space>
        }
        open={detailModalVisible}
        onCancel={() => setDetailModalVisible(false)}
        footer={null}
        width={800}
      >
        {selectedProcess && (
          <Tabs defaultActiveKey="1">
            <TabPane tab="Overview" key="1">
              <Descriptions bordered column={2}>
                <Descriptions.Item label="ID">{selectedProcess.id}</Descriptions.Item>
                <Descriptions.Item label="Name">{selectedProcess.name}</Descriptions.Item>
                <Descriptions.Item label="Status">
                  <Badge status={getStatusColor(selectedProcess.state) as any} text={selectedProcess.state} />
                </Descriptions.Item>
                <Descriptions.Item label="Command">{selectedProcess.command}</Descriptions.Item>
                <Descriptions.Item label="Port">{selectedProcess.port || 'N/A'}</Descriptions.Item>
                <Descriptions.Item label="Restart Count">{selectedProcess.restartCount || 0}</Descriptions.Item>
              </Descriptions>
            </TabPane>
            <TabPane tab="Metrics" key="2">
              {metrics[selectedProcess.id] ? (
                <Row gutter={[16, 16]}>
                  <Col span={12}>
                    <Card>
                      <Statistic
                        title="CPU Usage"
                        value={metrics[selectedProcess.id].cpu}
                        precision={2}
                        suffix="%"
                        valueStyle={{ color: metrics[selectedProcess.id].cpu > 80 ? '#cf1322' : '#3f8600' }}
                      />
                    </Card>
                  </Col>
                  <Col span={12}>
                    <Card>
                      <Statistic
                        title="Memory Usage"
                        value={metrics[selectedProcess.id].memory}
                        precision={2}
                        suffix="MB"
                      />
                    </Card>
                  </Col>
                  <Col span={12}>
                    <Card>
                      <Statistic
                        title="Uptime"
                        value={metrics[selectedProcess.id].uptime}
                      />
                    </Card>
                  </Col>
                  <Col span={12}>
                    <Card>
                      <Statistic
                        title="Restarts"
                        value={metrics[selectedProcess.id].restarts}
                      />
                    </Card>
                  </Col>
                </Row>
              ) : (
                <Alert message="No metrics available" type="info" />
              )}
            </TabPane>
            <TabPane tab="Logs" key="3">
              <Alert message="Log viewer would be integrated here" type="info" />
            </TabPane>
          </Tabs>
        )}
      </Modal>
    </div>
  );
};

export default ServiceManager;