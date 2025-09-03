import React, { useEffect } from 'react';
import { Row, Col, Card, Statistic, Alert, Spin, Button } from 'antd';
import { useApp } from '@/contexts/AppContext';
import { useWebSocket } from '@/contexts/WebSocketContext';
import {
  AppstoreOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  WarningOutlined,
  ReloadOutlined,
} from '@ant-design/icons';

const Dashboard: React.FC = () => {
  const { state, refreshProcesses } = useApp();
  const { isConnected } = useWebSocket();
  const [loading, setLoading] = React.useState(false);

  const handleRefresh = async () => {
    setLoading(true);
    try {
      await refreshProcesses();
    } finally {
      setLoading(false);
    }
  };

  // Subscribe to process updates
  useEffect(() => {
    const interval = setInterval(() => {
      if (!isConnected) {
        refreshProcesses();
      }
    }, 5000);

    return () => clearInterval(interval);
  }, [isConnected, refreshProcesses]);

  const processes = state.processes;
  const runningCount = processes.filter(p => p.state === 'running').length;
  const stoppedCount = processes.filter(p => p.state === 'stopped').length;
  const failedCount = processes.filter(p => p.state === 'failed').length;

  return (
    <div>
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} md={6}>
          <Card className="stats-card">
            <Statistic
              title="Total Processes"
              value={processes.length}
              prefix={<AppstoreOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card className="stats-card">
            <Statistic
              title="Running"
              value={runningCount}
              prefix={<CheckCircleOutlined className="status-running" />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card className="stats-card">
            <Statistic
              title="Stopped"
              value={stoppedCount}
              prefix={<CloseCircleOutlined className="status-stopped" />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card className="stats-card">
            <Statistic
              title="Failed"
              value={failedCount}
              prefix={<WarningOutlined className="status-failed" />}
            />
          </Card>
        </Col>
      </Row>

      {!isConnected && (
        <Alert
          message="WebSocket Disconnected"
          description="Real-time updates are not available. Please check your connection."
          type="warning"
          showIcon
          style={{ marginBottom: 24 }}
        />
      )}

      <Card
        title="Process Status"
        extra={
          <Button
            type="primary"
            icon={<ReloadOutlined />}
            onClick={handleRefresh}
            loading={loading}
          >
            Refresh
          </Button>
        }
      >
        <Spin spinning={loading}>
          <div style={{ minHeight: 200 }}>
            {processes.length === 0 ? (
              <div className="empty-state">
                <div className="empty-state-icon">📋</div>
                <div className="empty-state-text">No processes found</div>
              </div>
            ) : (
              <Row gutter={[16, 16]}>
                {processes.map(process => (
                  <Col xs={24} sm={12} lg={8} xl={6} key={process.id}>
                    <Card
                      size="small"
                      className={`process-card status-${process.state}`}
                      title={process.name}
                      extra={
                        <span className={`status-${process.state}`}>
                          {process.state}
                        </span>
                      }
                    >
                      <p><strong>PID:</strong> {process.pid || '-'}</p>
                      <p><strong>Port:</strong> {process.port || '-'}</p>
                      <p><strong>Uptime:</strong> {process.uptime}</p>
                      <p><strong>Command:</strong></p>
                      <div style={{ 
                        background: '#f5f5f5', 
                        padding: '8px', 
                        borderRadius: '4px',
                        fontSize: '12px',
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap'
                      }}>
                        {process.command}
                      </div>
                    </Card>
                  </Col>
                ))}
              </Row>
            )}
          </div>
        </Spin>
      </Card>
    </div>
  );
};

export default Dashboard;