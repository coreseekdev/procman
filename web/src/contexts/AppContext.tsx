import React, { createContext, useContext, useReducer, useEffect } from 'react';
import { Process, TerminalSession, AppState } from '@/types';
import { api } from '@/utils/api';

// App actions
type AppAction =
  | { type: 'SET_PROCESSES'; payload: Process[] }
  | { type: 'UPDATE_PROCESS'; payload: Process }
  | { type: 'SET_TERMINALS'; payload: TerminalSession[] }
  | { type: 'ADD_TERMINAL'; payload: TerminalSession }
  | { type: 'REMOVE_TERMINAL'; payload: string }
  | { type: 'SET_SELECTED_PROCESS'; payload: string | null }
  | { type: 'SET_SELECTED_TERMINAL'; payload: string | null }
  | { type: 'SET_CONNECTED'; payload: boolean };

// Initial state
const initialState: AppState = {
  processes: [],
  terminalSessions: [],
  selectedProcess: null,
  selectedTerminal: null,
  isConnected: false,
};

// App reducer
function appReducer(state: AppState, action: AppAction): AppState {
  switch (action.type) {
    case 'SET_PROCESSES':
      return {
        ...state,
        processes: action.payload,
      };
    case 'UPDATE_PROCESS':
      return {
        ...state,
        processes: state.processes.map(p =>
          p.id === action.payload.id ? action.payload : p
        ),
      };
    case 'SET_TERMINALS':
      return {
        ...state,
        terminalSessions: action.payload,
      };
    case 'ADD_TERMINAL':
      return {
        ...state,
        terminalSessions: [...state.terminalSessions, action.payload],
      };
    case 'REMOVE_TERMINAL':
      return {
        ...state,
        terminalSessions: state.terminalSessions.filter(t => t.id !== action.payload),
      };
    case 'SET_SELECTED_PROCESS':
      return {
        ...state,
        selectedProcess: action.payload,
      };
    case 'SET_SELECTED_TERMINAL':
      return {
        ...state,
        selectedTerminal: action.payload,
      };
    case 'SET_CONNECTED':
      return {
        ...state,
        isConnected: action.payload,
      };
    default:
      return state;
  }
}

// Context interface
interface AppContextType {
  state: AppState;
  dispatch: React.Dispatch<AppAction>;
  refreshProcesses: () => Promise<void>;
  refreshTerminals: () => Promise<void>;
  startProcess: (id: string) => Promise<void>;
  stopProcess: (id: string) => Promise<void>;
  restartProcess: (id: string) => Promise<void>;
}

// Create context
const AppContext = createContext<AppContextType | undefined>(undefined);

// Provider component
interface AppProviderProps {
  children: React.ReactNode;
}

export const AppProvider: React.FC<AppProviderProps> = ({ children }) => {
  const [state, dispatch] = useReducer(appReducer, initialState);

  // Refresh processes
  const refreshProcesses = async () => {
    try {
      const processes = await api.getProcesses();
      // Ensure processes is always an array
      const processArray = Array.isArray(processes) ? processes : [];
      dispatch({ type: 'SET_PROCESSES', payload: processArray });
    } catch (error) {
      console.error('Failed to refresh processes:', error);
      // Set empty array on error to prevent map() issues
      dispatch({ type: 'SET_PROCESSES', payload: [] });
    }
  };

  // Refresh terminals
  const refreshTerminals = async () => {
    try {
      const terminals = await api.getTerminals();
      dispatch({ type: 'SET_TERMINALS', payload: terminals });
    } catch (error) {
      console.error('Failed to refresh terminals:', error);
    }
  };

  // Process actions
  const startProcess = async (id: string) => {
    try {
      await api.startProcess(id);
      await refreshProcesses();
    } catch (error) {
      console.error('Failed to start process:', error);
      throw error;
    }
  };

  const stopProcess = async (id: string) => {
    try {
      await api.stopProcess(id);
      await refreshProcesses();
    } catch (error) {
      console.error('Failed to stop process:', error);
      throw error;
    }
  };

  const restartProcess = async (id: string) => {
    try {
      await api.restartProcess(id);
      await refreshProcesses();
    } catch (error) {
      console.error('Failed to restart process:', error);
      throw error;
    }
  };

  // Initial data load
  useEffect(() => {
    refreshProcesses();
    refreshTerminals();
    
    // Set up periodic refresh (every 5 seconds)
    const interval = setInterval(() => {
      refreshProcesses();
    }, 5000);
    
    return () => clearInterval(interval);
  }, []);

  return (
    <AppContext.Provider
      value={{
        state,
        dispatch,
        refreshProcesses,
        refreshTerminals,
        startProcess,
        stopProcess,
        restartProcess,
      }}
    >
      {children}
    </AppContext.Provider>
  );
};

// Hook to use app context
export const useApp = (): AppContextType => {
  const context = useContext(AppContext);
  if (!context) {
    throw new Error('useApp must be used within an AppProvider');
  }
  return context;
};

export default AppContext;