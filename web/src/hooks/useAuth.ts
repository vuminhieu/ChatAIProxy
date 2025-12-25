import { useState, useCallback } from 'react';

const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080';

/**
 * Account info from backend /auth/accounts endpoint
 */
export interface Account {
  id: string;
  email: string;
  project_id?: string;
  provider: string;
}

/**
 * Auth state managed by useAuth hook
 */
interface AuthState {
  isAuthenticated: boolean;
  isLoading: boolean;
  user: { email: string; projectId: string } | null;
  accounts: Account[];
  error: string | null;
}

/**
 * Hook for managing authentication state
 * Communicates with backend /auth/* endpoints
 */
export function useAuth() {
  const [state, setState] = useState<AuthState>({
    isAuthenticated: false,
    isLoading: true,
    user: null,
    accounts: [],
    error: null,
  });

  /**
   * Check auth status from backend
   * Polls /auth/status and /auth/accounts
   */
  const checkStatus = useCallback(async () => {
    try {
      setState(prev => ({ ...prev, isLoading: true, error: null }));

      const statusRes = await fetch(`${API_BASE}/auth/status`);
      const statusData = await statusRes.json();

      if (!statusData.authenticated || statusData.accounts === 0) {
        setState({
          isAuthenticated: false,
          isLoading: false,
          user: null,
          accounts: [],
          error: null,
        });
        return;
      }

      // Fetch account details
      const accountsRes = await fetch(`${API_BASE}/auth/accounts`);
      const accountsData = await accountsRes.json();
      const accounts: Account[] = accountsData.accounts || [];

      // Use first account as active user
      const activeAccount = accounts[0];
      const user = activeAccount
        ? { email: activeAccount.email, projectId: activeAccount.project_id || '' }
        : null;

      setState({
        isAuthenticated: accounts.length > 0,
        isLoading: false,
        user,
        accounts,
        error: null,
      });
    } catch (err) {
      console.error('Auth check failed:', err);
      setState(prev => ({
        ...prev,
        isLoading: false,
        error: err instanceof Error ? err.message : 'Failed to check auth status',
      }));
    }
  }, []);

  /**
   * Open OAuth login in new tab
   * Backend will handle OAuth flow via CLIProxyAPI
   */
  const login = useCallback(() => {
    window.open(`${API_BASE}/auth/login`, '_blank');
  }, []);

  /**
   * Logout by deleting account from backend
   */
  const logout = useCallback(async (accountId: string) => {
    try {
      setState(prev => ({ ...prev, isLoading: true }));
      await fetch(`${API_BASE}/auth/accounts/${encodeURIComponent(accountId)}`, {
        method: 'DELETE',
      });
      await checkStatus();
    } catch (err) {
      console.error('Logout failed:', err);
      setState(prev => ({
        ...prev,
        isLoading: false,
        error: err instanceof Error ? err.message : 'Logout failed',
      }));
    }
  }, [checkStatus]);

  /**
   * Clear error state
   */
  const clearError = useCallback(() => {
    setState(prev => ({ ...prev, error: null }));
  }, []);

  return {
    ...state,
    checkStatus,
    login,
    logout,
    clearError,
  };
}

export type UseAuthReturn = ReturnType<typeof useAuth>;
