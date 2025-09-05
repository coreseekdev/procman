import React, { useState, useEffect } from 'react';
import { message } from 'antd';
import { useLocation } from 'react-router-dom';
import '../../styles/Sidebar.css';

interface TerminalSession {
  id: string;
  session_key: string;
  title: string;
  is_active: boolean;
}

interface SidebarProps {
  user: any;
  onLogout: () => void;
  onViewChange: (view: string, data?: any) => void;
  currentView: string;
}

const Sidebar: React.FC<SidebarProps> = ({ user, onLogout, onViewChange, currentView }) => {
  const [terminalSessions, setTerminalSessions] = useState<TerminalSession[]>([]);
  const location = useLocation();
  
  // Extract session key from URL path like /terminal/abc123
  const currentSessionKey = location.pathname.startsWith('/terminal/') 
    ? location.pathname.split('/terminal/')[1] 
    : null;

  // Load terminal sessions
  useEffect(() => {
    const loadTerminalSessions = async () => {
      try {
        const { api } = await import('../../utils/api');
        const response = await api.getTerminalSessions();
        setTerminalSessions(response.sessions.filter(session => session.is_active));
      } catch (error) {
        console.error('Failed to load terminal sessions:', error);
      }
    };

    loadTerminalSessions();
    // Refresh sessions every 5 seconds
    const interval = setInterval(loadTerminalSessions, 5000);
    return () => clearInterval(interval);
  }, []);

  const handleCreateNewTerminal = async () => {
    try {
      const { api } = await import('../../utils/api');
      const response = await api.createNewTerminal();
      
      // Add to sessions list
      const newSession: TerminalSession = {
        id: response.session_id,
        session_key: response.session_key,
        title: response.info.title || 'Terminal',
        is_active: true
      };
      setTerminalSessions(prev => [...prev, newSession]);
      
      // Navigate to terminal URL
      window.location.href = `/terminal/${response.session_key}`;
      message.success('New terminal created');
    } catch (error) {
      console.error('Failed to create terminal:', error);
      message.error('Failed to create new terminal');
    }
  };

  const handleTerminalClick = (session: TerminalSession) => {
    window.location.href = `/terminal/${session.session_key}`;
  };

  return (
    <nav className="sidebar">
      <header className="sidebar-header">
        <div className="sidebar-logo">
          <div className="logo-icon">P</div>
        </div>
      </header>
      
      <div className="sidebar-nav">
        <button 
          className={`nav-button ${currentView === 'dashboard' ? 'active' : ''}`} 
          title="Dashboard"
          onClick={() => onViewChange('dashboard')}
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path d="M3 13h8V3H3v10zm0 8h8v-6H3v6zm10 0h8V11h-8v10zm0-18v6h8V3h-8z"/>
          </svg>
        </button>
        
        {/* Dynamic terminal session buttons */}
        {terminalSessions.map((session) => (
          <button 
            key={session.id}
            className={`nav-button ${currentSessionKey === session.session_key ? 'active' : ''}`}
            title={session.title}
            onClick={() => handleTerminalClick(session)}
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
              <path d="M20 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2zM4 18V8h16v10H4z"/>
              <path d="M6 10h2v2H6zm0 4h8v2H6z"/>
            </svg>
          </button>
        ))}
        
        {/* New Terminal button (replaces the + button) */}
        <button 
          className="nav-button" 
          title="New Terminal"
          onClick={handleCreateNewTerminal}
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/>
          </svg>
        </button>
      </div>
      
      <footer className="sidebar-footer">
        <button className="nav-button" title="Settings">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path d="M12 15.5A3.5 3.5 0 0 1 8.5 12A3.5 3.5 0 0 1 12 8.5a3.5 3.5 0 0 1 3.5 3.5 3.5 3.5 0 0 1-3.5 3.5m7.43-2.53c.04-.32.07-.64.07-.97 0-.33-.03-.66-.07-1l2.11-1.63c.19-.15.24-.42.12-.64l-2-3.46c-.12-.22-.39-.31-.61-.22l-2.49 1c-.52-.39-1.06-.73-1.69-.98l-.37-2.65A.506.506 0 0 0 14 2h-4c-.25 0-.46.18-.5.42l-.37 2.65c-.63.25-1.17.59-1.69.98l-2.49-1c-.22-.09-.49 0-.61.22l-2 3.46c-.13.22-.07.49.12.64L4.57 11c-.04.34-.07.67-.07 1 0 .33.03.65.07.97l-2.11 1.66c-.19.15-.25.42-.12.64l2 3.46c.12.22.39.3.61.22l2.49-1.01c.52.4 1.06.74 1.69.99l.37 2.65c.04.24.25.42.5.42h4c.25 0 .46-.18.5-.42l.37-2.65c.63-.26 1.17-.59 1.69-.99l2.49 1.01c.22.08.49 0 .61-.22l2-3.46c.12-.22.07-.49-.12-.64l-2.11-1.66Z"/>
          </svg>
        </button>
        
        <button className="nav-button" title="Logout" onClick={onLogout}>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path d="M17 7l-1.41 1.41L18.17 11H8v2h10.17l-2.58 2.58L17 17l5-5zM4 5h8V3H4c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h8v-2H4V5z"/>
          </svg>
        </button>
      </footer>
    </nav>
  );
};

export default Sidebar;
