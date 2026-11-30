<?php
if (!defined('ABSPATH')) {
    exit;
}

class ME_Discounts {
    const DISCOUNT_PERCENT = 7; // 7% скидка строителя
    const MIN_AMOUNT_FOR_DISCOUNT = 15000; // Минимальная сумма 15 000 руб
    const MIN_ITEMS_FOR_DISCOUNT = 10;     // Или от 10 единиц товаров

    public static function init() {
        add_action('woocommerce_cart_calculate_fees', [__CLASS__, 'apply_bulk_builder_discount']);
        add_action('woocommerce_before_cart', [__CLASS__, 'render_discount_notice']);
        add_action('woocommerce_before_checkout_form', [__CLASS__, 'render_discount_notice']);
    }

    /**
     * Хук WooCommerce: расчет и применение скидки за оптовый объём
     */
    public static function apply_bulk_builder_discount($cart) {
        if (is_admin() && !defined('DOING_AJAX')) {
            return;
        }

        if (did_action('woocommerce_cart_calculate_fees') >= 2) {
            return;
        }

        $cart_subtotal = $cart->get_subtotal();
        $cart_count    = $cart->get_cart_contents_count();

        // Проверяем условие оптовой скидки
        if ($cart_subtotal >= self::MIN_AMOUNT_FOR_DISCOUNT || $cart_count >= self::MIN_ITEMS_FOR_DISCOUNT) {
            $discount = ($cart_subtotal * self::DISCOUNT_PERCENT) / 100;
            // Отрицательная комиссия = скидка в WooCommerce
            $cart->add_fee(
                sprintf('🛠️ Оптовая скидка мастера (%d%%)', self::DISCOUNT_PERCENT),
                -$discount,
                false
            );
        }
    }

    /**
     * Информационный блок-мотиватор в корзине
     */
    public static function render_discount_notice() {
        if (!function_exists('WC') || !WC()->cart) {
            return;
        }

        $subtotal = WC()->cart->get_subtotal();
        $count = WC()->cart->get_cart_contents_count();

        echo '<div class="me-discount-banner">';
        if ($subtotal >= self::MIN_AMOUNT_FOR_DISCOUNT || $count >= self::MIN_ITEMS_FOR_DISCOUNT) {
            echo '<div class="me-discount-badge-active">🎉 <strong>Вам начислена Оптовая скидка строителя 7%!</strong> Спасибо за крупный заказ.</div>';
        } else {
            $diff = self::MIN_AMOUNT_FOR_DISCOUNT - $subtotal;
            $progress = min(100, round(($subtotal / self::MIN_AMOUNT_FOR_DISCOUNT) * 100));
            echo '<div class="me-discount-badge-pending">';
            echo '<span>🏗️ Добавьте стройматериалов ещё на <strong>' . number_format($diff, 0, '.', ' ') . ' ₽</strong> (или оформите от 10 шт.) и получите <strong>скидку строителя 7%</strong>!</span>';
            echo '<div class="me-progress-bar"><div class="me-progress-fill" style="width: ' . $progress . '%;"></div></div>';
            echo '</div>';
        }
        echo '</div>';
    }
}
