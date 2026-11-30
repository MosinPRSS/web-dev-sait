import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import AuthDialog from '../auth/AuthDialog';
import { AuthProvider, useAuth } from '../../context/AuthContext';
import * as authApi from '../../api/auth';

function AuthTrigger({ mode = 'login' }) {
    const { openAuth } = useAuth();
    return <button onClick={() => openAuth(mode)}>Trigger Dialog</button>;
}

describe('AuthDialog', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    it('renders login form by default with E-Mail and Password', async () => {
        const user = userEvent.setup();
        render(
            <AuthProvider>
                <AuthTrigger mode="login" />
                <AuthDialog />
            </AuthProvider>
        );

        await user.click(screen.getByText('Trigger Dialog'));

        expect(screen.getByRole('heading', { name: 'Вход' })).toBeInTheDocument();
        expect(screen.getByPlaceholderText('E-Mail')).toBeInTheDocument();
        expect(screen.getByPlaceholderText('Пароль')).toBeInTheDocument();
        expect(screen.queryByPlaceholderText('Фамилия и Имя')).not.toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Продолжить' })).toBeInTheDocument();
    });

    it('switches to registration form adding 2 fields: Name and Confirm Password', async () => {
        const user = userEvent.setup();
        render(
            <AuthProvider>
                <AuthTrigger mode="login" />
                <AuthDialog />
            </AuthProvider>
        );

        await user.click(screen.getByText('Trigger Dialog'));
        await user.click(screen.getByText('Впервые? Зарегистрируйтесь сейчас!'));

        expect(screen.getByRole('heading', { name: 'Регистрация' })).toBeInTheDocument();
        expect(screen.getByPlaceholderText('Фамилия и Имя')).toBeInTheDocument();
        expect(screen.getByPlaceholderText('E-Mail')).toBeInTheDocument();
        expect(screen.getByPlaceholderText('Пароль')).toBeInTheDocument();
        expect(screen.getByPlaceholderText('Повторите пароль')).toBeInTheDocument();
    });

    it('validates matching passwords on registration', async () => {
        const user = userEvent.setup();
        render(
            <AuthProvider>
                <AuthTrigger mode="register" />
                <AuthDialog />
            </AuthProvider>
        );

        await user.click(screen.getByText('Trigger Dialog'));

        await user.type(screen.getByPlaceholderText('Фамилия и Имя'), 'Иван Иванов');
        await user.type(screen.getByPlaceholderText('E-Mail'), 'ivan@test.ru');
        await user.type(screen.getByPlaceholderText('Пароль'), 'password123');
        await user.type(screen.getByPlaceholderText('Повторите пароль'), 'differentpassword');

        await user.click(screen.getByRole('button', { name: 'Продолжить' }));

        expect(screen.getByText('Пароли не совпадают')).toBeInTheDocument();
    });

    it('submits registration successfully and closes dialog', async () => {
        const user = userEvent.setup();
        vi.spyOn(authApi, 'registerApi').mockResolvedValue({
            token: 'reg-token',
            user: { id: 7, name: 'Иван Иванов', email: 'ivan@test.ru' },
        });

        render(
            <AuthProvider>
                <AuthTrigger mode="register" />
                <AuthDialog />
            </AuthProvider>
        );

        await user.click(screen.getByText('Trigger Dialog'));

        await user.type(screen.getByPlaceholderText('Фамилия и Имя'), 'Иван Иванов');
        await user.type(screen.getByPlaceholderText('E-Mail'), 'ivan@test.ru');
        await user.type(screen.getByPlaceholderText('Пароль'), 'secret123');
        await user.type(screen.getByPlaceholderText('Повторите пароль'), 'secret123');

        await user.click(screen.getByRole('button', { name: 'Продолжить' }));

        await waitFor(() => {
            expect(authApi.registerApi).toHaveBeenCalledWith({
                name: 'Иван Иванов',
                email: 'ivan@test.ru',
                password: 'secret123',
            });
        });
    });

    it('displays error on failed login credentials', async () => {
        const user = userEvent.setup();
        vi.spyOn(authApi, 'loginApi').mockRejectedValue(new Error('invalid email or password'));

        render(
            <AuthProvider>
                <AuthTrigger mode="login" />
                <AuthDialog />
            </AuthProvider>
        );

        await user.click(screen.getByText('Trigger Dialog'));

        await user.type(screen.getByPlaceholderText('E-Mail'), 'wrong@test.ru');
        await user.type(screen.getByPlaceholderText('Пароль'), 'wrongpass');

        await user.click(screen.getByRole('button', { name: 'Продолжить' }));

        await waitFor(() => {
            expect(screen.getByText('Неверный e-mail или пароль')).toBeInTheDocument();
        });
    });
});
