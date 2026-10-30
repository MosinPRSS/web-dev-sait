import { request, setToken, removeToken } from './client';

/**
 * Авторизация: POST /api/user/login
 * @param {{email: string, password: string}} credentials
 * @returns {Promise<{token: string, user: object}>}
 */
export async function loginApi({ email, password }) {
    const data = await request('/api/user/login', {
        method: 'POST',
        body: JSON.stringify({ email, password }),
    });
    if (data.token) {
        setToken(data.token);
    }
    return data;
}

/**
 * Регистрация: POST /api/user/register
 * @param {{name: string, email: string, password: string}} payload
 * @returns {Promise<{token: string, user: object}>}
 */
export async function registerApi({ name, email, password }) {
    const data = await request('/api/user/register', {
        method: 'POST',
        body: JSON.stringify({ name, email, password }),
    });
    if (data.token) {
        setToken(data.token);
    }
    return data;
}

/**
 * Получение профиля текущего пользователя: GET /api/user/me
 */
export async function getMeApi() {
    return request('/api/user/me');
}

/**
 * Выход из аккаунта
 */
export function logoutApi() {
    removeToken();
}
