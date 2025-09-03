import React, { useEffect, useState } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { Layout, message } from 'antd';
import { AppProvider } from './contexts/AppContext';
import { WebSocketProvider } from './contexts/WebSocketContext';
import MainLayout from './components/Layout/MainLayout';
import Dashboard from './pages/Dashboard';
import Processes from './pages/Processes';
import ServiceManager from './pages/ServiceManager';
import Terminal from './pages/Terminal';
import TerminalTabs from './pages/TerminalTabs';
import Logs from './pages/Logs';
import Settings from './pages/Settings';
import UserManagement from './pages/UserManagement';
import Login from './pages/Login';
import './App.css';

const { Content } = Layout;

const App: React.FC = () => {
  const [isAuthenticated, setIsAuthenticated] = useState(false);

  useEffect(() => {
    // Check if user is authenticated
    const token = localStorage.getItem('auth_token');
    
    // For development: if no token exists, try to auto-login with default credentials
    if (!token) {
      const autoLogin = async () => {
        try {
          const { api } = await import('./utils/api');
          const response = await api.login('admin', 'password');
          localStorage.setItem('auth_token', response.token);
          localStorage.setItem('user', JSON.stringify(response.user));
          setIsAuthenticated(true);
        } catch (error) {
          console.log('Auto-login failed, showing login page');
          setIsAuthenticated(false);
        }
      };
      autoLogin();
    } else {
      setIsAuthenticated(true);
    }
  }, []);

  return (
    <AppProvider>
      <WebSocketProvider>
        <Router>
          <Routes>
            <Route 
              path="/login" 
              element={
                isAuthenticated ? 
                <Navigate to="/dashboard" replace /> : 
                <Login onLogin={() => setIsAuthenticated(true)} />
              } 
            />
            <Route
              path="/*"
              element={
                isAuthenticated ? (
                  <MainLayout>
                    <Content style={{ margin: '16px', padding: 24, minHeight: 280 }}>
                      <Routes>
                        <Route path="/dashboard" element={<Dashboard />} />
                        <Route path="/processes" element={<Processes />} />
                        <Route path="/services" element={<ServiceManager />} />
                        <Route path="/terminal" element={<TerminalTabs />} />
                        <Route path="/logs" element={<Logs />} />
                        <Route path="/users" element={<UserManagement />} />
                        <Route path="/settings" element={<Settings />} />
                        <Route path="/" element={<Navigate to="/dashboard" replace />} />
                      </Routes>
                    </Content>
                  </MainLayout>
                ) : (
                  <Navigate to="/login" replace />
                )
              }
            />
          </Routes>
        </Router>
      </WebSocketProvider>
    </AppProvider>
  );
};

export default App;