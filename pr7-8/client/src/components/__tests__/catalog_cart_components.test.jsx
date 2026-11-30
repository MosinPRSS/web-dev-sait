import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import Card from '../Card';
import CardGrid from '../CardGrid';
import CartCard from '../cart/CartCard';
import ProductCheckout from '../product/ProductCheckout';
import FilterSection from '../filter/FilterSection';
import { AuthProvider } from '../../context/AuthContext';
import { CartProvider } from '../../context/CartContext';
import * as cartApi from '../../api/cart';
import * as client from '../../api/client';
import * as authApi from '../../api/auth';

describe('Catalog & Cart Components', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    describe('Card', () => {
        const productProps = {
            id: 1,
            title: 'Пила циркулярная Stavr',
            price: 6199,
            unit: 'шт.',
            image: '/media/pila.png',
            deliveryInfo: 'Доставим завтра',
            to: '/product/pila-cirkulyarnaya',
        };

        it('renders title, price, unit and delivery info', () => {
            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Card {...productProps} />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('Пила циркулярная Stavr')).toBeInTheDocument();
            expect(screen.getByText('6 199 ₽/шт.')).toBeInTheDocument();
            expect(screen.getByText('Доставим завтра')).toBeInTheDocument();
            expect(screen.getByRole('img')).toHaveAttribute('src', '/media/pila.png');
        });

        it('renders placeholder when image is missing', () => {
            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Card {...productProps} image={null} />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('Нет фото')).toBeInTheDocument();
        });

        it('adds product to cart when clicked and shows confirmation', async () => {
            const user = userEvent.setup();
            client.setToken('auth-token');
            vi.spyOn(authApi, 'getMeApi').mockResolvedValue({ id: 1, email: 'u@test.ru' });
            vi.spyOn(cartApi, 'getCartApi').mockResolvedValue({ id: 1, items: [] });
            vi.spyOn(cartApi, 'addToCartApi').mockResolvedValue({
                id: 1,
                items: [{ id: 10, product_id: 1, quantity: 1 }],
            });

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <Card {...productProps} />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            const addBtn = screen.getByRole('button', { name: 'В корзину' });
            await user.click(addBtn);

            await waitFor(() => {
                expect(screen.getByText('В корзине ✓')).toBeInTheDocument();
            });
        });
    });

    describe('CardGrid', () => {
        it('renders list of products as cards', () => {
            const products = [
                { id: 1, title: 'Товар 1', price: 100, unit: 'шт.', slug: 't1' },
                { id: 2, title: 'Товар 2', price: 200, unit: 'уп.', slug: 't2' },
            ];

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <CardGrid products={products} />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('Товар 1')).toBeInTheDocument();
            expect(screen.getByText('Товар 2')).toBeInTheDocument();
        });
    });

    describe('CartCard', () => {
        const cartItem = {
            id: 55,
            productId: 1,
            quantity: 3,
            product: {
                id: 1,
                title: 'Цемент М500',
                price: 349,
                unit: 'уп.',
                image: '/media/cement.png',
                deliveryInfo: 'Доставка завтра',
            },
        };

        it('renders item title, price, quantity controls and buy single button', () => {
            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <CartCard item={cartItem} onBuySingle={vi.fn()} />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('Цемент М500')).toBeInTheDocument();
            expect(screen.getByText('349 ₽/уп.')).toBeInTheDocument();
            expect(screen.getByText('3 шт.')).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'Купить сейчас' })).toBeInTheDocument();
        });

        it('calls onBuySingle when "Купить сейчас" is clicked', async () => {
            const user = userEvent.setup();
            const onBuySingle = vi.fn();

            render(
                <AuthProvider>
                    <CartProvider>
                        <MemoryRouter>
                            <CartCard item={cartItem} onBuySingle={onBuySingle} />
                        </MemoryRouter>
                    </CartProvider>
                </AuthProvider>
            );

            await user.click(screen.getByRole('button', { name: 'Купить сейчас' }));
            expect(onBuySingle).toHaveBeenCalledWith(cartItem);
        });
    });

    describe('ProductCheckout', () => {
        const inStockProduct = {
            id: 1,
            price: 6199,
            unit: 'шт.',
            inStock: true,
            stock: 10,
            deliveryInfo: 'Доставим завтра',
        };

        it('allows incrementing and decrementing quantity within stock limit', async () => {
            const user = userEvent.setup();
            render(
                <AuthProvider>
                    <CartProvider>
                        <ProductCheckout product={inStockProduct} />
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('1')).toBeInTheDocument();

            const plusBtn = screen.getByRole('button', { name: '+' });
            await user.click(plusBtn);
            expect(screen.getByText('2')).toBeInTheDocument();
            expect(screen.getByText(/Итого: 12 398 ₽\/шт\./)).toBeInTheDocument();

            const minusBtn = screen.getByRole('button', { name: '−' });
            await user.click(minusBtn);
            expect(screen.getByText('1')).toBeInTheDocument();
        });

        it('disables controls and button when product is out of stock', () => {
            const outOfStock = { ...inStockProduct, inStock: false, stock: 0 };
            render(
                <AuthProvider>
                    <CartProvider>
                        <ProductCheckout product={outOfStock} />
                    </CartProvider>
                </AuthProvider>
            );

            expect(screen.getByText('Нет в наличии')).toBeInTheDocument();
            expect(screen.getByRole('button', { name: 'В корзину' })).toBeDisabled();
        });
    });

    describe('FilterSection', () => {
        it('renders filter checkboxes and shows total count', async () => {
            const user = userEvent.setup();
            render(<FilterSection totalCount={42} />);

            expect(screen.getByText('Найдено 42 товара')).toBeInTheDocument();
            const checkboxes = screen.getAllByRole('checkbox');
            expect(checkboxes.length).toBe(4);

            await user.click(checkboxes[0]);
            expect(checkboxes[0]).toBeChecked();
        });
    });
});
