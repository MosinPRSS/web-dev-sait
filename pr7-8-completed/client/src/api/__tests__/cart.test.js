import { describe, it, expect, vi, beforeEach } from 'vitest';
import * as client from '../client';
import {
    getCartApi,
    addToCartApi,
    updateCartItemApi,
    deleteCartItemApi,
    clearCartApi,
} from '../cart';

describe('cart.js API functions', () => {
    beforeEach(() => {
        vi.restoreAllMocks();
    });

    it('getCartApi calls GET /api/user/me/cart', async () => {
        const spy = vi.spyOn(client, 'request').mockResolvedValue({ id: 1, items: [] });
        const res = await getCartApi();
        expect(spy).toHaveBeenCalledWith('/api/user/me/cart');
        expect(res.id).toBe(1);
    });

    it('addToCartApi sends POST /api/user/me/cart/items with product_id and quantity', async () => {
        const spy = vi.spyOn(client, 'request').mockResolvedValue({ id: 1, items: [{ product_id: 3, quantity: 2 }] });
        await addToCartApi(3, 2);
        expect(spy).toHaveBeenCalledWith('/api/user/me/cart/items', {
            method: 'POST',
            body: JSON.stringify({ product_id: 3, quantity: 2 }),
        });
    });

    it('addToCartApi defaults quantity to 1 when omitted', async () => {
        const spy = vi.spyOn(client, 'request').mockResolvedValue({});
        await addToCartApi(7);
        expect(spy).toHaveBeenCalledWith('/api/user/me/cart/items', {
            method: 'POST',
            body: JSON.stringify({ product_id: 7, quantity: 1 }),
        });
    });

    it('updateCartItemApi sends PUT /api/user/me/cart/items/:id with new quantity', async () => {
        const spy = vi.spyOn(client, 'request').mockResolvedValue({});
        await updateCartItemApi(12, 5);
        expect(spy).toHaveBeenCalledWith('/api/user/me/cart/items/12', {
            method: 'PUT',
            body: JSON.stringify({ quantity: 5 }),
        });
    });

    it('deleteCartItemApi sends DELETE /api/user/me/cart/items/:id', async () => {
        const spy = vi.spyOn(client, 'request').mockResolvedValue({});
        await deleteCartItemApi(12);
        expect(spy).toHaveBeenCalledWith('/api/user/me/cart/items/12', {
            method: 'DELETE',
        });
    });

    it('clearCartApi sends DELETE /api/user/me/cart', async () => {
        const spy = vi.spyOn(client, 'request').mockResolvedValue({});
        await clearCartApi();
        expect(spy).toHaveBeenCalledWith('/api/user/me/cart', {
            method: 'DELETE',
        });
    });
});
