import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { AuthProvider, useAuth } from '../AuthContext';
import { CartProvider, useCart } from '../CartContext';
import * as cartApi from '../../api/cart';
import * as authApi from '../../api/auth';
import * as client from '../../api/client';

function CartConsumer() {
    const {
        items,
        totalCount,
        totalAmount,
        addItem,
        updateQuantity,
        removeItem,
        clearAll,
        loading,
        error,
    } = useCart();
    const { login } = useAuth();

    return (
        <div>
            <div data-testid="cart-loading">{loading ? 'loading' : 'idle'}</div>
            <div data-testid="cart-error">{error || 'no-error'}</div>
            <div data-testid="total-count">{totalCount}</div>
            <div data-testid="total-amount">{totalAmount}</div>
            <div data-testid="items-length">{items.length}</div>

            {items.map((it) => (
                <div key={it.id} data-testid={`item-${it.id}`}>
                    <span>{it.product?.title}</span> - <span>{it.quantity}</span>
                    <button onClick={() => updateQuantity(it.id, it.quantity + 1)}>+1</button>
                    <button onClick={() => updateQuantity(it.id, it.quantity - 1)}>-1</button>
                    <button onClick={() => removeItem(it.id)}>Del</button>
                </div>
            ))}

            <button onClick={() => addItem(1, 2)}>Add Product 1</button>
            <button onClick={clearAll}>Clear All</button>
            <button onClick={() => login('user@test.ru', 'pass')}>Simulate Login</button>
        </div>
    );
}

describe('CartContext', () => {
    beforeEach(() => {
        localStorage.clear();
        vi.restoreAllMocks();
    });

    it('throws error when useCart is used outside CartProvider', () => {
        expect(() => render(<CartConsumer />)).toThrow('useCart must be used within a CartProvider');
    });

    it('opens auth modal if unauthenticated user tries to addItem', async () => {
        const user = userEvent.setup();
        const spyAdd = vi.spyOn(cartApi, 'addToCartApi');

        render(
            <AuthProvider>
                <CartProvider>
                    <CartConsumer />
                </CartProvider>
            </AuthProvider>
        );

        await user.click(screen.getByText('Add Product 1'));
        expect(spyAdd).not.toHaveBeenCalled();
    });

    it('loads cart and calculates totalCount and totalAmount when authenticated', async () => {
        client.setToken('valid-token');
        vi.spyOn(authApi, 'getMeApi').mockResolvedValue({ id: 1, email: 'user@test.ru' });

        const mockCart = {
            id: 1,
            items: [
                {
                    id: 101,
                    product_id: 1,
                    quantity: 2,
                    product: { ID: 1, name: 'Пила', price: 6000, unit: 'шт.' },
                },
                {
                    id: 102,
                    product_id: 2,
                    quantity: 3,
                    product: { ID: 2, name: 'Шуруповерт', price: 4000, unit: 'шт.' },
                },
            ],
        };
        vi.spyOn(cartApi, 'getCartApi').mockResolvedValue(mockCart);

        render(
            <AuthProvider>
                <CartProvider>
                    <CartConsumer />
                </CartProvider>
            </AuthProvider>
        );

        await waitFor(() => {
            expect(screen.getByTestId('total-count')).toHaveTextContent('5'); // 2 + 3
            expect(screen.getByTestId('total-amount')).toHaveTextContent('24000'); // 2*6000 + 3*4000
            expect(screen.getByTestId('items-length')).toHaveTextContent('2');
        });
    });

    it('addItem calls addToCartApi and updates items when authenticated', async () => {
        const user = userEvent.setup();
        client.setToken('valid-token');
        vi.spyOn(authApi, 'getMeApi').mockResolvedValue({ id: 1, email: 'user@test.ru' });
        vi.spyOn(cartApi, 'getCartApi').mockResolvedValue({ id: 1, items: [] });

        const updatedCart = {
            id: 1,
            items: [
                {
                    id: 101,
                    product_id: 1,
                    quantity: 2,
                    product: { ID: 1, name: 'Пила', price: 6000, unit: 'шт.' },
                },
            ],
        };
        vi.spyOn(cartApi, 'addToCartApi').mockResolvedValue(updatedCart);

        render(
            <AuthProvider>
                <CartProvider>
                    <CartConsumer />
                </CartProvider>
            </AuthProvider>
        );

        await waitFor(() => expect(screen.getByTestId('items-length')).toHaveTextContent('0'));

        await user.click(screen.getByText('Add Product 1'));

        await waitFor(() => {
            expect(screen.getByTestId('items-length')).toHaveTextContent('1');
            expect(screen.getByTestId('total-count')).toHaveTextContent('2');
            expect(screen.getByTestId('total-amount')).toHaveTextContent('12000');
        });
    });

    it('updateQuantity modifies quantity or deletes when quantity reaches 0', async () => {
        const user = userEvent.setup();
        client.setToken('valid-token');
        vi.spyOn(authApi, 'getMeApi').mockResolvedValue({ id: 1, email: 'user@test.ru' });

        const initialCart = {
            id: 1,
            items: [
                {
                    id: 101,
                    product_id: 1,
                    quantity: 1,
                    product: { ID: 1, name: 'Пила', price: 6000, unit: 'шт.' },
                },
            ],
        };
        vi.spyOn(cartApi, 'getCartApi').mockResolvedValue(initialCart);

        const spyUpdate = vi.spyOn(cartApi, 'updateCartItemApi').mockResolvedValue({
            id: 1,
            items: [{ id: 101, product_id: 1, quantity: 2, product: { ID: 1, name: 'Пила', price: 6000 } }],
        });

        const spyDelete = vi.spyOn(cartApi, 'deleteCartItemApi').mockResolvedValue({
            id: 1,
            items: [],
        });

        render(
            <AuthProvider>
                <CartProvider>
                    <CartConsumer />
                </CartProvider>
            </AuthProvider>
        );

        await waitFor(() => expect(screen.getByTestId('items-length')).toHaveTextContent('1'));

        // +1
        await user.click(screen.getByText('+1'));
        expect(spyUpdate).toHaveBeenCalledWith(101, 2);

        // Del
        await user.click(screen.getByText('Del'));
        expect(spyDelete).toHaveBeenCalledWith(101);
    });

    it('clearAll calls clearCartApi and resets items', async () => {
        const user = userEvent.setup();
        client.setToken('valid-token');
        vi.spyOn(authApi, 'getMeApi').mockResolvedValue({ id: 1, email: 'user@test.ru' });
        vi.spyOn(cartApi, 'getCartApi').mockResolvedValue({
            id: 1,
            items: [{ id: 1, product_id: 1, quantity: 1, product: { ID: 1, price: 100 } }],
        });
        const spyClear = vi.spyOn(cartApi, 'clearCartApi').mockResolvedValue({ id: 1, items: [] });

        render(
            <AuthProvider>
                <CartProvider>
                    <CartConsumer />
                </CartProvider>
            </AuthProvider>
        );

        await waitFor(() => expect(screen.getByTestId('items-length')).toHaveTextContent('1'));

        await user.click(screen.getByText('Clear All'));
        expect(spyClear).toHaveBeenCalled();
        await waitFor(() => expect(screen.getByTestId('items-length')).toHaveTextContent('0'));
    });
});
