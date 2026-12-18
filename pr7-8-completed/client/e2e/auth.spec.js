import { test, expect } from '@playwright/test';

test.describe('Authentication & Registration Dialog E2E', () => {
    test.beforeEach(async ({ page }) => {
        await page.route('**/api/categories', async (route) => {
            await route.fulfill({ status: 200, contentType: 'application/json', body: '[]' });
        });
        await page.route('**/api/products**', async (route) => {
            await route.fulfill({ status: 200, contentType: 'application/json', body: '[]' });
        });
        await page.route('**/api/user/me/cart**', async (route) => {
            await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ items: [] }) });
        });
    });

    test('Opens login dialog via header key icon and verifies layout', async ({ page }) => {
        await page.goto('/');

        const accountBtn = page.locator('button[aria-label="Войти в аккаунт"]');
        await expect(accountBtn).toBeVisible();
        await accountBtn.click();

        const dialog = page.locator('dialog.auth-dialog');
        await expect(dialog).toBeVisible();
        await expect(dialog.locator('.auth-dialog-title')).toHaveText('Вход');
        await expect(dialog.getByPlaceholder('E-Mail')).toBeVisible();
        await expect(dialog.getByPlaceholder('Пароль', { exact: true })).toBeVisible();
        await expect(dialog.getByRole('button', { name: 'Продолжить' })).toBeVisible();
    });

    test('Switches between login and registration with +2 fields', async ({ page }) => {
        await page.goto('/');
        await page.locator('button[aria-label="Войти в аккаунт"]').click();

        const dialog = page.locator('dialog.auth-dialog');

        // Switch to registration
        await dialog.getByText('Впервые? Зарегистрируйтесь сейчас!').click();
        await expect(dialog.locator('.auth-dialog-title')).toHaveText('Регистрация');
        await expect(dialog.getByPlaceholder('Фамилия и Имя')).toBeVisible();
        await expect(dialog.getByPlaceholder('E-Mail')).toBeVisible();
        await expect(dialog.getByPlaceholder('Пароль', { exact: true })).toBeVisible();
        await expect(dialog.getByPlaceholder('Повторите пароль')).toBeVisible();

        // Switch back to login
        await dialog.getByText('Уже есть аккаунт? Войти').click();
        await expect(dialog.locator('.auth-dialog-title')).toHaveText('Вход');
        await expect(dialog.getByPlaceholder('Фамилия и Имя')).not.toBeVisible();
        await expect(dialog.getByPlaceholder('Повторите пароль')).not.toBeVisible();
    });

    test('Validates password mismatch during registration', async ({ page }) => {
        await page.goto('/');
        await page.locator('button[aria-label="Войти в аккаунт"]').click();
        const dialog = page.locator('dialog.auth-dialog');
        await dialog.getByText('Впервые? Зарегистрируйтесь сейчас!').click();

        await dialog.getByPlaceholder('Фамилия и Имя').fill('Иван Иванов');
        await dialog.getByPlaceholder('E-Mail').fill('ivan@test.ru');
        await dialog.getByPlaceholder('Пароль', { exact: true }).fill('password123');
        await dialog.getByPlaceholder('Повторите пароль').fill('otherpassword');

        await dialog.getByRole('button', { name: 'Продолжить' }).click();
        await expect(dialog.locator('.auth-dialog-error')).toHaveText('Пароли не совпадают');
    });

    test('Successful registration sets auth token and updates header state', async ({ page }) => {
        await page.route('**/api/user/register', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({
                    token: 'fake-jwt-token-registered',
                    user: { id: 2, name: 'Иван Иванов', email: 'ivan@test.ru' },
                }),
            });
        });

        await page.goto('/');
        await page.locator('button[aria-label="Войти в аккаунт"]').click();
        const dialog = page.locator('dialog.auth-dialog');
        await dialog.getByText('Впервые? Зарегистрируйтесь сейчас!').click();

        await dialog.getByPlaceholder('Фамилия и Имя').fill('Иван Иванов');
        await dialog.getByPlaceholder('E-Mail').fill('ivan@test.ru');
        await dialog.getByPlaceholder('Пароль', { exact: true }).fill('secret123');
        await dialog.getByPlaceholder('Повторите пароль').fill('secret123');

        await dialog.getByRole('button', { name: 'Продолжить' }).click();

        // Modal closes
        await expect(dialog).not.toBeVisible();

        // Header button indicates logged in user
        const loggedInBtn = page.locator('button[aria-label="Аккаунт: Иван Иванов"]');
        await expect(loggedInBtn).toBeVisible();
    });

    test('Successful login and subsequent logout', async ({ page }) => {
        await page.route('**/api/user/login', async (route) => {
            await route.fulfill({
                status: 200,
                contentType: 'application/json',
                body: JSON.stringify({
                    token: 'fake-jwt-token-login',
                    user: { id: 1, name: 'Администратор', email: 'admin@material-express.ru' },
                }),
            });
        });

        await page.goto('/');
        await page.locator('button[aria-label="Войти в аккаунт"]').click();
        const dialog = page.locator('dialog.auth-dialog');

        await dialog.getByPlaceholder('E-Mail').fill('admin@material-express.ru');
        await dialog.getByPlaceholder('Пароль', { exact: true }).fill('1234');
        await dialog.getByRole('button', { name: 'Продолжить' }).click();

        await expect(dialog).not.toBeVisible();
        const accountBtn = page.locator('button[aria-label="Аккаунт: Администратор"]');
        await expect(accountBtn).toBeVisible();

        // Logout via confirm dialog
        page.once('dialog', async (d) => {
            await d.accept();
        });
        await accountBtn.click();

        await expect(page.locator('button[aria-label="Войти в аккаунт"]')).toBeVisible();
    });
});
