// База API: из .env (VITE_API_BASE_URL); по умолчанию - запущенный compose'ом
// сервер на localhost:8000 (CORS на сервере разрешён для всех доменов)
const ENV_BASE = import.meta.env.VITE_API_BASE_URL;
export const API_BASE_URL = ENV_BASE !== undefined && ENV_BASE !== null ? ENV_BASE : 'http://localhost:8000';

const TOKEN_KEY = 'material_express_token';

export function getToken() {
    try {
        return localStorage.getItem(TOKEN_KEY);
    } catch {
        return null;
    }
}

export function setToken(token) {
    try {
        if (token) {
            localStorage.setItem(TOKEN_KEY, token);
        } else {
            localStorage.removeItem(TOKEN_KEY);
        }
    } catch {
        // ignore storage errors
    }
}

export function removeToken() {
    try {
        localStorage.removeItem(TOKEN_KEY);
    } catch {
        // ignore
    }
}

// Полный URL картинки, отдаваемой сервером (/media/products/...)
export function mediaUrl(filepath) {
    if (!filepath) return null;
    if (filepath.startsWith('http')) return filepath;
    return `${API_BASE_URL}${filepath.startsWith('/') ? '' : '/'}${filepath}`;
}

/**
 * Базовый запрос к серверу с автоматической передачей JWT-токена в Authorization.
 * Ошибки приводятся к {"error": "..."} — единый формат бэкенда.
 */
export async function request(path, options = {}) {
    const headers = new Headers(options.headers || {});

    const token = getToken();
    if (token && !headers.has('Authorization')) {
        headers.set('Authorization', `Bearer ${token}`);
    }

    if (!headers.has('Content-Type') && options.body && typeof options.body === 'string') {
        headers.set('Content-Type', 'application/json');
    }

    const resp = await fetch(`${API_BASE_URL}${path}`, {
        ...options,
        headers,
    });

    if (!resp.ok) {
        let message = `HTTP ${resp.status}`;
        try {
            const body = await resp.json();
            if (typeof body.error === 'string') message = body.error;
        } catch {
            // тело не JSON - оставляем HTTP-код
        }
        const err = new Error(message);
        err.status = resp.status;
        throw err;
    }
    return resp.json();
}
