import { useState } from 'react';
import '../../styles/product/ProductCheckout.css';
import { formatPrice } from '../../api/catalog';
import { useCart } from '../../context/CartContext';

export default function ProductCheckout({ product }) {
    const { addItem } = useCart();
    const [quantity, setQuantity] = useState(1);
    const [added, setAdded] = useState(false);
    const [loading, setLoading] = useState(false);

    const disabled = !product || !product.inStock;

    const handleAddToCart = async () => {
        if (!product || disabled || loading) return;
        setLoading(true);
        try {
            const ok = await addItem(product.id, quantity);
            if (ok) {
                setAdded(true);
                setTimeout(() => setAdded(false), 2000);
            }
        } catch (err) {
            alert(err.message || 'Не удалось добавить товар в корзину');
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="checkout-section">
            <div className="checkout-inner">
                <div className="stock-text-section">
                    <span className="stock-text">
                        {disabled
                            ? 'Нет в наличии'
                            : `В наличии: ${product.stock} ${product.unit}`}
                    </span>
                </div>

                <div className="filter-section">
                    <div className="filter-text-section">
                        <span className="filter-text">Количество</span>
                    </div>
                    <div className="filter-buttons">
                        <button
                            type="button"
                            className="filter-button"
                            onClick={() => setQuantity((q) => Math.max(1, q - 1))}
                            disabled={disabled}
                        >
                            −
                        </button>
                        <span className="filter-button quantity-value">{quantity}</span>
                        <button
                            type="button"
                            className="filter-button"
                            onClick={() => setQuantity((q) => (product?.stock ? Math.min(product.stock, q + 1) : q + 1))}
                            disabled={disabled}
                        >
                            +
                        </button>
                    </div>
                </div>

                <div className="price-section">
                    <span className="price-text">{formatPrice(product.price, product.unit)}</span>
                    {quantity > 1 && (
                        <span className="total-price-text">
                            Итого: {formatPrice(product.price * quantity, product.unit)}
                        </span>
                    )}
                </div>

                <div className="cart-button-section">
                    <button
                        className="checkout-cart-button"
                        type="button"
                        onClick={handleAddToCart}
                        disabled={disabled || loading}
                    >
                        {loading ? 'Добавляем...' : added ? 'Добавлено в корзину ✓' : 'В корзину'}
                    </button>
                </div>

                <div className="delivery-text-section">
                    <svg
                        className="delivery-icon"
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
                    <span className="delivery-text">{product.deliveryInfo || 'Доставка завтра'}</span>
                </div>
            </div>
        </div>
    );
}
