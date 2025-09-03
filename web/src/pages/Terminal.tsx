import React, { useState, useEffect, useRef } from 'react';
import { Card, Button, Input, Form, Select, Row, Col, message, Tabs } from 'antd';
import { PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import { useApp } from '@/contexts/AppContext';
import { TerminalSession } from '@/types';
import TerminalComponent from '@/components/Terminal/Terminal';

const { Option } = Select;
const { TextArea } = Input;

const Terminal: React.FC = () => {
  const { state, refreshTerminals } = useApp();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [activeTerminal, setActiveTerminal] = useState<string>('');
  const terminalRef = useRef<{ [key: string]: any }>({});

  useEffect(() => {
    refreshTerminals();
  }, []);

  const handleCreateTerminal = async (values: any) => {
    setLoading(true);
    try {
      const { api } = await import('@/utils/api');
      const response = await api.createTerminal({
        process_id: values.processId,
        command: values.command,
        env: values.env?.split('\n').filter(Boolean) || [],
        rows: 24,
        cols: 80,
        working_dir: values.workingDir || '.',
      });
      
      message.success('Terminal session created');
      form.resetFields();
      await refreshTerminals();
      setActiveTerminal(response.session_id);
    } catch (error) {
      message.error('Failed to create terminal session');
    } finally {
      setLoading(false);
    }
  };

  const handleCloseTerminal = async (sessionId: string) => {
    try {
      const { api } = await import('@/utils/api');
      await api.closeTerminal(sessionId);
      message.success('Terminal closed');
      await refreshTerminals();
      if (activeTerminal === sessionId) {
        setActiveTerminal('');
      }
    } catch (error) {
      message.error('Failed to close terminal');
    }
  };

  const terminalItems = state.terminalSessions.map(session => ({
    key: session.id,
    label: (
      <span>
        {session.process_id}
        <Button
          type="text"
          size="small"
          icon={<DeleteOutlined />}
          onClick={(e) => {
            e.stopPropagation();
            handleCloseTerminal(session.id);
          }}
          style={{ marginLeft: 8 }}
        />
      </span>
    ),
    children: (
      <TerminalComponent
        sessionId={session.id}
        processId={session.process_id}
        ref={(ref) => {
          if (ref) {
            terminalRef.current[session.id] = ref;
          }
        }}
      />
    ),
  }));

  return (
    <div>
      <Row gutter={[16, 16]}>
        <Col xs={24} lg={8}>
          <Card title="Create New Terminal" size="small">
            <Form
              form={form}
              layout="vertical"
              onFinish={handleCreateTerminal}
              initialValues={{
                command: '/bin/bash',
                rows: 24,
                cols: 80,
              }}
            >
              <Form.Item
                name="processId"
                label="Process"
                rules={[{ required: true, message: 'Please select a process' }]}
              >
                <Select placeholder="Select a process">
                  {state.processes.map(process => (
                    <Option key={process.id} value={process.id}>
                      {process.name} ({process.state})
                    </Option>
                  ))}
                </Select>
              </Form.Item>

              <Form.Item
                name="command"
                label="Command"
                rules={[{ required: true, message: 'Please enter a command' }]}
              >
                <Input placeholder="e.g., /bin/bash" />
              </Form.Item>

              <Form.Item
                name="workingDir"
                label="Working Directory"
              >
                <Input placeholder="e.g., /app" />
              </Form.Item>

              <Form.Item
                name="env"
                label="Environment Variables (one per line)"
              >
                <TextArea
                  rows={4}
                  placeholder="NODE_ENV=production&#10;PORT=3000"
                />
              </Form.Item>

              <Form.Item>
                <Button
                  type="primary"
                  htmlType="submit"
                  loading={loading}
                  icon={<PlusOutlined />}
                  block
                >
                  Create Terminal
                </Button>
              </Form.Item>
            </Form>
          </Card>
        </Col>

        <Col xs={24} lg={16}>
          <Card title="Terminal Sessions">
            {terminalItems.length > 0 ? (
              <Tabs
                activeKey={activeTerminal}
                onChange={setActiveTerminal}
                items={terminalItems}
                type="editable-card"
                onEdit={(targetKey, action) => {
                  if (action === 'remove') {
                    handleCloseTerminal(targetKey as string);
                  }
                }}
              />
            ) : (
              <div className="empty-state">
                <div className="empty-state-icon">💻</div>
                <div className="empty-state-text">No active terminal sessions</div>
                <p>Create a new terminal to get started</p>
              </div>
            )}
          </Card>
        </Col>
      </Row>
    </div>
  );
};

export default Terminal;