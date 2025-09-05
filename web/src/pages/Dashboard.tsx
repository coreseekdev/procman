import React, { useEffect, useState } from 'react';
import { Row, Col, Card, Statistic, Alert, Spin, Button } from 'antd';
import { useApp } from '@/contexts/AppContext';
import Sidebar from '../components/Layout/Sidebar';
import ProcessPanel from '../components/Process/ProcessPanel';
import LogPanel from '../components/Logs/LogPanel';
import TerminalPanel from '../components/Terminal/TerminalPanel';
import '../styles/Dashboard.css';

interface DashboardProps {
  user: any;
  onLogout: () => void;
}

import { Process } from '../types';

const Dashboard: React.FC<DashboardProps> = ({ user, onLogout }) => {
  const [processes, setProcesses] = useState<Process[]>([]);
  const [selectedProcess, setSelectedProcess] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [currentView, setCurrentView] = useState<string>('dashboard');
  const [terminalData, setTerminalData] = useState<{ sessionKey: string; title: string } | null>(null);

  useEffect(() => {
    fetchProcesses();
    const interval = setInterval(fetchProcesses, 5000);
    return () => clearInterval(interval);
  }, []);

  const fetchProcesses = async () => {
    try {
      const { api } = await import('../utils/api');
      const data = await api.getProcesses();
      setProcesses(data || []);
    } catch (error) {
      console.error('Failed to fetch processes:', error);
      // Mock data for development
      setProcesses([]);
      /*
      setProcesses([
        { 
          id: 'web', 
          name: 'web', 
          state: 'running', 
          pid: 1234, 
          command: 'npm start',
          restartCount: 0,
          startTime: new Date(Date.now() - 2.5 * 60 * 60 * 1000).toISOString() // 2.5 hours ago
        },
        { 
          id: 'api', 
          name: 'api', 
          state: 'stopped', 
          command: 'node server.js',
          restartCount: 2,
          startTime: new Date().toISOString()
        },
        { 
          id: 'worker', 
          name: 'worker', 
          state: 'failed', 
          command: 'python worker.py',
          restartCount: 5,
          startTime: new Date().toISOString(),
          exitCode: 1
        }
      ]);
      */
    } finally {
      setLoading(false);
    }
  };

  const handleProcessAction = async (processId: string, action: 'start' | 'stop' | 'restart') => {
    try {
      const { api } = await import('../utils/api');
      switch (action) {
        case 'start':
          await api.startProcess(processId);
          break;
        case 'stop':
          await api.stopProcess(processId);
          break;
        case 'restart':
          await api.restartProcess(processId);
          break;
      }
      fetchProcesses();
    } catch (error) {
      console.error(`Failed to ${action} process:`, error);
    }
  };

  const handleViewChange = (view: string, data?: any) => {
    setCurrentView(view);
    if (view === 'terminal' && data) {
      setTerminalData(data);
    } else {
      setTerminalData(null);
    }
  };

  const renderContent = () => {
    switch (currentView) {
      case 'terminal':
        return terminalData ? (
          <TerminalPanel
            sessionKey={terminalData.sessionKey}
            title={terminalData.title}
            onClose={() => handleViewChange('dashboard')}
          />
        ) : null;
      case 'dashboard':
      default:
        return (
          <>
            <ProcessPanel 
              processes={processes}
              loading={loading}
              onProcessAction={handleProcessAction}
              onProcessSelect={setSelectedProcess}
              selectedProcess={selectedProcess}
            />
            <LogPanel 
              processId={selectedProcess}
            />
          </>
        );
    }
  };

  return (
    <div className="dashboard">
      <Sidebar 
        user={user} 
        onLogout={onLogout}
        onViewChange={handleViewChange}
        currentView={currentView}
      />
      <div className="dashboard-content">
        <div className="dashboard-main">
          {renderContent()}
        </div>
      </div>
    </div>
  );
};

export default Dashboard;