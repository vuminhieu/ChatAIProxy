import { useState, useRef, useEffect } from 'react';
import { useAuthContext } from '../context/AuthContext';

/**
 * User menu component
 * Shows user email with dropdown for logout
 */
export function UserMenu() {
  const { user, accounts, logout, isLoading } = useAuthContext();
  const [open, setOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  // Close menu when clicking outside
  useEffect(() => {
    function handleClickOutside(event: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    }

    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, []);

  // Close menu on escape key
  useEffect(() => {
    function handleEscape(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setOpen(false);
      }
    }

    document.addEventListener('keydown', handleEscape);
    return () => document.removeEventListener('keydown', handleEscape);
  }, []);

  if (!user) return null;

  return (
    <div className="relative" ref={menuRef}>
      <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-2 px-3 py-1.5 rounded-lg
                   hover:bg-gray-100 dark:hover:bg-gray-700
                   transition-colors text-gray-700 dark:text-gray-200"
      >
        <div className="w-8 h-8 rounded-full bg-blue-500 flex items-center justify-center text-white text-sm font-medium">
          {user.email.charAt(0).toUpperCase()}
        </div>
        <span className="hidden sm:inline text-sm truncate max-w-[150px]">
          {user.email}
        </span>
        <svg
          className={`w-4 h-4 transition-transform ${open ? 'rotate-180' : ''}`}
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {open && (
        <div className="absolute right-0 mt-2 w-64 bg-white dark:bg-gray-800
                        border border-gray-200 dark:border-gray-700
                        shadow-lg rounded-lg py-1 z-50">
          {/* User info header */}
          <div className="px-4 py-3 border-b border-gray-200 dark:border-gray-700">
            <p className="text-sm font-medium text-gray-900 dark:text-white truncate">
              {user.email}
            </p>
            {user.projectId && (
              <p className="text-xs text-gray-500 dark:text-gray-400 truncate">
                Project: {user.projectId}
              </p>
            )}
          </div>

          {/* Account list */}
          <div className="py-1">
            {accounts.map((acc) => (
              <div
                key={acc.id}
                className="px-4 py-2 flex items-center justify-between
                           hover:bg-gray-50 dark:hover:bg-gray-700"
              >
                <div className="flex-1 min-w-0">
                  <p className="text-sm text-gray-700 dark:text-gray-300 truncate">
                    {acc.email}
                  </p>
                  <p className="text-xs text-gray-500 dark:text-gray-400">
                    {acc.provider}
                  </p>
                </div>
                <button
                  onClick={() => logout(acc.id)}
                  disabled={isLoading}
                  className="ml-2 px-2 py-1 text-xs text-red-600 dark:text-red-400
                             hover:bg-red-50 dark:hover:bg-red-900/20 rounded
                             disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  Logout
                </button>
              </div>
            ))}
          </div>

          {/* Logout all button if multiple accounts */}
          {accounts.length > 1 && (
            <div className="border-t border-gray-200 dark:border-gray-700 py-1">
              <button
                onClick={() => accounts.forEach((acc) => logout(acc.id))}
                disabled={isLoading}
                className="w-full px-4 py-2 text-sm text-left text-red-600 dark:text-red-400
                           hover:bg-red-50 dark:hover:bg-red-900/20
                           disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Logout all accounts
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
