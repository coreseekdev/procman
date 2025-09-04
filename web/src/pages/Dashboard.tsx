import React from 'react';
import Sidebar from '../components/Layout/Sidebar';
import ProcessDashboard from '../components/Dashboard/ProcessDashboard';
import '../styles/Dashboard.css';

interface DashboardProps {
  user: any;
  onLogout: () => void;
}

const Dashboard: React.FC<DashboardProps> = ({ user, onLogout }) => {
  return (
    <div className="dashboard">
      <Sidebar user={user} onLogout={onLogout} />
      <div className="dashboard-content">
        <div className="dashboard-main">
          <ProcessDashboard />
        </div>
      </div>
    </div>
  );
};

export default Dashboard;