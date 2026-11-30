import { test, expect } from '@playwright/test';

test.describe('Cart & Checkout Flow E2E', () => {
    const mockCategories = [
        { ID: 1, name: 'Инструменты', slug: 'instrumenty' },
    ];

    const mockProducts = [
        {
            ID: 1,
            name: 'Пила циркулярная Stavr ПДЭ-235/2100',
            slug: 'pila-cirkulyarnaya-stavr',
            price: 6199,
            unit: 'шт.',
            brand: 'Stavr',
            in_stock: true,
            stock: 10,
            delivery_info: 'Доставим завтра',
            images: [{ filepath: '/media/pila.png', is_primary: true }],
        },
        {
            ID: 2,
            name: 'Перфоратор Makita HR2470',
            slug: 'perforator-makita-hr2470',
            price: 11490,
            unit: 'шт.',
            brand: 'Makita',
            in_stock: true,
            stock: 5,
            delivery_info: 'Доставим завтра',
            images: [{ filepath: '/media/makita.png', is_primary: true }],
        },
    ];

    test.beforeEach(async ({ page }) => {
        await page.route('**/api/categories', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify(mockCategories),
            });
        });

        await page.route('**/api/products**', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify(mockProducts),
            });
        });
    });

    test('Guest clicking "В корзину" opens AuthDialog', async ({ page }) => {
        await page.goto('/');

        const addToCartBtn = page.getByRole('button', { name: 'В корзину' }).first();
        await expect(addToCartBtn).toBeVisible();
        await addToCartBtn.click();

        const dialog = page.locator('dialog.auth-dialog');
        await expect(dialog).toBeVisible();
        await expect(dialog.locator('.auth-dialog-title')).toHaveText('Вход');
    });

    test('Guest visiting /cart sees unauthorized message with button to log in', async ({ page }) => {
        await page.goto('/cart');

        await expect(page.locator('.main-title-text')).toHaveText('Ваша корзина');
        await expect(page.locator('.cart-empty-title')).toHaveText('Войдите в аккаунт');
        await expect(page.locator('.cart-empty-desc')).toContainText('авторизуйтесь на сайте');

        const loginBtn = page.locator('.cart-empty-btn');
        await expect(loginBtn).toBeVisible();
        await loginBtn.click();

        const dialog = page.locator('dialog.auth-dialog');
        await expect(dialog).toBeVisible();
    });

    test('Authenticated user with empty cart sees empty state and shop link', async ({ page }) => {
        await page.route('**/api/user/me', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({ ID: 1, email: 'petr@test.ru', full_name: 'Петр Васильев' }),
            });
        });

        await page.route('**/api/user/me/cart', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({
                    ID: 10,
                    user_id: 1,
                    items: [],
                }),
            });
        });

        await page.addInitScript(() => {
            localStorage.setItem('material_express_token', 'mock-token-xyz');
        });

        await page.goto('/cart');

        await expect(page.locator('.cart-empty-title')).toHaveText('Ваша корзина пуста');
        const shopLink = page.getByRole('link', { name: 'Перейти к покупкам' });
        await expect(shopLink).toBeVisible();
        await expect(shopLink).toHaveAttribute('href', '/');
    });

    test('Authenticated user adds product to cart and badge increments', async ({ page }) => {
        let cartItems = [];

        await page.route('**/api/user/me', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({ ID: 1, email: 'petr@test.ru', full_name: 'Петр Васильев' }),
            });
        });

        await page.route('**/api/user/me/cart', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({ ID: 10, user_id: 1, items: cartItems }),
            });
        });

        await page.route('**/api/user/me/cart/items', async (route) => {
            const body = route.request().postDataJSON();
            const newItem = {
                ID: 101,
                cart_id: 10,
                product_id: body.product_id,
                quantity: body.quantity || 1,
                product: mockProducts.find((p) => p.ID === body.product_id),
            };
            cartItems = [newItem];
            await route.fulfill({
                status: 201,
                contentType: 'application/json',
                body: JSON.stringify({
                    ID: 10,
                    user_id: 1,
                    items: cartItems,
                }),
            });
        });

        await page.addInitScript(() => {
            localStorage.setItem('material_express_token', 'mock-token-xyz');
        });

        await page.goto('/');

        // Cart badge initially absent
        await expect(page.locator('.icon-badge')).not.toBeVisible();

        // Add first product
        const firstCardAddToCart = page.getByRole('button', { name: 'В корзину' }).first();
        await firstCardAddToCart.click();

        // Button briefly shows "В корзине ✓"
        await expect(page.getByRole('button', { name: 'В корзине ✓' })).toBeVisible();

        // Badge now shows "1"
        await expect(page.locator('.icon-badge')).toHaveText('1');
    });

    test('Full cart management: inspect items, quantity changes, single buy, clear cart', async ({ page }) => {
        let cartState = {
            ID: 10,
            user_id: 1,
            items: [
                {
                    ID: 101,
                    cart_id: 10,
                    product_id: 1,
                    quantity: 2,
                    product: mockProducts[0],
                },
                {
                    ID: 102,
                    cart_id: 10,
                    product_id: 2,
                    quantity: 1,
                    product: mockProducts[1],
                },
            ],
        };

        await page.route('**/api/user/me', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({ ID: 1, email: 'petr@test.ru', full_name: 'Петр Васильев' }),
            });
        });

        await page.route('**/api/user/me/cart', async (route) => {
            if (route.request().method() === 'GET') {
                await route.fulfill({
                    status: 200,
                    contentType: 'application/json',
                    body: JSON.stringify(cartState),
                });
            } else if (route.request().method() === 'DELETE') {
                cartState = { ID: 10, user_id: 1, items: [] };
                await route.fulfill({
                    status: 200,
                    contentType: 'application/json',
                    body: JSON.stringify(cartState),
                });
            }
        });

        await page.route('**/api/user/me/cart/items/*', async (route) => {
            const url = route.request().url();
            const itemId = parseInt(url.split('/').pop(), 10);
            const method = route.request().method();

            if (method === 'PUT') {
                const body = route.request().postDataJSON();
                const item = cartState.items.find((i) => i.ID === itemId);
                if (item) {
                    item.quantity = body.quantity;
                }
                await route.fulfill({
                    status: 200,
                    contentType: 'application/json',
                    body: JSON.stringify(cartState),
                });
            } else if (method === 'DELETE') {
                cartState.items = cartState.items.filter((i) => i.ID !== itemId);
                await route.fulfill({
                    status: 200,
                    contentType: 'application/json',
                    body: JSON.stringify(cartState),
                });
            }
        });

        await page.addInitScript(() => {
            localStorage.setItem('material_express_token', 'mock-token-xyz');
        });

        await page.goto('/cart');

        // Check summary card: 2 items + 1 item = 3 items total
        // Total price = 6199*2 + 11490*1 = 12398 + 11490 = 23888
        await expect(page.locator('.cart-summary-count')).toHaveText('3');
        await expect(page.locator('.cart-summary-total')).toContainText('23');

        // Both cards are visible
        const cards = page.locator('.cart-card');
        await expect(cards).toHaveCount(2);
        await expect(page.getByText('Пила циркулярная Stavr ПДЭ-235/2100')).toBeVisible();
        await expect(page.getByText('Перфоратор Makita HR2470')).toBeVisible();

        // Increment quantity on second item (Makita) from 1 to 2
        const makitaCard = cards.filter({ hasText: 'Перфоратор Makita' });
        await expect(makitaCard.locator('.cart-card-qty-value')).toHaveText('1 шт.');
        await makitaCard.getByTitle('Увеличить').click();
        await expect(makitaCard.locator('.cart-card-qty-value')).toHaveText('2 шт.');
        // Now total items count should be 4
        await expect(page.locator('.cart-summary-count')).toHaveText('4');

        // Decrement quantity on Stavr from 2 to 1
        const stavrCard = cards.filter({ hasText: 'Пила циркулярная' });
        await stavrCard.getByTitle('Уменьшить').click();
        await expect(stavrCard.locator('.cart-card-qty-value')).toHaveText('1 шт.');
        await expect(page.locator('.cart-summary-count')).toHaveText('3');

        // Click "Купить сейчас" on Makita
        await makitaCard.getByRole('button', { name: 'Купить сейчас' }).click();

        // Order success banner appears
        await expect(page.locator('.cart-checkout-success')).toBeVisible();
        await expect(page.locator('.cart-checkout-success')).toContainText('Перфоратор Makita');

        // Makita was removed; only 1 card remains
        await expect(page.locator('.cart-card')).toHaveCount(1);
        await expect(page.locator('.cart-summary-count')).toHaveText('1');

        // Click "Очистить корзину"
        await page.getByRole('button', { name: 'Очистить корзину' }).click();

        // Cart is now empty
        await expect(page.locator('.cart-empty-title')).toHaveText('Ваша корзина пуста');
    });

    test('Checkout all items via "Купить все"', async ({ page }) => {
        let cartCleared = false;

        await page.route('**/api/user/me', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({ ID: 1, email: 'petr@test.ru', full_name: 'Петр Васильев' }),
            });
        });

        await page.route('**/api/user/me/cart', async (route) => {
            if (route.request().method() === 'GET') {
                await route.fulfill({
                    status: 200,
                    contentType: 'application/json',
                    body: JSON.stringify({
                        ID: 10,
                        user_id: 1,
                        items: cartCleared
                            ? []
                            : [
                                  {
                                      ID: 101,
                                      cart_id: 10,
                                      product_id: 1,
                                      quantity: 1,
                                      product: mockProducts[0],
                                  },
                              ],
                    }),
                });
            } else if (route.request().method() === 'DELETE') {
                cartCleared = true;
                await route.fulfill({
                    status: 200,
                    contentType: 'application/json',
                    body: JSON.stringify({ ID: 10, user_id: 1, items: [] }),
                });
            }
        });

        await page.addInitScript(() => {
            localStorage.setItem('material_express_token', 'mock-token-xyz');
        });

        await page.goto('/cart');

        await expect(page.locator('.cart-summary-count')).toHaveText('1');

        // Click "Купить все"
        await page.getByRole('button', { name: 'Купить все' }).click();

        // Success notification shows
        await expect(page.locator('.cart-checkout-success')).toContainText('Заказ на сумму');
        await expect(page.locator('.cart-checkout-success')).toContainText('оформлен!');

        // Cart transitions to empty state
        await expect(page.locator('.cart-empty-title')).toHaveText('Ваша корзина пуста');
    });
});
