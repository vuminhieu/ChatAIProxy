import { createContext, useContext, useEffect, type ReactNode } from 'react';
import { useAuth, type UseAuthReturn } from '../hooks/useAuth';

/**
 * Auth context for sharing auth state across components
 */
const AuthContext = createContext<UseAuthReturn | null>(null);

interface AuthProviderProps {
  children: ReactNode;
}

/**
 * Provider component that wraps app and provides auth state
 * Automatically checks auth status on mount and polls every 30 seconds
 */
export function AuthProvider({ children }: AuthProviderProps) {
  const auth = useAuth();

  useEffect(() => {
    // Check auth status on mount
    auth.checkStatus();

    // Poll auth status every 30 seconds to detect login completion
    const interval = setInterval(() => {
      auth.checkStatus();
    }, 30000);

    return () => clearInterval(interval);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return (
    <AuthContext.Provider value={auth}>
      {children}
    </AuthContext.Provider>
  );
}

/**
 * Hook to access auth context
 * Must be used within AuthProvider
 */
export function useAuthContext(): UseAuthReturn {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuthContext must be used within an AuthProvider');
  }
  return context;
}
