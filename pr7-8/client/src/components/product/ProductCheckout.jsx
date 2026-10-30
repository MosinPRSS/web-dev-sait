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

                <div className="cart-button-section" onClick={handleAddToCart} style={{ cursor: disabled ? 'not-allowed' : 'pointer' }}>
                    <button
                        className="checkout-cart-button"
                        type="button"
                        disabled={disabled || loading}
                    >
                        {loading ? 'Добавляем...' : added ? 'Добавлено в корзину ✓' : 'В корзину'}
                    </button>
                </div>

                <div className="delivery-text-section">
                    <span className="delivery-text">{product.deliveryInfo || 'Доставка завтра'}</span>
                </div>
            </div>
        </div>
    );
}
