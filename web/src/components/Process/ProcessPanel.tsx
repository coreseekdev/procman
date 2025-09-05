import React, { useState } from 'react';
import { Process } from '../../types';
import EnvEditor from '../Environment/EnvEditor';
import '../../styles/ProcessPanel.css';

interface ProcessPanelProps {
  processes: Process[];
  loading: boolean;
  onProcessAction: (processId: string, action: 'start' | 'stop' | 'restart') => void;
  onProcessSelect: (processId: string | null) => void;
  selectedProcess: string | null;
}

const ProcessPanel: React.FC<ProcessPanelProps> = ({
  processes,
  loading,
  onProcessAction,
  onProcessSelect,
  selectedProcess
}) => {
  const [envEditorVisible, setEnvEditorVisible] = useState(false);

  const handleEnvSave = async (envContent: string) => {
    const { api } = await import('../../utils/api');
    await api.saveEnvFile(envContent);
  };

  const formatUptime = (startTime: string) => {
    try {
      const start = new Date(startTime);
      const now = new Date();
      const uptimeMs = now.getTime() - start.getTime();
      
      if (uptimeMs < 0) return '0s';
      
      const seconds = Math.floor(uptimeMs / 1000);
      const minutes = Math.floor(seconds / 60);
      const hours = Math.floor(minutes / 60);
      const days = Math.floor(hours / 24);
      
      if (days > 0) {
        return `${days}d ${hours % 24}h`;
      } else if (hours > 0) {
        return `${hours}h ${minutes % 60}m`;
      } else if (minutes > 0) {
        return `${minutes}m ${seconds % 60}s`;
      } else {
        return `${seconds}s`;
      }
    } catch {
      return '0s';
    }
  };

  const getStatusIcon = (state: string) => {
    switch (state) {
      case 'running':
        return <div className="status-indicator running"></div>;
      case 'stopped':
        return <div className="status-indicator stopped"></div>;
      case 'failed':
        return <div className="status-indicator error"></div>;
      case 'stopping':
        return <div className="status-indicator stopping"></div>;
      case 'starting':
        return <div className="status-indicator starting"></div>;
      default:
        return <div className="status-indicator unknown"></div>;
    }
  };

  const getStatusText = (state: string) => {
    switch (state) {
      case 'running':
        return 'Running';
      case 'stopped':
        return 'Stopped';
      case 'failed':
        return 'Failed';
      case 'stopping':
        return 'Stopping';
      case 'starting':
        return 'Starting';
      default:
        return state; // Use actual state from API
    }
  };

  if (loading) {
    return (
      <div className="process-panel">
        <div className="panel-header">
          <h2>Components</h2>
        </div>
        <div className="loading">Loading processes...</div>
      </div>
    );
  }

  return (
    <div className="process-panel">
      <div className="panel-header">
        <h2>Components</h2>
        <div className="header-actions">
          <button 
            className="icon-button" 
            title="Environment Settings"
            onClick={() => setEnvEditorVisible(true)}
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
              <path d="M12,15.5A3.5,3.5 0 0,1 8.5,12A3.5,3.5 0 0,1 12,8.5A3.5,3.5 0 0,1 15.5,12A3.5,3.5 0 0,1 12,15.5M19.43,12.97C19.47,12.65 19.5,12.33 19.5,12C19.5,11.67 19.47,11.34 19.43,11L21.54,9.37C21.73,9.22 21.78,8.95 21.66,8.73L19.66,5.27C19.54,5.05 19.27,4.96 19.05,5.05L16.56,6.05C16.04,5.66 15.5,5.32 14.87,5.07L14.5,2.42C14.46,2.18 14.25,2 14,2H10C9.75,2 9.54,2.18 9.5,2.42L9.13,5.07C8.5,5.32 7.96,5.66 7.44,6.05L4.95,5.05C4.73,4.96 4.46,5.05 4.34,5.27L2.34,8.73C2.22,8.95 2.27,9.22 2.46,9.37L4.57,11C4.53,11.34 4.5,11.67 4.5,12C4.5,12.33 4.53,12.65 4.57,12.97L2.46,14.63C2.27,14.78 2.22,15.05 2.34,15.27L4.34,18.73C4.46,18.95 4.73,19.03 4.95,18.95L7.44,17.94C7.96,18.34 8.5,18.68 9.13,18.93L9.5,21.58C9.54,21.82 9.75,22 10,22H14C14.25,22 14.46,21.82 14.5,21.58L14.87,18.93C15.5,18.68 16.04,18.34 16.56,17.94L19.05,18.95C19.27,19.03 19.54,18.95 19.66,18.73L21.66,15.27C21.78,15.05 21.73,14.78 21.54,14.63L19.43,12.97Z"/>
            </svg>
          </button>
          <button className="icon-button" title="Add component" style={{ display: 'none' }}>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
              <path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/>
            </svg>
          </button>
        </div>
      </div>
      
      <div className="process-list">
        {processes.map((process) => (
          <div
            key={process.id}
            className={`process-item ${selectedProcess === process.id ? 'selected' : ''}`}
            onClick={() => onProcessSelect(process.id)}
          >
            <div className="process-info">
              <div className="process-header">
                {getStatusIcon(process.state)}
                <span className="process-name">{process.name}</span>
                <span className="process-status">{getStatusText(process.state)}</span>
              </div>
              
              {process.state === 'running' && (
                <div className="process-details">
                  {process.pid && <span className="detail">PID: {process.pid}</span>}
                  {process.startTime && <span className="detail">Uptime: {formatUptime(process.startTime)}</span>}
                  <span className="detail">Restarts: {process.restartCount}</span>
                </div>
              )}
            </div>
            
            <div className="process-actions">
              {process.state === 'running' ? (
                <button
                  className="action-button stop"
                  onClick={(e) => {
                    e.stopPropagation();
                    onProcessAction(process.id, 'stop');
                  }}
                  title="Stop"
                >
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M6 6h12v12H6z"/>
                  </svg>
                </button>
              ) : (
                <button
                  className="action-button start"
                  onClick={(e) => {
                    e.stopPropagation();
                    onProcessAction(process.id, 'start');
                  }}
                  title="Start"
                  disabled={process.state === 'starting' || process.state === 'stopping'}
                >
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M8 5v14l11-7z"/>
                  </svg>
                </button>
              )}
            </div>
          </div>
        ))}
        
        {processes.length === 0 && (
          <div className="empty-state">
            <div className="empty-icon">
              <svg width="48" height="48" viewBox="0 0 24 24" fill="currentColor" opacity="0.3">
                <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"/>
              </svg>
            </div>
            <p>No components found</p>
            <p className="empty-subtitle">Add a component to get started</p>
          </div>
        )}
      </div>
      
      <EnvEditor
        visible={envEditorVisible}
        onClose={() => setEnvEditorVisible(false)}
        onSave={handleEnvSave}
      />
    </div>
  );
};

export default ProcessPanel;
