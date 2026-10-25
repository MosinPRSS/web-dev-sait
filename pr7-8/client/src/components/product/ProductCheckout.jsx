import { useState } from 'react';
import '../../styles/product/ProductCheckout.css';
import { formatPrice } from '../../api/catalog';

export default function ProductCheckout({ product }) {
    const [quantity, setQuantity] = useState(1);

    // кнопка «В корзину» требует JWT - пока неактивна (корзина подключается отдельно)
    const disabled = !product || !product.inStock;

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
                        >
                            −
                        </button>
                        <span className="filter-button quantity-value">{quantity}</span>
                        <button
                            type="button"
                            className="filter-button"
                            onClick={() => setQuantity((q) => (product?.stock ? Math.min(product.stock, q + 1) : q + 1))}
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
                    <button className="checkout-cart-button" type="button" disabled={disabled} title={disabled ? 'Для покупок нужен аккаунт' : undefined}>
                        В корзину
                    </button>
                </div>

                <div className="delivery-text-section">
                    <span className="delivery-text">{product.deliveryInfo || 'Доставка завтра'}</span>
                </div>
            </div>
        </div>
    );
}
