import React from 'react';
import { Process } from '../../types';
import '../../styles/ProcessPanel.css';

interface ProcessPanelProps {
  processes: Process[];
  loading: boolean;
  onProcessAction: (processId: string, action: 'start' | 'stop' | 'restart') => void;
  onProcessSelect: (processId: string | null) => void;
  onTerminalOpen?: (processId: string) => void;
  selectedProcess: string | null;
}

const ProcessPanel: React.FC<ProcessPanelProps> = ({
  processes,
  loading,
  onProcessAction,
  onProcessSelect,
  onTerminalOpen,
  selectedProcess
}) => {
  const getStatusIcon = (state: string) => {
    switch (state) {
      case 'running':
        return <div className="status-indicator running"></div>;
      case 'stopped':
        return <div className="status-indicator stopped"></div>;
      case 'failed':
        return <div className="status-indicator error"></div>;
      case 'restarting':
        return <div className="status-indicator restarting"></div>;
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
      case 'restarting':
        return 'Restarting';
      default:
        return 'Unknown';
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
        {(processes || []).map((process) => (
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
                  {process.uptime && <span className="detail">Uptime: {process.uptime}</span>}
                  <span className="detail">Restarts: {process.restartCount}</span>
                </div>
              )}
            </div>
            
            <div className="process-actions">
              {process.state !== 'running' && (
                <button
                  className="action-button start"
                  onClick={(e) => {
                    e.stopPropagation();
                    onProcessAction(process.id, 'start');
                  }}
                  title="Start"
                >
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M8 5v14l11-7z"/>
                  </svg>
                </button>
              )}
              
              {process.state === 'running' && (
                <>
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
                  
                  <button
                    className="action-button restart"
                    onClick={(e) => {
                      e.stopPropagation();
                      onProcessAction(process.id, 'restart');
                    }}
                    title="Restart"
                  >
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                      <path d="M17.65 6.35C16.2 4.9 14.21 4 12 4c-4.42 0-7.99 3.58-7.99 8s3.57 8 7.99 8c3.73 0 6.84-2.55 7.73-6h-2.08c-.82 2.33-3.04 4-5.65 4-3.31 0-6-2.69-6-6s2.69-6 6-6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z"/>
                    </svg>
                  </button>
                  
                  {onTerminalOpen && (
                    <button
                      className="action-button terminal"
                      onClick={(e) => {
                        e.stopPropagation();
                        onTerminalOpen(process.id);
                      }}
                      title="Open Terminal"
                    >
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                        <path d="M20,19V7H4V19H20M20,3A2,2 0 0,1 22,5V19A2,2 0 0,1 20,21H4A2,2 0 0,1 2,19V5A2,2 0 0,1 4,3H20M13,17V15H18V17H13M9.58,13L5.57,9H8.4L11.7,12.3C12.09,12.69 12.09,13.33 11.7,13.72L8.42,17H5.59L9.58,13Z"/>
                      </svg>
                    </button>
                  )}
                </>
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
