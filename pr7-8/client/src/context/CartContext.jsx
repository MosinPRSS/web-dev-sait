/* eslint-disable react-refresh/only-export-components */
import { createContext, useContext, useEffect, useState, useCallback, useMemo } from 'react';
import { useAuth } from './AuthContext';
import { getCartApi, addToCartApi, updateCartItemApi, deleteCartItemApi, clearCartApi } from '../api/cart';
import { toCardProduct } from '../api/catalog';

const CartContext = createContext(null);

export function CartProvider({ children }) {
    const { isAuthenticated, openAuth } = useAuth();
    const [cart, setCart] = useState(null);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState(null);

    // Загрузка корзины при авторизации
    const refreshCart = useCallback(async () => {
        if (!isAuthenticated) {
            setCart(null);
            return;
        }
        setLoading(true);
        setError(null);
        try {
            const data = await getCartApi();
            setCart(data);
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }, [isAuthenticated]);

    useEffect(() => {
        let isMounted = true;
        if (!isAuthenticated) {
            return;
        }

        getCartApi()
            .then((data) => {
                if (isMounted) setCart(data);
            })
            .catch((err) => {
                if (isMounted) setError(err.message);
            });

        return () => {
            isMounted = false;
        };
    }, [isAuthenticated]);

    // Добавление товара
    const addItem = useCallback(async (productId, quantity = 1) => {
        if (!isAuthenticated) {
            openAuth('login');
            return false;
        }
        setError(null);
        try {
            const updated = await addToCartApi(productId, quantity);
            setCart(updated);
            return true;
        } catch (err) {
            setError(err.message);
            throw err;
        }
    }, [isAuthenticated, openAuth]);

    // Изменение количества
    const updateQuantity = useCallback(async (itemId, quantity) => {
        if (!isAuthenticated) return;
        setError(null);
        try {
            if (quantity <= 0) {
                const updated = await deleteCartItemApi(itemId);
                setCart(updated);
            } else {
                const updated = await updateCartItemApi(itemId, quantity);
                setCart(updated);
            }
        } catch (err) {
            setError(err.message);
            throw err;
        }
    }, [isAuthenticated]);

    // Удаление позиции
    const removeItem = useCallback(async (itemId) => {
        if (!isAuthenticated) return;
        setError(null);
        try {
            const updated = await deleteCartItemApi(itemId);
            setCart(updated);
        } catch (err) {
            setError(err.message);
            throw err;
        }
    }, [isAuthenticated]);

    // Очистить корзину
    const clearAll = useCallback(async () => {
        if (!isAuthenticated) return;
        setError(null);
        try {
            const updated = await clearCartApi();
            setCart(updated);
        } catch (err) {
            setError(err.message);
            throw err;
        }
    }, [isAuthenticated]);

    // Список нормализованных позиций с товарами (поддерживаем оба регистра полей от сервера)
    const items = useMemo(() => {
        if (!isAuthenticated || !cart) return [];
        const rawList = cart.items || cart.Items || [];
        if (!Array.isArray(rawList)) return [];

        return rawList.map((item) => {
            const rawProduct = item.product || item.Product;
            const product = rawProduct ? toCardProduct(rawProduct) : null;
            return {
                id: item.ID || item.id,
                productId: item.product_id || item.ProductID,
                quantity: item.quantity || item.Quantity || 1,
                product,
            };
        });
    }, [cart, isAuthenticated]);

    // Суммарное количество единиц товаров
    const totalCount = useMemo(() => {
        return items.reduce((sum, item) => sum + (item.quantity || 0), 0);
    }, [items]);

    // Суммарная стоимость корзины
    const totalAmount = useMemo(() => {
        return items.reduce((sum, item) => {
            const price = Number(item.product?.price) || 0;
            return sum + price * (item.quantity || 0);
        }, 0);
    }, [items]);

    const value = {
        cart,
        items,
        totalCount,
        totalAmount,
        loading,
        error,
        refreshCart,
        addItem,
        updateQuantity,
        removeItem,
        clearAll,
    };

    return (
        <CartContext.Provider value={value}>
            {children}
        </CartContext.Provider>
    );
}

export function useCart() {
    const context = useContext(CartContext);
    if (!context) {
        throw new Error('useCart must be used within a CartProvider');
    }
    return context;
}
