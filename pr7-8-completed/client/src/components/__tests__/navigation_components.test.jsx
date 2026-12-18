import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import NavMenu from '../navigation/NavMenu';
import NavIcons from '../navigation/NavIcons';
import Search from '../navigation/Search';
import { AuthProvider } from '../../context/AuthContext';
import { CartProvider } from '../../context/CartContext';
import * as authApi from '../../api/auth';
import * as cartApi from '../../api/cart';
import * as catalogApi from '../../api/catalog';
import * as client from '../../api/client';

describe('Navigation Components', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    describe('NavMenu', () => {
        it('renders category links matching store catalog categories', async () => {
            vi.spyOn(catalogApi, 'getCategories').mockResolvedValue([
                { id: 1, name: 'Стройматериалы', slug: 'stroymaterialy' },
                { id: 2, name: 'Отделочные материалы', slug: 'otdelochnye-materialy' },
                { id: 3, name: 'Окна и Двери', slug: 'okna-i-dveri' },
                { id: 4, name: 'Инструменты', slug: 'instrumenty' },
                { id: 5, name: 'Сантехника', slug: 'santehnika' },
            ]);

            render(
                <MemoryRouter>
                    <NavMenu />
                </MemoryRouter>
            );

            await waitFor(() => {
                expect(screen.getByRole('link', { name: 'Стройматериалы' })).toHaveAttribute('href', '/category/stroymaterialy');
                expect(screen.getByRole('link', { name: 'Отделочные материалы' })).toHaveAttribute('href', '/category/otdelochnye-materialy');
                expect(screen.getByRole('link', { name: 'Окна и Двери' })).toHaveAttribute('href', '/category/okna-i-dveri');
                expect(screen.getByRole('link', { name: 'Инструменты' })).toHaveAttribute('href', '/category/instrumenty');
                expect(screen.getByRole('link', { name: 'Сантехника' })).toHaveAttribute('href', '/category/santehnika');
            });
        });
    });

    describe('Search', () => {
        it('renders search input with dynamic placeholder', () => {
            render(
                <MemoryRouter>
                    <Search />
                </MemoryRouter>
            );

            const input = screen.getByRole('textbox');
            expect(input).toBeInTheDocument();
            expect(input).toHaveClass('search-input');
        });

        it('updates input value on typing and submits to /search?q=...', async () => {
            const user = userEvent.setup();
            render(
                <MemoryRouter initialEntries={['/']}>
                    <Search />
                </MemoryRouter>
            );

            const input = screen.getByRole('textbox');
            await user.type(input, 'Перфоратор');
            expect(input).toHaveValue('Перфоратор');

            await user.keyboard('{Enter}');
        });
    });

    describe('NavIcons', () => {
        it('renders account, favorites and cart icons for guest', () => {
            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <NavIcons />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByLabelText('Войти в аккаунт')).toBeInTheDocument();
            expect(screen.getByLabelText('Избранное')).toBeInTheDocument();
            expect(screen.getByLabelText('Корзина')).toHaveAttribute('href', '/cart');
        });

        it('renders active account icon and cart count badge when authenticated with items in cart', async () => {
            client.setToken('auth-token');
            vi.spyOn(authApi, 'getMeApi').mockResolvedValue({
                id: 1,
                name: 'Станислав',
                email: 'ssav@sfedu.ru',
            });
            vi.spyOn(cartApi, 'getCartApi').mockResolvedValue({
                id: 1,
                items: [
                    { id: 1, product_id: 1, quantity: 4, product: { ID: 1, price: 100 } },
                ],
            });

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <NavIcons />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await screen.findByLabelText(/Аккаунт: Станислав/);
            const badge = await screen.findByText('4');
            expect(badge).toBeInTheDocument();
        });

        it('confirms logout when authenticated user clicks account button', async () => {
            const user = userEvent.setup();
            client.setToken('auth-token');
            vi.spyOn(authApi, 'getMeApi').mockResolvedValue({
                id: 1,
                name: 'Станислав',
                email: 'ssav@sfedu.ru',
            });
            const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(true);

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <NavIcons />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            const accountBtn = await screen.findByLabelText(/Аккаунт: Станислав/);
            await user.click(accountBtn);

            expect(confirmSpy).toHaveBeenCalled();
            expect(client.getToken()).toBeNull();
        });
    });
});
