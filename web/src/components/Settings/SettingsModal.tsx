import React, { useState, useEffect } from 'react';
import '../../styles/SettingsModal.css';

interface SettingsModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSave: (envVars: Record<string, string>) => void;
}

const SettingsModal: React.FC<SettingsModalProps> = ({ isOpen, onClose, onSave }) => {
  const [envVars, setEnvVars] = useState<Record<string, string>>({});
  const [newKey, setNewKey] = useState('');
  const [newValue, setNewValue] = useState('');

  useEffect(() => {
    if (isOpen) {
      // Load existing environment variables
      loadEnvVars();
    }
  }, [isOpen]);

  const loadEnvVars = async () => {
    try {
      // TODO: Load from procfile.env
      setEnvVars({
        NODE_ENV: 'development',
        PORT: '3000'
      });
    } catch (error) {
      console.error('Failed to load environment variables:', error);
    }
  };

  const handleAddEnvVar = () => {
    if (newKey.trim() && newValue.trim()) {
      setEnvVars(prev => ({
        ...prev,
        [newKey.trim()]: newValue.trim()
      }));
      setNewKey('');
      setNewValue('');
    }
  };

  const handleRemoveEnvVar = (key: string) => {
    setEnvVars(prev => {
      const updated = { ...prev };
      delete updated[key];
      return updated;
    });
  };

  const handleSave = () => {
    onSave(envVars);
    onClose();
  };

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      handleAddEnvVar();
    }
  };

  if (!isOpen) return null;

  return (
    <div className="settings-modal-overlay" onClick={onClose}>
      <div className="settings-modal" onClick={e => e.stopPropagation()}>
        <div className="settings-header">
          <h2>Environment Variables</h2>
          <button className="close-button" onClick={onClose}>
            <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
              <path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/>
            </svg>
          </button>
        </div>
        
        <div className="settings-content">
          <div className="env-vars-section">
            <h3>Current Variables</h3>
            <div className="env-vars-list">
              {Object.entries(envVars).map(([key, value]) => (
                <div key={key} className="env-var-item">
                  <div className="env-var-info">
                    <span className="env-key">{key}</span>
                    <span className="env-value">{value}</span>
                  </div>
                  <button 
                    className="remove-button"
                    onClick={() => handleRemoveEnvVar(key)}
                    title="Remove"
                  >
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                      <path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/>
                    </svg>
                  </button>
                </div>
              ))}
            </div>
          </div>
          
          <div className="add-env-section">
            <h3>Add New Variable</h3>
            <div className="add-env-form">
              <input
                type="text"
                placeholder="Variable name"
                value={newKey}
                onChange={(e) => setNewKey(e.target.value)}
                onKeyPress={handleKeyPress}
                className="env-input"
              />
              <input
                type="text"
                placeholder="Variable value"
                value={newValue}
                onChange={(e) => setNewValue(e.target.value)}
                onKeyPress={handleKeyPress}
                className="env-input"
              />
              <button 
                className="add-button"
                onClick={handleAddEnvVar}
                disabled={!newKey.trim() || !newValue.trim()}
              >
                Add
              </button>
            </div>
          </div>
        </div>
        
        <div className="settings-footer">
          <button className="cancel-button" onClick={onClose}>
            Cancel
          </button>
          <button className="save-button" onClick={handleSave}>
            Save
          </button>
        </div>
      </div>
    </div>
  );
};

export default SettingsModal;
