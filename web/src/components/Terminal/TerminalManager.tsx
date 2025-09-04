import React, { useState, useCallback, useRef } from 'react';
import { Tabs, Button, message } from 'antd';
import { CloseOutlined, PlusOutlined } from '@ant-design/icons';
import TerminalComponent from './Terminal';
import { api } from '@/utils/api';
import '@/styles/Terminal.css';

interface TerminalSession {
  id: string;
  sessionId: string;
  processId: string;
  title: string;
  active: boolean;
}

interface TerminalManagerProps {
  selectedProcessId?: string;
  onSessionCreate?: (sessionId: string, processId: string) => void;
  onSessionClose?: (sessionId: string) => void;
}

const TerminalManager: React.FC<TerminalManagerProps> = ({
  selectedProcessId,
  onSessionCreate,
  onSessionClose,
}) => {
  const [sessions, setSessions] = useState<TerminalSession[]>([]);
  const [activeKey, setActiveKey] = useState<string>('');
  const terminalRefs = useRef<{ [key: string]: any }>({});

  // Create new terminal session
  const createTerminalSession = useCallback(async (processId: string) => {
    try {
      const response = await api.createTerminal({
        process_id: processId,
        command: '/bin/bash',
        rows: 24,
        cols: 80,
        working_dir: '.',
      });

      const sessionId = response.session_id;
      const newSession: TerminalSession = {
        id: `terminal-${Date.now()}`,
        sessionId,
        processId,
        title: `Terminal (${processId})`,
        active: true,
      };

      setSessions(prev => [...prev, newSession]);
      setActiveKey(newSession.id);
      
      if (onSessionCreate) {
        onSessionCreate(sessionId, processId);
      }
      
      message.success('Terminal session created');
    } catch (error) {
      console.error('Failed to create terminal session:', error);
      message.error('Failed to create terminal session');
    }
  }, [onSessionCreate]);

  // Close terminal session
  const closeTerminalSession = useCallback(async (sessionId: string, tabId: string) => {
    try {
      await api.closeTerminal(sessionId);
      
      setSessions(prev => {
        const filtered = prev.filter(s => s.id !== tabId);
        // If we're closing the active tab, switch to another one
        if (activeKey === tabId && filtered.length > 0) {
          setActiveKey(filtered[0].id);
        } else if (filtered.length === 0) {
          setActiveKey('');
        }
        return filtered;
      });
      
      // Clean up terminal ref
      delete terminalRefs.current[tabId];
      
      if (onSessionClose) {
        onSessionClose(sessionId);
      }
      
      message.success('Terminal session closed');
    } catch (error) {
      console.error('Failed to close terminal session:', error);
      message.error('Failed to close terminal session');
    }
  }, [activeKey, onSessionClose]);

  // Handle tab change
  const handleTabChange = useCallback((key: string) => {
    setActiveKey(key);
    // Focus the terminal when switching tabs
    setTimeout(() => {
      if (terminalRefs.current[key]) {
        terminalRefs.current[key].focus();
      }
    }, 100);
  }, []);

  // Create new terminal for selected process
  const handleNewTerminal = useCallback(() => {
    if (selectedProcessId) {
      createTerminalSession(selectedProcessId);
    } else {
      message.warning('Please select a process first');
    }
  }, [selectedProcessId, createTerminalSession]);

  // Render tab items
  const tabItems = sessions.map(session => ({
    key: session.id,
    label: (
      <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
        <span>{session.title}</span>
        <CloseOutlined
          style={{ fontSize: '12px' }}
          onClick={(e) => {
            e.stopPropagation();
            closeTerminalSession(session.sessionId, session.id);
          }}
        />
      </div>
    ),
    children: (
      <TerminalComponent
        ref={(ref) => {
          if (ref) {
            terminalRefs.current[session.id] = ref;
          }
        }}
        sessionId={session.sessionId}
        processId={session.processId}
        height="500px"
        onClose={() => closeTerminalSession(session.sessionId, session.id)}
      />
    ),
  }));

  return (
    <div className="terminal-manager">
      <div className="terminal-manager-header">
        <h3>Terminal Sessions</h3>
        <Button
          type="primary"
          size="small"
          icon={<PlusOutlined />}
          onClick={handleNewTerminal}
          disabled={!selectedProcessId}
        >
          New Terminal
        </Button>
      </div>
      
      <div className="terminal-manager-content">
        {sessions.length > 0 ? (
          <Tabs
            type="editable-card"
            activeKey={activeKey}
            onChange={handleTabChange}
            hideAdd
            items={tabItems}
            className="terminal-tabs"
            style={{ height: '100%' }}
            tabBarStyle={{ margin: 0, paddingLeft: '16px' }}
          />
        ) : (
          <div className="terminal-empty-state">
            <div className="empty-icon">💻</div>
            <div className="empty-title">No terminal sessions</div>
            <div className="empty-description">
              {selectedProcessId 
                ? 'Click "New Terminal" to create a session' 
                : 'Select a process to create a terminal session'
              }
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default TerminalManager;
