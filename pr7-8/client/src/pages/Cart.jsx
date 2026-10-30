import { useState } from 'react';
import { Link } from 'react-router';
import { useAuth } from '../context/AuthContext';
import { useCart } from '../context/CartContext';
import TitlePage from '../components/TitlePage';
import CartCard from '../components/cart/CartCard';
import { Loading } from '../components/Loading';
import '../styles/Cart.css';

export default function Cart() {
    const { isAuthenticated, openAuth } = useAuth();
    const { items, totalCount, totalAmount, loading, clearAll, removeItem } = useCart();
    const [orderMessage, setOrderMessage] = useState('');

    const handleBuyAll = async () => {
        if (items.length === 0) return;
        setOrderMessage(`Заказ на сумму ${totalAmount.toLocaleString('ru-RU')} руб оформлен! Менеджер свяжется с вами для уточнения деталей доставки.`);
        try {
            await clearAll();
        } catch {
            // ignore
        }
    };

    const handleBuySingle = async (item) => {
        const product = item.product;
        const sum = (Number(product.price) || 0) * item.quantity;
        setOrderMessage(`Заказ на «${product.title}» (${item.quantity} шт.) на сумму ${sum.toLocaleString('ru-RU')} руб оформлен!`);
        try {
            await removeItem(item.id);
        } catch {
            // ignore
        }
    };

    return (
        <div className="cart-page">
            <TitlePage title="Ваша корзина" />

            {orderMessage && (
                <div className="cart-checkout-success">
                    {orderMessage}
                </div>
            )}

            {!isAuthenticated ? (
                <div className="cart-empty-container">
                    <h3 className="cart-empty-title">Войдите в аккаунт</h3>
                    <p className="cart-empty-desc">
                        Чтобы просматривать корзину и оформлять заказы с доставкой, пожалуйста, авторизуйтесь на сайте.
                    </p>
                    <button
                        type="button"
                        className="cart-empty-btn"
                        onClick={() => openAuth('login')}
                    >
                        Войти в аккаунт
                    </button>
                </div>
            ) : loading ? (
                <Loading message="Загружаем корзину..." />
            ) : items.length === 0 ? (
                <div className="cart-empty-container">
                    <h3 className="cart-empty-title">Ваша корзина пуста</h3>
                    <p className="cart-empty-desc">
                        В корзине пока нет товаров. Выберите подходящие инструменты и стройматериалы в каталоге магазина.
                    </p>
                    <Link to="/" className="cart-empty-btn">
                        Перейти к покупкам
                    </Link>
                </div>
            ) : (
                <div className="cart-layout">
                    <aside className="cart-sidebar">
                        <div className="cart-summary-card">
                            <div className="cart-summary-label">Всего выбрано товаров:</div>
                            <div className="cart-summary-count">{totalCount}</div>

                            <div className="cart-summary-label">На сумму:</div>
                            <div className="cart-summary-total">
                                {totalAmount.toLocaleString('ru-RU')} руб
                            </div>
                        </div>

                        <div className="cart-sidebar-actions">
                            <button
                                type="button"
                                className="cart-action-btn"
                                onClick={handleBuyAll}
                            >
                                Купить все
                            </button>
                            <button
                                type="button"
                                className="cart-action-btn"
                                onClick={clearAll}
                            >
                                Очистить корзину
                            </button>
                        </div>
                    </aside>

                    <section className="cart-grid">
                        {items.map((item) => (
                            <CartCard
                                key={item.id}
                                item={item}
                                onBuySingle={handleBuySingle}
                            />
                        ))}
                    </section>
                </div>
            )}
        </div>
    );
}
