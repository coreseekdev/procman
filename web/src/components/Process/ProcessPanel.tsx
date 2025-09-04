import React from 'react';
import { Process } from '../../types';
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
          <button className="icon-button" title="Add component">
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
    </div>
  );
};

export default ProcessPanel;
