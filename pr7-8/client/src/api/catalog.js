import { mediaUrl, request } from './client';

/** Список категорий: GET /api/categories */
export function getCategories() {
    return request('/api/categories');
}

/**
 * Список товаров: GET /api/products
 * @param {{category?: string, q?: string, limit?: number}} params
 */
export function getProducts(params = {}) {
    const query = new URLSearchParams();
    if (params.category) query.set('category', params.category);
    if (params.q) query.set('q', params.q);
    if (params.limit) query.set('limit', String(params.limit));
    const qs = query.toString();
    return request(`/api/products${qs ? `?${qs}` : ''}`);
}

/** Товар по ID или slug: GET /api/products/:idOrSlug */
export async function getProduct(idOrSlug) {
    const product = await request(`/api/products/${encodeURIComponent(idOrSlug)}`);
    // товар по slug - сразу готовы данные карточки
    return toCardProduct(product);
}

/** Приведение ответа сервера к формату карточки магазина */
export function toCardProduct(api) {
    const image = Array.isArray(api.images) && api.images.length > 0
        ? mediaUrl(api.images.find((img) => img.is_primary === true)?.filepath || api.images[0].filepath)
        : null;

    return {
        id: api.ID,
        slug: api.slug,
        title: api.name,
        price: api.price,
        unit: api.unit,
        brand: api.brand,
        inStock: api.in_stock,
        stock: api.stock,
        deliveryInfo: api.delivery_info,
        description: api.description,
        image,
        images: Array.isArray(api.images)
            ? api.images.map((img) => ({ ...img, url: mediaUrl(img.filepath) }))
            : [],
        category: api.category,
        attrs: Array.isArray(api.attrs)
            ? api.attrs.map((attr, index) => ({ id: attr.ID ?? index, name: attr.name, value: attr.value }))
            : [],
    };
}

/** Приведение списка товаров к формату карточек */
export function toCardProducts(list) {
    return (list || []).map(toCardProduct);
}

/** Формат цены: 349 -> "349 ₽/уп.", 12500 -> "12 500 ₽/шт." */
export function formatPrice(price, unit = 'шт.') {
    const number = Number(price) || 0;
    const formatted = number.toLocaleString('ru-RU', { maximumFractionDigits: 2 });
    return `${formatted} ₽/${unit}`;
}
