import { describe, it, expect, vi, beforeEach } from 'vitest';
import * as client from '../client';
import { loginApi, registerApi, getMeApi, logoutApi } from '../auth';

describe('auth.js API functions', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    it('loginApi sends POST request and saves token on success', async () => {
        const mockResponse = {
            token: 'test-token-123',
            user: { id: 1, email: 'admin@material-express.ru', role: 'admin' },
        };
        const spyRequest = vi.spyOn(client, 'request').mockResolvedValue(mockResponse);

        const result = await loginApi({ email: 'admin@material-express.ru', password: 'password123' });
        expect(spyRequest).toHaveBeenCalledWith('/api/user/login', {
            method: 'POST',
            body: JSON.stringify({ email: 'admin@material-express.ru', password: 'password123' }),
        });
        expect(result).toEqual(mockResponse);
        expect(client.getToken()).toBe('test-token-123');
    });

    it('registerApi sends POST request and saves token on success', async () => {
        const mockResponse = {
            token: 'new-token-456',
            user: { id: 2, name: 'Иван Иванов', email: 'ivan@example.ru' },
        };
        const spyRequest = vi.spyOn(client, 'request').mockResolvedValue(mockResponse);

        const result = await registerApi({
            name: 'Иван Иванов',
            email: 'ivan@example.ru',
            password: 'secretpassword',
        });
        expect(spyRequest).toHaveBeenCalledWith('/api/user/register', {
            method: 'POST',
            body: JSON.stringify({
                name: 'Иван Иванов',
                email: 'ivan@example.ru',
                password: 'secretpassword',
            }),
        });
        expect(result).toEqual(mockResponse);
        expect(client.getToken()).toBe('new-token-456');
    });

    it('getMeApi sends GET request to /api/user/me', async () => {
        const mockUser = { id: 1, email: 'user@test.ru' };
        const spyRequest = vi.spyOn(client, 'request').mockResolvedValue(mockUser);

        const result = await getMeApi();
        expect(spyRequest).toHaveBeenCalledWith('/api/user/me');
        expect(result).toEqual(mockUser);
    });

    it('logoutApi removes token from storage', () => {
        client.setToken('token-to-delete');
        expect(client.getToken()).toBe('token-to-delete');

        logoutApi();
        expect(client.getToken()).toBeNull();
    });
});
