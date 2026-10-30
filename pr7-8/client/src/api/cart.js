import { request } from './client';

/**
 * Получить корзину пользователя: GET /api/user/me/cart
 */
export async function getCartApi() {
    return request('/api/user/me/cart');
}

/**
 * Добавить товар в корзину: POST /api/user/me/cart/items
 * @param {number|string} productId
 * @param {number} quantity
 */
export async function addToCartApi(productId, quantity = 1) {
    return request('/api/user/me/cart/items', {
        method: 'POST',
        body: JSON.stringify({
            product_id: Number(productId),
            quantity: Number(quantity) || 1,
        }),
    });
}

/**
 * Изменить количество позиции: PUT /api/user/me/cart/items/:itemId
 * @param {number|string} itemId
 * @param {number} quantity
 */
export async function updateCartItemApi(itemId, quantity) {
    return request(`/api/user/me/cart/items/${itemId}`, {
        method: 'PUT',
        body: JSON.stringify({
            quantity: Number(quantity),
        }),
    });
}

/**
 * Удалить позицию из корзины: DELETE /api/user/me/cart/items/:itemId
 * @param {number|string} itemId
 */
export async function deleteCartItemApi(itemId) {
    return request(`/api/user/me/cart/items/${itemId}`, {
        method: 'DELETE',
    });
}

/**
 * Полностью очистить корзину: DELETE /api/user/me/cart
 */
export async function clearCartApi() {
    return request('/api/user/me/cart', {
        method: 'DELETE',
    });
}
