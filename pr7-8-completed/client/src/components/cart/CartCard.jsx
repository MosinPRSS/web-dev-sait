import { Link } from 'react-router';
import { formatPrice } from '../../api/catalog';
import { useCart } from '../../context/CartContext';

export default function CartCard({ item, onBuySingle }) {
    const { updateQuantity, removeItem } = useCart();
    const product = item.product;

    if (!product) return null;

    const handleIncrement = () => {
        updateQuantity(item.id, item.quantity + 1);
    };

    const handleDecrement = () => {
        if (item.quantity > 1) {
            updateQuantity(item.id, item.quantity - 1);
        } else {
            removeItem(item.id);
        }
    };

    return (
        <div className="cart-card">
            <button
                type="button"
                className="cart-card-remove-btn"
                title="Удалить из корзины"
                onClick={() => removeItem(item.id)}
            >
                ×
            </button>

            <div className="cart-card-inner">
                <Link to={`/product/${product.slug || product.id}`} className="cart-card-image-link">
                    <div className="cart-card-image-section">
                        {product.image ? (
                            <img
                                src={product.image}
                                alt={product.title}
                                className="cart-card-image"
                                loading="lazy"
                            />
                        ) : (
                            <span className="image-placeholder">Нет фото</span>
                        )}
                    </div>
                </Link>

                <Link to={`/product/${product.slug || product.id}`} className="cart-card-title">
                    {product.title}
                </Link>

                <div className="cart-card-price-row">
                    <span className="cart-card-price">
                        {formatPrice(product.price, product.unit)}
                    </span>
                </div>

                <div className="cart-card-qty-controls">
                    <button
                        type="button"
                        className="cart-card-qty-btn"
                        onClick={handleDecrement}
                        title="Уменьшить"
                    >
                        −
                    </button>
                    <span className="cart-card-qty-value">{item.quantity} шт.</span>
                    <button
                        type="button"
                        className="cart-card-qty-btn"
                        onClick={handleIncrement}
                        title="Увеличить"
                    >
                        +
                    </button>
                </div>

                <div className="cart-card-delivery">
                    <svg
                        width="16px"
                        height="16px"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="#000000"
                        strokeWidth="2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    >
                        <path d="M18.5 18C18.5 19.1046 17.6046 20 16.5 20C15.3954 20 14.5 19.1046 14.5 18M18.5 18H21.5M14.5 18H13.5M8.5 18C8.5 19.1046 7.60457 20 6.5 20C5.39543 20 4.5 19.1046 4.5 18M8.5 18H13.5M4.5 18C3.39543 18 2.5 17.1046 2.5 16V7.2C2.5 6.0799 2.5 5.51984 2.71799 5.09202C2.90973 4.71569 3.21569 4.40973 3.59202 4.21799C4.01984 4 4.5799 4 5.7 4H10.3C11.4201 4 11.9802 4 12.408 4.21799C12.7843 4.40973 13.0903 4.71569 13.282 5.09202C13.5 5.51984 13.5 6.0799 13.5 7.2V18M13.5 18V8H17.5L20.5 12M20.5 12V18M20.5 12H13.5" />
                    </svg>
                    <span>{product.deliveryInfo || 'Доставка завтра'}</span>
                </div>

                <button
                    type="button"
                    className="cart-card-buy-btn"
                    onClick={() => onBuySingle(item)}
                >
                    Купить сейчас
                </button>
            </div>
        </div>
    );
}
