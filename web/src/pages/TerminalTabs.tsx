import React, { useState, useRef } from 'react';
import { Tabs, Button, Space, Input, Modal, message } from 'antd';
import { PlusOutlined, CloseOutlined, CodeOutlined } from '@ant-design/icons';
import TerminalComponent from '@/components/Terminal/Terminal';
import { useWebSocket } from '@/contexts/WebSocketContext';

interface TerminalTab {
  id: string;
  title: string;
  processId?: string;
  command?: string;
}

const TerminalPage: React.FC = () => {
  const [activeTab, setActiveTab] = useState<string>('1');
  const [tabs, setTabs] = useState<TerminalTab[]>([
    { id: '1', title: 'Terminal 1', processId: 'default' }
  ]);
  const [newCommand, setNewCommand] = useState('/bin/bash');
  const [isNewTerminalModalVisible, setIsNewTerminalModalVisible] = useState(false);
  const terminalRefs = useRef<{ [key: string]: any }>({});
  const { isConnected } = useWebSocket();

  const addNewTerminal = () => {
    setIsNewTerminalModalVisible(true);
  };

  const createNewTerminal = () => {
    const newId = String(tabs.length + 1);
    const newTab: TerminalTab = {
      id: newId,
      title: `Terminal ${newId}`,
      command: newCommand
    };
    
    setTabs([...tabs, newTab]);
    setActiveTab(newId);
    setIsNewTerminalModalVisible(false);
    setNewCommand('/bin/bash');
    message.success('New terminal created');
  };

  const closeTerminal = (targetId: string) => {
    if (tabs.length === 1) {
      message.warning('At least one terminal must remain open');
      return;
    }

    const newTabs = tabs.filter(tab => tab.id !== targetId);
    setTabs(newTabs);
    
    if (activeTab === targetId) {
      setActiveTab(newTabs[0].id);
    }
    
    // Clean up terminal reference
    if (terminalRefs.current[targetId]) {
      delete terminalRefs.current[targetId];
    }
  };

  const onEdit = (targetKey: any, action: 'add' | 'remove') => {
    if (action === 'add') {
      addNewTerminal();
    } else {
      closeTerminal(targetKey);
    }
  };

  const handleTerminalRef = (tabId: string) => (ref: any) => {
    if (ref) {
      terminalRefs.current[tabId] = ref;
    }
  };

  const tabItems = tabs.map(tab => ({
    key: tab.id,
    label: (
      <span>
        <CodeOutlined style={{ marginRight: 8 }} />
        {tab.title}
      </span>
    ),
    children: (
      <div style={{ height: 'calc(100vh - 200px)', backgroundColor: '#1e1e1e', borderRadius: '4px' }}>
        <TerminalComponent
          ref={handleTerminalRef(tab.id)}
          sessionId={`terminal-${tab.id}`}
          processId={tab.processId || 'default'}
        />
      </div>
    ),
    closable: tabs.length > 1,
  }));

  return (
    <div style={{ padding: '24px' }}>
      <div style={{ marginBottom: '16px', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h2>Terminal Sessions</h2>
        <Space>
          <span style={{ color: isConnected ? '#52c41a' : '#ff4d4f' }}>
            {isConnected ? 'Connected' : 'Disconnected'}
          </span>
          <Button 
            type="primary" 
            icon={<PlusOutlined />}
            onClick={addNewTerminal}
          >
            New Terminal
          </Button>
        </Space>
      </div>

      <Tabs
        type="editable-card"
        activeKey={activeTab}
        onChange={setActiveTab}
        onEdit={onEdit}
        items={tabItems}
        style={{ background: '#fff', padding: '16px', borderRadius: '4px' }}
      />

      <Modal
        title="Create New Terminal"
        open={isNewTerminalModalVisible}
        onOk={createNewTerminal}
        onCancel={() => setIsNewTerminalModalVisible(false)}
        okText="Create"
      >
        <Space direction="vertical" style={{ width: '100%' }}>
          <p>Enter the command for the new terminal:</p>
          <Input
            value={newCommand}
            onChange={(e) => setNewCommand(e.target.value)}
            placeholder="/bin/bash"
            onPressEnter={createNewTerminal}
          />
          <small>Default: /bin/bash</small>
        </Space>
      </Modal>
    </div>
  );
};

export default TerminalPage;