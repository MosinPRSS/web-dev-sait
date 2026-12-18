import { describe, it, expect, beforeEach, vi } from 'vitest';
import { getToken, setToken, removeToken, mediaUrl, request, API_BASE_URL } from '../client';

describe('client.js utilities', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    describe('token management', () => {
        it('returns null when no token is saved', () => {
            expect(getToken()).toBeNull();
        });

        it('saves and retrieves token from localStorage', () => {
            setToken('sample-jwt-token');
            expect(getToken()).toBe('sample-jwt-token');
        });

        it('removes token when setToken is called with falsy value or removeToken', () => {
            setToken('jwt-1');
            expect(getToken()).toBe('jwt-1');
            removeToken();
            expect(getToken()).toBeNull();

            setToken('jwt-2');
            setToken(null);
            expect(getToken()).toBeNull();
        });
    });

    describe('mediaUrl', () => {
        it('returns null for empty or falsy filepath', () => {
            expect(mediaUrl('')).toBeNull();
            expect(mediaUrl(null)).toBeNull();
            expect(mediaUrl(undefined)).toBeNull();
        });

        it('returns original url if filepath is already absolute HTTP(S)', () => {
            expect(mediaUrl('https://example.com/photo.png')).toBe('https://example.com/photo.png');
            expect(mediaUrl('http://example.com/photo.png')).toBe('http://example.com/photo.png');
        });

        it('prepends API_BASE_URL for relative paths', () => {
            expect(mediaUrl('/media/products/pila.png')).toBe(`${API_BASE_URL}/media/products/pila.png`);
            expect(mediaUrl('media/products/pila.png')).toBe(`${API_BASE_URL}/media/products/pila.png`);
        });
    });

    describe('request', () => {
        it('performs successful GET request and parses JSON', async () => {
            const mockData = { message: 'success' };
            vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
                ok: true,
                status: 200,
                json: async () => mockData,
            }));

            const result = await request('/api/test');
            expect(result).toEqual(mockData);
            expect(fetch).toHaveBeenCalledWith(`${API_BASE_URL}/api/test`, expect.objectContaining({
                headers: expect.any(Headers),
            }));
        });

        it('automatically attaches Authorization header when token is present', async () => {
            setToken('my-secret-token');

            let passedHeaders;
            vi.stubGlobal('fetch', vi.fn().mockImplementation((url, opts) => {
                passedHeaders = opts.headers;
                return Promise.resolve({
                    ok: true,
                    status: 200,
                    json: async () => ({ ok: true }),
                });
            }));

            await request('/api/protected');
            expect(passedHeaders.get('Authorization')).toBe('Bearer my-secret-token');
        });

        it('automatically adds Content-Type application/json when body is stringified', async () => {
            let passedHeaders;
            vi.stubGlobal('fetch', vi.fn().mockImplementation((url, opts) => {
                passedHeaders = opts.headers;
                return Promise.resolve({
                    ok: true,
                    status: 200,
                    json: async () => ({ ok: true }),
                });
            }));

            await request('/api/post', {
                method: 'POST',
                body: JSON.stringify({ key: 'val' }),
            });
            expect(passedHeaders.get('Content-Type')).toBe('application/json');
        });

        it('throws descriptive error on server failure', async () => {
            vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
                ok: false,
                status: 400,
                json: async () => ({ error: 'Invalid product quantity' }),
            }));

            await expect(request('/api/fail')).rejects.toThrow('Invalid product quantity');
        });

        it('falls back to HTTP status message when response body is not JSON', async () => {
            vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
                ok: false,
                status: 502,
                json: async () => { throw new Error('Not JSON'); },
            }));

            await expect(request('/api/502')).rejects.toThrow('HTTP 502');
        });
    });
});
