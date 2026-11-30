import { test, expect } from '@playwright/test';

test.describe('Catalog & Navigation E2E', () => {
    test.beforeEach(async ({ page }) => {
        // Mock categories API
        await page.route('**/api/categories', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify([
                    { ID: 1, name: 'Стройматериалы', slug: 'stroymaterialy' },
                    { ID: 2, name: 'Отделочные материалы', slug: 'otdelochnye-materialy' },
                    { ID: 3, name: 'Окна и Двери', slug: 'okna-i-dveri' },
                    { ID: 4, name: 'Инструменты', slug: 'instrumenty' },
                    { ID: 5, name: 'Сантехника', slug: 'santehnika' },
                ]),
            });
        });

        // Mock recommended products API
        await page.route('**/api/products?limit=8', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify([
                    {
                        ID: 1,
                        name: 'Пила циркулярная Stavr ПДЭ-235/2100',
                        slug: 'pila-cirkulyarnaya-stavr',
                        price: 6199,
                        unit: 'шт.',
                        brand: 'Stavr',
                        in_stock: true,
                        stock: 12,
                        delivery_info: 'Доставим завтра',
                        images: [{ filepath: '/media/pila.png', is_primary: true }],
                    },
                    {
                        ID: 2,
                        name: 'Шуруповерт Bosch 18V',
                        slug: 'shurupovyort-bosch',
                        price: 8490,
                        unit: 'шт.',
                        brand: 'Bosch',
                        in_stock: true,
                        stock: 8,
                        delivery_info: 'Доставим завтра',
                        images: [{ filepath: '/media/bosch.png', is_primary: true }],
                    },
                ]),
            });
        });
    });

    test('Homepage renders navigation header, products grid, and footer', async ({ page }) => {
        await page.goto('/');

        // Header logo
        await expect(page.locator('.logo-title')).toHaveText('Материал Экспресс');

        // Nav categories
        await expect(page.locator('.nav-menu').getByRole('link', { name: 'Стройматериалы' })).toBeVisible();
        await expect(page.locator('.nav-menu').getByRole('link', { name: 'Инструменты' })).toBeVisible();

        // Main recommended products
        await expect(page.locator('.main-title-text')).toHaveText('Рекомендуем');
        await expect(page.getByText('Пила циркулярная Stavr ПДЭ-235/2100')).toBeVisible();
        await expect(page.getByText('Шуруповерт Bosch 18V')).toBeVisible();

        // Footer
        await expect(page.locator('.footer')).toBeVisible();
    });

    test('Navigates to Category page with category items and filters', async ({ page }) => {
        await page.route('**/api/products*category=instrumenty*', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify([
                    {
                        ID: 1,
                        name: 'Пила циркулярная Stavr ПДЭ-235/2100',
                        slug: 'pila-cirkulyarnaya-stavr',
                        price: 6199,
                        unit: 'шт.',
                        category: { name: 'Инструменты' },
                        in_stock: true,
                        delivery_info: 'Доставим завтра',
                    },
                ]),
            });
        });

        await page.goto('/');
        await page.locator('.nav-menu').getByRole('link', { name: 'Инструменты' }).click();

        await expect(page).toHaveURL(/\/category\/instrumenty/);
        await expect(page.locator('.main-title-text')).toHaveText('Инструменты');
        await expect(page.getByText('Найдено 1 товара')).toBeVisible();
        await expect(page.getByText('Пила циркулярная Stavr ПДЭ-235/2100')).toBeVisible();
    });

    test('Performs search query and renders search results', async ({ page }) => {
        await page.route('**/api/products*q=*', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify([
                    {
                        ID: 1,
                        name: 'Пила циркулярная Stavr ПДЭ-235/2100',
                        slug: 'pila-cirkulyarnaya-stavr',
                        price: 6199,
                        unit: 'шт.',
                    },
                ]),
            });
        });

        await page.goto('/');
        const searchInput = page.locator('.search-input');
        await searchInput.fill('пила');
        await searchInput.press('Enter');

        await expect(page).toHaveURL(/\/search\?q=%D0%BF%D0%B8%D0%BB%D0%B0/);
        await expect(page.locator('.main-title-text')).toHaveText('Поиск: пила');
        await expect(page.getByText('Пила циркулярная Stavr ПДЭ-235/2100')).toBeVisible();
    });

    test('Navigates to Product details page with specifications and checkout controls', async ({ page }) => {
        await page.route('**/api/products/pila-cirkulyarnaya-stavr', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({
                    ID: 1,
                    name: 'Пила циркулярная Stavr ПДЭ-235/2100',
                    slug: 'pila-cirkulyarnaya-stavr',
                    description: 'Мощная сетевая дисковая пила для продольного и поперечного распила дерева.',
                    price: 6199,
                    unit: 'шт.',
                    brand: 'Stavr',
                    in_stock: true,
                    stock: 12,
                    delivery_info: 'Доставим завтра',
                    images: [{ filepath: '/media/pila.png' }],
                    attrs: [
                        { ID: 1, name: 'Мощность', value: '2100 Вт' },
                        { ID: 2, name: 'Диаметр диска', value: '235 мм' },
                    ],
                }),
            });
        });

        await page.goto('/');
        await page.locator('.card-image-link').first().click();

        await expect(page).toHaveURL(/\/product\/pila-cirkulyarnaya-stavr/);
        await expect(page.getByText('Мощная сетевая дисковая пила')).toBeVisible();
        await expect(page.getByText('Мощность')).toBeVisible();
        await expect(page.getByText('2100 Вт')).toBeVisible();
        await expect(page.getByText('В наличии: 12 шт.')).toBeVisible();

        // Quantity controls
        await page.getByRole('button', { name: '+' }).click();
        await expect(page.locator('.quantity-value')).toHaveText('2');
        await expect(page.locator('.total-price-text')).toContainText('12 398');
    });
});
