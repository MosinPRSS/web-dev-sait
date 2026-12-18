import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { AuthProvider, useAuth } from '../AuthContext';
import * as authApi from '../../api/auth';
import * as client from '../../api/client';

function TestConsumer() {
    const {
        user,
        loading,
        isAuthenticated,
        isAuthOpen,
        authMode,
        openAuth,
        closeAuth,
        login,
        register,
        logout,
    } = useAuth();

    return (
        <div>
            <div data-testid="loading">{loading ? 'loading' : 'ready'}</div>
            <div data-testid="auth-state">{isAuthenticated ? 'authenticated' : 'guest'}</div>
            <div data-testid="user-email">{user ? user.email : 'none'}</div>
            <div data-testid="auth-dialog-open">{isAuthOpen ? 'open' : 'closed'}</div>
            <div data-testid="auth-mode">{authMode}</div>

            <button onClick={() => openAuth('register')}>Open Register</button>
            <button onClick={() => openAuth('login')}>Open Login</button>
            <button onClick={closeAuth}>Close Auth</button>
            <button onClick={() => login('admin@material-express.ru', '1234')}>Trigger Login</button>
            <button onClick={() => register('Иван', 'ivan@test.ru', '123456')}>Trigger Register</button>
            <button onClick={logout}>Trigger Logout</button>
        </div>
    );
}

describe('AuthContext', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    it('throws error when useAuth is used outside of AuthProvider', () => {
        expect(() => render(<TestConsumer />)).toThrow('useAuth must be used within an AuthProvider');
    });

    it('initializes as guest when no token is in storage', async () => {
        render(
            <AuthProvider>
                <TestConsumer />
            </AuthProvider>
        );

        expect(screen.getByTestId('auth-state')).toHaveTextContent('guest');
        expect(screen.getByTestId('user-email')).toHaveTextContent('none');
    });

    it('restores user from token on startup', async () => {
        client.setToken('valid-token');
        vi.spyOn(authApi, 'getMeApi').mockResolvedValue({
            id: 1,
            name: 'Администратор',
            email: 'admin@material-express.ru',
            role: 'admin',
        });

        render(
            <AuthProvider>
                <TestConsumer />
            </AuthProvider>
        );

        await waitFor(() => {
            expect(screen.getByTestId('auth-state')).toHaveTextContent('authenticated');
            expect(screen.getByTestId('user-email')).toHaveTextContent('admin@material-express.ru');
            expect(screen.getByTestId('loading')).toHaveTextContent('ready');
        });
    });

    it('clears token and remains guest if getMeApi fails on startup', async () => {
        client.setToken('expired-token');
        vi.spyOn(authApi, 'getMeApi').mockRejectedValue(new Error('Token expired'));

        render(
            <AuthProvider>
                <TestConsumer />
            </AuthProvider>
        );

        await waitFor(() => {
            expect(screen.getByTestId('loading')).toHaveTextContent('ready');
            expect(screen.getByTestId('auth-state')).toHaveTextContent('guest');
        });
        expect(client.getToken()).toBeNull();
    });

    it('opens and closes auth modal with specified mode', async () => {
        const user = userEvent.setup();
        render(
            <AuthProvider>
                <TestConsumer />
            </AuthProvider>
        );

        expect(screen.getByTestId('auth-dialog-open')).toHaveTextContent('closed');

        await user.click(screen.getByText('Open Register'));
        expect(screen.getByTestId('auth-dialog-open')).toHaveTextContent('open');
        expect(screen.getByTestId('auth-mode')).toHaveTextContent('register');

        await user.click(screen.getByText('Close Auth'));
        expect(screen.getByTestId('auth-dialog-open')).toHaveTextContent('closed');
    });

    it('performs login successfully, updates user and closes modal', async () => {
        const user = userEvent.setup();
        vi.spyOn(authApi, 'loginApi').mockResolvedValue({
            token: 'jwt-123',
            user: { id: 1, email: 'admin@material-express.ru' },
        });

        render(
            <AuthProvider>
                <TestConsumer />
            </AuthProvider>
        );

        await user.click(screen.getByText('Open Login'));
        expect(screen.getByTestId('auth-dialog-open')).toHaveTextContent('open');

        await user.click(screen.getByText('Trigger Login'));

        await waitFor(() => {
            expect(screen.getByTestId('auth-state')).toHaveTextContent('authenticated');
            expect(screen.getByTestId('user-email')).toHaveTextContent('admin@material-express.ru');
            expect(screen.getByTestId('auth-dialog-open')).toHaveTextContent('closed');
        });
    });

    it('performs register successfully, updates user and closes modal', async () => {
        const user = userEvent.setup();
        vi.spyOn(authApi, 'registerApi').mockResolvedValue({
            token: 'jwt-new',
            user: { id: 5, email: 'ivan@test.ru' },
        });

        render(
            <AuthProvider>
                <TestConsumer />
            </AuthProvider>
        );

        await user.click(screen.getByText('Trigger Register'));

        await waitFor(() => {
            expect(screen.getByTestId('auth-state')).toHaveTextContent('authenticated');
            expect(screen.getByTestId('user-email')).toHaveTextContent('ivan@test.ru');
        });
    });

    it('logout clears user state and token', async () => {
        const user = userEvent.setup();
        vi.spyOn(authApi, 'loginApi').mockResolvedValue({
            token: 'jwt-123',
            user: { id: 1, email: 'admin@material-express.ru' },
        });

        render(
            <AuthProvider>
                <TestConsumer />
            </AuthProvider>
        );

        await user.click(screen.getByText('Trigger Login'));
        await waitFor(() => expect(screen.getByTestId('auth-state')).toHaveTextContent('authenticated'));

        await user.click(screen.getByText('Trigger Logout'));
        expect(screen.getByTestId('auth-state')).toHaveTextContent('guest');
        expect(screen.getByTestId('user-email')).toHaveTextContent('none');
    });
});
