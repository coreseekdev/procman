import React, { useState, useCallback, useEffect } from 'react';
import { Layout, Spin } from 'antd';
import ProcessPanel from '../Process/ProcessPanel';
import TerminalManager from '../Terminal/TerminalManager';
import { useApp } from '@/contexts/AppContext';

const { Sider, Content } = Layout;

const ProcessDashboard: React.FC = () => {
  const { state, refreshProcesses, startProcess, stopProcess, restartProcess } = useApp();
  const [selectedProcess, setSelectedProcess] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  // Load processes on mount
  useEffect(() => {
    setLoading(false); // AppContext handles the loading
  }, []);

  const handleProcessAction = useCallback(async (processId: string, action: 'start' | 'stop' | 'restart') => {
    try {
      switch (action) {
        case 'start':
          await startProcess(processId);
          break;
        case 'stop':
          await stopProcess(processId);
          break;
        case 'restart':
          await restartProcess(processId);
          break;
      }
    } catch (error) {
      console.error(`Failed to ${action} process:`, error);
    }
  }, [startProcess, stopProcess, restartProcess]);

  const handleProcessSelect = useCallback((processId: string | null) => {
    setSelectedProcess(processId);
  }, []);

  const handleTerminalOpen = useCallback((processId: string) => {
    // Set the selected process so the TerminalManager can create a session for it
    setSelectedProcess(processId);
  }, []);

  return (
    <Layout style={{ height: '100vh' }}>
      <Sider 
        width={320} 
        style={{ 
          background: '#fff',
          borderRight: '1px solid #f0f0f0'
        }}
      >
        <ProcessPanel
          processes={state.processes}
          loading={loading}
          onProcessAction={handleProcessAction}
          onProcessSelect={handleProcessSelect}
          onTerminalOpen={handleTerminalOpen}
          selectedProcess={selectedProcess}
        />
      </Sider>
      <Layout>
        <Content style={{ background: '#fff' }}>
          {loading ? (
            <div style={{ 
              display: 'flex', 
              justifyContent: 'center', 
              alignItems: 'center', 
              height: '100%' 
            }}>
              <Spin size="large" />
            </div>
          ) : (
            <TerminalManager
              selectedProcessId={selectedProcess || undefined}
              onSessionCreate={(sessionId, processId) => {
                console.log('Terminal session created:', sessionId, 'for process:', processId);
              }}
              onSessionClose={(sessionId) => {
                console.log('Terminal session closed:', sessionId);
              }}
            />
          )}
        </Content>
      </Layout>
    </Layout>
  );
};

export default ProcessDashboard;
