import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Routes, Route } from 'react-router';
import Home from '../Home';
import Category from '../Category';
import Product from '../Product';
import Search from '../Search';
import Cart from '../Cart';
import NotFound from '../NotFound';
import { AuthProvider } from '../../context/AuthContext';
import { CartProvider } from '../../context/CartContext';
import * as catalogApi from '../../api/catalog';
import * as cartApi from '../../api/cart';
import * as authApi from '../../api/auth';
import * as client from '../../api/client';

describe('Application Pages', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    describe('NotFound Page', () => {
        it('renders 404 heading and empty grid', () => {
            render(
                <MemoryRouter>
                    <NotFound />
                </MemoryRouter>
            );

            expect(screen.getByText('404 - Не найдено :(')).toBeInTheDocument();
        });
    });

    describe('Home Page', () => {
        it('renders recommended products on successful fetch', async () => {
            const mockProducts = [
                {
                    ID: 1,
                    name: 'Цемент',
                    slug: 'cement',
                    price: 350,
                    unit: 'уп.',
                },
            ];
            vi.spyOn(catalogApi, 'getProducts').mockResolvedValue(mockProducts);

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Home />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('Рекомендуем')).toBeInTheDocument();
            await waitFor(() => {
                expect(screen.getByText('Цемент')).toBeInTheDocument();
            });
        });

        it('renders ErrorBox when loading fails', async () => {
            vi.spyOn(catalogApi, 'getProducts').mockRejectedValue(new Error('Network error'));

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Home />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await waitFor(() => {
                expect(screen.getByText('Ошибка: Network error')).toBeInTheDocument();
            });
        });
    });

    describe('Category Page', () => {
        it('renders category title and products for given slug', async () => {
            const mockProducts = [
                {
                    ID: 4,
                    name: 'Пила',
                    slug: 'pila',
                    price: 6000,
                    unit: 'шт.',
                    category: { name: 'Инструменты' },
                },
            ];
            vi.spyOn(catalogApi, 'getProducts').mockResolvedValue(mockProducts);

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter initialEntries={['/category/instrumenty']}>
                            <Routes>
                                <Route path="/category/:slug" element={<Category />} />
                            </Routes>
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await waitFor(() => {
                expect(screen.getByText('Инструменты')).toBeInTheDocument();
                expect(screen.getByText('Пила')).toBeInTheDocument();
            });
        });
    });

    describe('Product Page', () => {
        it('renders product details, specs, and checkout block', async () => {
            const mockProduct = {
                ID: 10,
                name: 'Перфоратор Makita',
                slug: 'perforator-makita',
                description: 'Мощный перфоратор SDS-plus',
                price: 7990,
                unit: 'шт.',
                brand: 'Makita',
                in_stock: true,
                stock: 5,
                images: [{ filepath: '/media/makita.png' }],
                attrs: [{ ID: 1, name: 'Мощность', value: '780 Вт' }],
            };
            vi.spyOn(catalogApi, 'getProduct').mockResolvedValue(catalogApi.toCardProduct(mockProduct));

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter initialEntries={['/product/perforator-makita']}>
                            <Routes>
                                <Route path="/product/:slug" element={<Product />} />
                            </Routes>
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await waitFor(() => {
                expect(screen.getByText('Перфоратор Makita')).toBeInTheDocument();
                expect(screen.getByText('Мощный перфоратор SDS-plus')).toBeInTheDocument();
                expect(screen.getByText('Мощность')).toBeInTheDocument();
                expect(screen.getByText('780 Вт')).toBeInTheDocument();
                expect(screen.getByText('В наличии: 5 шт.')).toBeInTheDocument();
            });
        });
    });

    describe('Search Page', () => {
        it('fetches search query and displays matching products', async () => {
            const mockProducts = [
                { ID: 1, name: 'Цемент М500', slug: 'cement', price: 349, unit: 'уп.' },
            ];
            vi.spyOn(catalogApi, 'getProducts').mockResolvedValue(mockProducts);

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter initialEntries={['/search?q=цемент']}>
                            <Routes>
                                <Route path="/search" element={<Search />} />
                            </Routes>
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await waitFor(() => {
                expect(screen.getByText('Поиск: цемент')).toBeInTheDocument();
                expect(screen.getByText('Цемент М500')).toBeInTheDocument();
            });
        });

        it('shows empty message when no products match', async () => {
            vi.spyOn(catalogApi, 'getProducts').mockResolvedValue([]);

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter initialEntries={['/search?q=несуществующий']}>
                            <Routes>
                                <Route path="/search" element={<Search />} />
                            </Routes>
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await waitFor(() => {
                expect(screen.getByText('Ничего не найдено')).toBeInTheDocument();
            });
        });
    });

    describe('Cart Page', () => {
        it('shows login prompt when guest visits cart page', () => {
            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Cart />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('Ваша корзина')).toBeInTheDocument();
            expect(screen.getByText('Войдите в аккаунт')).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'Войти в аккаунт' })).toBeInTheDocument();
        });

        it('shows empty cart message when authenticated user has no items', async () => {
            client.setToken('auth-token');
            vi.spyOn(authApi, 'getMeApi').mockResolvedValue({ id: 1, email: 'u@test.ru' });
            vi.spyOn(cartApi, 'getCartApi').mockResolvedValue({ id: 1, items: [] });

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Cart />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await waitFor(() => {
                expect(screen.getByText('Ваша корзина пуста')).toBeInTheDocument();
                expect(screen.getByRole('link', { name: 'Перейти к покупкам' })).toBeInTheDocument();
            });
        });

        it('renders summary sidebar and cart items when authenticated with items', async () => {
            const user = userEvent.setup();
            client.setToken('auth-token');
            vi.spyOn(authApi, 'getMeApi').mockResolvedValue({ id: 1, email: 'u@test.ru' });
            const mockCart = {
                id: 1,
                items: [
                    {
                        id: 10,
                        product_id: 1,
                        quantity: 4,
                        product: { ID: 1, name: 'Пила циркулярная', price: 6199, unit: 'шт.' },
                    },
                ],
            };
            vi.spyOn(cartApi, 'getCartApi').mockResolvedValue(mockCart);
            vi.spyOn(cartApi, 'clearCartApi').mockResolvedValue({ id: 1, items: [] });

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Cart />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await waitFor(() => {
                expect(screen.getByText('Всего выбрано товаров:')).toBeInTheDocument();
                expect(screen.getByText('4')).toBeInTheDocument();
                expect(screen.getByText('24 796 руб')).toBeInTheDocument();
                expect(screen.getByText('Пила циркулярная')).toBeInTheDocument();
            });

            // Test "Купить все"
            await user.click(screen.getByRole('button', { name: 'Купить все' }));
            expect(screen.getByText(/Заказ на сумму 24 796 руб оформлен!/)).toBeInTheDocument();
        });
    });
});
