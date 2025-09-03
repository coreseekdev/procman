import React from 'react';
import { Card, Form, Input, Button, Switch, Divider, Select } from 'antd';
import { SaveOutlined } from '@ant-design/icons';

const Settings: React.FC = () => {
  const [form] = Form.useForm();

  const handleSave = (values: any) => {
    console.log('Settings saved:', values);
    // TODO: Save settings to localStorage or API
  };

  return (
    <div>
      <Card title="General Settings" style={{ marginBottom: 16 }}>
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSave}
          initialValues={{
            autoRefresh: true,
            theme: 'light',
            terminalRows: 24,
            terminalCols: 80,
          }}
        >
          <Form.Item
            name="autoRefresh"
            label="Auto Refresh Dashboard"
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>

          <Form.Item
            name="theme"
            label="Theme"
          >
            <Select>
              <Select.Option value="light">Light</Select.Option>
              <Select.Option value="dark">Dark</Select.Option>
              <Select.Option value="auto">Auto</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item>
            <Button type="primary" htmlType="submit" icon={<SaveOutlined />}>
              Save Settings
            </Button>
          </Form.Item>
        </Form>
      </Card>

      <Card title="Terminal Settings" style={{ marginBottom: 16 }}>
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSave}
        >
          <Form.Item
            name="terminalRows"
            label="Default Terminal Rows"
            rules={[{ required: true }]}
          >
            <Input type="number" min={10} max={100} />
          </Form.Item>

          <Form.Item
            name="terminalCols"
            label="Default Terminal Columns"
            rules={[{ required: true }]}
          >
            <Input type="number" min={20} max={200} />
          </Form.Item>

          <Form.Item
            name="terminalFont"
            label="Terminal Font"
          >
            <Input placeholder="monospace" />
          </Form.Item>

          <Form.Item
            name="terminalFontSize"
            label="Terminal Font Size"
          >
            <Input type="number" min={8} max={32} />
          </Form.Item>
        </Form>
      </Card>

      <Card title="About">
        <p><strong>Procman</strong> - Process Manager</p>
        <p>Version: 1.0.0</p>
        <Divider />
        <p>A modern process management tool with web interface.</p>
      </Card>
    </div>
  );
};

export default Settings;