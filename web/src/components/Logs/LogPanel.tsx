import React, { useState, useEffect, useRef } from 'react';
import '../../styles/LogPanel.css';

interface LogEntry {
  id: string;
  timestamp: string;
  processId: string;
  stream: string;
  message: string;
}

interface LogPanelProps {
  processId: string | null;
}

const LogPanel: React.FC<LogPanelProps> = ({ processId }) => {
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [filterString, setFilterString] = useState('');
  const [isFollowing, setIsFollowing] = useState(true);
  const [isConnected, setIsConnected] = useState(false);
  const logContainerRef = useRef<HTMLDivElement>(null);
  const eventSourceRef = useRef<EventSource | null>(null);

  useEffect(() => {
    if (processId) {
      connectToLogs();
    } else {
      disconnectFromLogs();
      setLogs([]);
    }

    return () => {
      disconnectFromLogs();
    };
  }, [processId]);

  useEffect(() => {
    if (isFollowing && logContainerRef.current) {
      scrollToBottom();
    }
  }, [logs, isFollowing]);

  const connectToLogs = async () => {
    if (!processId) return;

    try {
      const token = localStorage.getItem('auth_token');
      if (!token) {
        console.error('No auth token found');
        return;
      }

      // EventSource doesn't support custom headers, so we need to use fetch with streaming
      const url = `http://localhost:8080/api/v1/processes/${processId}/logs?follow=true`;
      
      const response = await fetch(url, {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Accept': 'text/event-stream',
          'Cache-Control': 'no-cache'
        }
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      if (!response.body) {
        throw new Error('Response body is null');
      }

      const reader = response.body.getReader();
      setIsConnected(true);
      
      const decoder = new TextDecoder();
      let buffer = '';
      
      const processStream = async () => {
        try {
          while (true) {
            const { done, value } = await reader.read();
            if (done) {
              console.log('Stream ended');
              break;
            }
            
            if (!value) {
              console.warn('Received null/undefined value from stream');
              continue;
            }
            
            buffer += decoder.decode(value, { stream: true });
            const lines = buffer.split('\n');
            buffer = lines.pop() || ''; // Keep incomplete line in buffer
            
            for (const line of lines) {
              if (line.trim() === '') continue; // Skip empty lines
              
              if (line.startsWith('data:')) {
                try {
                  // Handle both 'data: ' and 'data:' formats
                  const data = line.startsWith('data: ') 
                    ? line.slice(6).trim() 
                    : line.slice(5).trim();
                  
                  if (data === '') continue; // Skip empty data
                  
                  const logEntry: LogEntry = JSON.parse(data);
                  setLogs(prev => [...prev, logEntry]);
                } catch (parseError) {
                  console.error('Failed to parse log entry:', parseError, 'Line:', line);
                }
              } else if (line.startsWith('event:') || line.startsWith(':')) {
                // Skip SSE control lines
                continue;
              } else if (line.trim() !== '') {
                console.warn('Unexpected line format:', line);
              }
            }
          }
        } catch (streamError) {
          console.error('Stream processing error:', streamError);
        } finally {
          setIsConnected(false);
          reader.releaseLock();
        }
      };
      
      processStream();
      
    } catch (error) {
      console.error('Failed to connect to logs:', error);
      setIsConnected(false);
    }
  };

  const disconnectFromLogs = () => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
      eventSourceRef.current = null;
    }
    setIsConnected(false);
  };

  const scrollToBottom = () => {
    if (logContainerRef.current) {
      logContainerRef.current.scrollTop = logContainerRef.current.scrollHeight;
    }
  };

  const clearLogs = async () => {
    if (!processId) return;

    try {
      const token = localStorage.getItem('auth_token');
      if (!token) {
        console.error('No auth token found');
        return;
      }

      const response = await fetch(`http://localhost:8080/api/v1/processes/${processId}/logs`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${token}`,
          'Content-Type': 'application/json'
        }
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      // Clear the frontend display
      setLogs([]);
      
      console.log('Logs cleared successfully');
    } catch (error) {
      console.error('Failed to clear logs:', error);
      // Still clear frontend display even if API call fails
      setLogs([]);
    }
  };

  const handleScroll = () => {
    if (!logContainerRef.current) return;
    
    const { scrollTop, scrollHeight, clientHeight } = logContainerRef.current;
    const isAtBottom = scrollTop + clientHeight >= scrollHeight - 20;
    
    if (isFollowing && !isAtBottom) {
      setIsFollowing(false);
    }
  };

  const filteredLogs = logs.filter(log => 
    !filterString || log.message.toLowerCase().includes(filterString.toLowerCase())
  );

  const formatTimestamp = (timestamp: string) => {
    try {
      return new Date(timestamp).toLocaleTimeString();
    } catch {
      return timestamp;
    }
  };

  return (
    <div className="log-panel">
      <div className="panel-header">
        <h2>Logs</h2>
        <div className="header-actions">
          <div className="connection-status">
            <div className={`status-dot ${isConnected ? 'connected' : 'disconnected'}`}></div>
            <span>{isConnected ? 'Connected' : 'Disconnected'}</span>
          </div>
          
          <button 
            className="icon-button" 
            onClick={clearLogs}
            title="Clear logs"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
              <path d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z"/>
            </svg>
          </button>
        </div>
      </div>

      <div className="log-content">
        {processId ? (
          <>
            <div 
              className="log-container" 
              ref={logContainerRef}
              onScroll={handleScroll}
            >
              <table className="log-table">
                <tbody>
                  {filteredLogs.map((log) => (
                    <tr key={log.id} className="log-row">
                      <td className="log-timestamp">
                        {formatTimestamp(log.timestamp)}
                      </td>
                      <td className="log-message">
                        <pre>{log.message}</pre>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              
              {filteredLogs.length === 0 && (
                <div className="empty-logs">
                  {filterString ? (
                    <p>No events match: "<code>{filterString}</code>"</p>
                  ) : (
                    <p>No events</p>
                  )}
                </div>
              )}
            </div>

            {!isFollowing && (
              <div className="scroll-to-bottom">
                <button 
                  onClick={() => {
                    setIsFollowing(true);
                    scrollToBottom();
                  }}
                  className="scroll-button"
                >
                  ↓ Latest events
                </button>
              </div>
            )}

            <div className="log-filter-bar">
              <input
                type="text"
                placeholder="Filter logs..."
                value={filterString}
                onChange={(e) => setFilterString(e.target.value)}
                className="filter-input"
              />
              <div className="log-stats">
                {filteredLogs.length} / {logs.length} events
              </div>
            </div>
          </>
        ) : (
          <div className="no-process-selected">
            <div className="empty-icon">
              <svg width="48" height="48" viewBox="0 0 24 24" fill="currentColor" opacity="0.3">
                <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8l-6-6z"/>
              </svg>
            </div>
            <p>Select a component to view logs</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default LogPanel;
