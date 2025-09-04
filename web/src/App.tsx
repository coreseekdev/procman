import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { AppProvider } from './contexts/AppContext';
import { WebSocketProvider } from './contexts/WebSocketContext';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import './App.css';

function App() {
  const [isAuthenticated, setIsAuthenticated] = useState<boolean | null>(null);
  const [user, setUser] = useState<any>(null);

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
          setUser(response.user);
          setIsAuthenticated(true);
        } catch (error) {
          console.log('Auto-login failed, showing login page');
          setIsAuthenticated(false);
        }
      };
      autoLogin();
    } else {
      const userData = localStorage.getItem('user');
      if (userData) {
        setUser(JSON.parse(userData));
      }
      setIsAuthenticated(true);
    }
  }, []);

  const handleLogin = (userData: any, token: string) => {
    localStorage.setItem('auth_token', token);
    localStorage.setItem('user', JSON.stringify(userData));
    setUser(userData);
    setIsAuthenticated(true);
  };

  const handleLogout = () => {
    localStorage.removeItem('auth_token');
    localStorage.removeItem('user');
    setUser(null);
    setIsAuthenticated(false);
  };

  if (isAuthenticated === null) {
    return <div className="loading-screen">Loading...</div>;
  }

  return (
    <AppProvider>
      <WebSocketProvider>
        <Router>
          <div className="App">
            {isAuthenticated ? (
              <Routes>
                <Route path="/" element={<Navigate to="/dashboard" replace />} />
                <Route path="/dashboard" element={<Dashboard user={user} onLogout={handleLogout} />} />
                <Route path="*" element={<Navigate to="/dashboard" replace />} />
              </Routes>
            ) : (
              <Login onLogin={handleLogin} />
            )}
          </div>
        </Router>
      </WebSocketProvider>
    </AppProvider>
  );
}

export default App;