import { describe, it, expect, vi, beforeEach } from 'vitest';
import * as client from '../client';
import {
    getCategories,
    getProducts,
    getProduct,
    toCardProduct,
    toCardProducts,
    formatPrice,
} from '../catalog';

describe('catalog.js API functions & formatters', () => {
    beforeEach(() => {
        vi.restoreAllMocks();
    });

    describe('getCategories', () => {
        it('calls request with /api/categories', async () => {
            const spy = vi.spyOn(client, 'request').mockResolvedValue([{ id: 1, name: 'Стройматериалы' }]);
            const res = await getCategories();
            expect(spy).toHaveBeenCalledWith('/api/categories');
            expect(res).toHaveLength(1);
        });
    });

    describe('getProducts', () => {
        it('calls /api/products without query string when no params', async () => {
            const spy = vi.spyOn(client, 'request').mockResolvedValue([]);
            await getProducts();
            expect(spy).toHaveBeenCalledWith('/api/products');
        });

        it('constructs correct query string with category, q, and limit', async () => {
            const spy = vi.spyOn(client, 'request').mockResolvedValue([]);
            await getProducts({ category: 'instrumenty', q: 'пила', limit: 8 });
            expect(spy).toHaveBeenCalledWith('/api/products?category=instrumenty&q=%D0%BF%D0%B8%D0%BB%D0%B0&limit=8');
        });
    });

    describe('getProduct', () => {
        it('fetches by slug and transforms result to card product', async () => {
            const mockApiProduct = {
                ID: 10,
                name: 'Перфоратор Makita',
                slug: 'perforator-makita',
                price: 7990,
                unit: 'шт.',
                brand: 'Makita',
                in_stock: true,
                stock: 15,
                images: [{ filepath: '/media/makita.png', is_primary: true }],
                attrs: [{ ID: 1, name: 'Мощность', value: '780 Вт' }],
            };
            vi.spyOn(client, 'request').mockResolvedValue(mockApiProduct);

            const result = await getProduct('perforator-makita');
            expect(result.id).toBe(10);
            expect(result.title).toBe('Перфоратор Makita');
            expect(result.image).toContain('/media/makita.png');
            expect(result.attrs).toEqual([{ id: 1, name: 'Мощность', value: '780 Вт' }]);
        });
    });

    describe('toCardProduct and toCardProducts', () => {
        it('handles product with primary image', () => {
            const raw = {
                ID: 5,
                name: 'Товар 5',
                slug: 'tovar-5',
                price: 1500,
                unit: 'уп.',
                images: [
                    { filepath: '/img/second.png', is_primary: false },
                    { filepath: '/img/primary.png', is_primary: true },
                ],
            };
            const card = toCardProduct(raw);
            expect(card.id).toBe(5);
            expect(card.title).toBe('Товар 5');
            expect(card.image).toBe(`${client.API_BASE_URL}/img/primary.png`);
            expect(card.images).toHaveLength(2);
        });

        it('handles product without images safely', () => {
            const raw = { ID: 6, name: 'Без фото', price: 100 };
            const card = toCardProduct(raw);
            expect(card.image).toBeNull();
            expect(card.images).toEqual([]);
            expect(card.attrs).toEqual([]);
        });

        it('toCardProducts converts a list of products', () => {
            const list = [
                { ID: 1, name: 'A', price: 10 },
                { ID: 2, name: 'B', price: 20 },
            ];
            const cards = toCardProducts(list);
            expect(cards).toHaveLength(2);
            expect(cards[0].title).toBe('A');
            expect(cards[1].title).toBe('B');
        });

        it('toCardProducts handles null/undefined gracefully', () => {
            expect(toCardProducts(null)).toEqual([]);
            expect(toCardProducts(undefined)).toEqual([]);
        });
    });

    describe('formatPrice', () => {
        it('formats simple number with currency and unit', () => {
            expect(formatPrice(349, 'уп.')).toBe('349 ₽/уп.');
        });

        it('formats large numbers with space separators', () => {
            const formatted = formatPrice(24796, 'шт.');
            // Ru locale uses non-breaking space or standard space
            expect(formatted.replace(/\s/g, ' ')).toBe('24 796 ₽/шт.');
        });

        it('defaults to шт. if unit is omitted', () => {
            expect(formatPrice(500)).toContain('₽/шт.');
        });

        it('handles non-numeric strings and 0 gracefully', () => {
            expect(formatPrice('abc')).toBe('0 ₽/шт.');
            expect(formatPrice(0)).toBe('0 ₽/шт.');
        });
    });
});
