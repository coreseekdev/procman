import React, { useState, useEffect } from 'react';
import { Modal, Button, Input, message } from 'antd';
import './EnvEditor.css';

const { TextArea } = Input;

interface EnvEditorProps {
  visible: boolean;
  onClose: () => void;
  onSave: (envContent: string) => Promise<void>;
}

const EnvEditor: React.FC<EnvEditorProps> = ({ visible, onClose, onSave }) => {
  const [envContent, setEnvContent] = useState('');
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (visible) {
      loadEnvFile();
    }
  }, [visible]);

  const loadEnvFile = async () => {
    setLoading(true);
    try {
      const { api } = await import('../../utils/api');
      const content = await api.getEnvFile();
      setEnvContent(content || '');
    } catch (error) {
      console.error('Failed to load env file:', error);
      // Start with default content if file doesn't exist
      setEnvContent('# Environment Variables\n# Format: KEY=VALUE\n# Example:\n# NODE_ENV=development\n# PORT=3000\n');
    } finally {
      setLoading(false);
    }
  };

  const handleSave = async () => {
    setSaving(true);
    try {
      await onSave(envContent);
      message.success('Environment variables saved successfully');
      onClose();
    } catch (error) {
      console.error('Failed to save env file:', error);
      message.error('Failed to save environment variables');
    } finally {
      setSaving(false);
    }
  };

  const handleCancel = () => {
    setEnvContent('');
    onClose();
  };

  return (
    <Modal
      title="Environment Variables"
      open={visible}
      onCancel={handleCancel}
      width={800}
      footer={[
        <Button key="cancel" onClick={handleCancel}>
          Cancel
        </Button>,
        <Button
          key="save"
          type="primary"
          loading={saving}
          onClick={handleSave}
        >
          Save
        </Button>,
      ]}
    >
      <div className="env-editor">
        <div className="env-editor-description">
          <p>Configure environment variables for your processes. Changes will require a restart to take effect.</p>
          <p><strong>Format:</strong> KEY=VALUE (one per line)</p>
        </div>
        
        <TextArea
          value={envContent}
          onChange={(e) => setEnvContent(e.target.value)}
          placeholder="# Environment Variables&#10;# Format: KEY=VALUE&#10;# Example:&#10;# NODE_ENV=development&#10;# PORT=3000"
          rows={20}
          disabled={loading}
          className="env-textarea"
        />
        
        <div className="env-editor-footer">
          <small>File location: Procfile.env</small>
        </div>
      </div>
    </Modal>
  );
};

export default EnvEditor;
