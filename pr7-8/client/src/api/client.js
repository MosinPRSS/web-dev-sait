// База API: из .env (VITE_API_BASE_URL); пустая строка в Docker означает
// относительные пути (/api, /media), которые проксирует nginx
const ENV_BASE = import.meta.env.VITE_API_BASE_URL;
export const API_BASE_URL = ENV_BASE !== undefined && ENV_BASE !== null ? ENV_BASE : 'http://localhost:8000';

// Полный URL картинки, отдаваемой сервером (/media/products/...)
export function mediaUrl(filepath) {
    if (!filepath) return null;
    if (filepath.startsWith('http')) return filepath;
    return `${API_BASE_URL}${filepath.startsWith('/') ? '' : '/'}${filepath}`;
}

/**
 * Базовый запрос к серверу.
 * Ошибки приводятся к {"error": "..."} — единый формат бэкенда (router.ErrorHandler).
 */
export async function request(path, options = {}) {
    const resp = await fetch(`${API_BASE_URL}${path}`, options);

    if (!resp.ok) {
        let message = `HTTP ${resp.status}`;
        try {
            const body = await resp.json();
            if (typeof body.error === 'string') message = body.error;
        } catch {
            // тело не JSON - оставляем HTTP-код
        }
        throw new Error(message);
    }
    return resp.json();
}
