<?php
if (!defined('ABSPATH')) {
    exit;
}

class ME_Badges {
    public static function init() {
        add_action('woocommerce_before_shop_loop_item_title', [__CLASS__, 'render_loop_badges'], 15);
        add_action('woocommerce_after_shop_loop_item_title', [__CLASS__, 'render_stock_and_delivery'], 12);
        add_filter('woocommerce_get_price_html', [__CLASS__, 'append_unit_to_price'], 10, 2);
    }

    /**
     * Бейджи на превью товара в каталоге
     */
    public static function render_loop_badges() {
        global $product;
        if (!$product) {
            return;
        }

        $stock = $product->get_stock_quantity();
        $is_featured = $product->is_featured();

        echo '<div class="me-product-badges">';
        if ($stock !== null && $stock > 50) {
            echo '<span class="me-badge me-badge-hot">🔥 Хит склада</span>';
        }
        if ($product->get_price() >= 10000) {
            echo '<span class="me-badge me-badge-pro">⭐ Проф-серия</span>';
        }
        echo '<span class="me-badge me-badge-delivery">🚚 Доставка завтра</span>';
        echo '</div>';
    }

    /**
     * Статус наличия и доставки
     */
    public static function render_stock_and_delivery() {
        global $product;
        if (!$product) {
            return;
        }

        $stock = $product->get_stock_quantity();
        echo '<div class="me-product-submeta">';
        if ($stock !== null) {
            echo '<span class="me-stock-count">В наличии: <strong>' . intval($stock) . '</strong></span>';
        } else {
            echo '<span class="me-stock-count">В наличии</span>';
        }
        echo '</div>';
    }

    /**
     * Добавление единиц измерения к цене
     */
    public static function append_unit_to_price($price_html, $product) {
        if (is_admin() && !defined('DOING_AJAX')) {
            return $price_html;
        }

        // Пытаемся получить кастомное свойство "Единица" или определяем по категории
        $sku = $product->get_sku();
        $unit = 'шт.';

        if (strpos($sku, 'CEM') !== false || strpos($sku, 'VET') !== false) {
            $unit = 'уп.';
        } elseif (strpos($sku, 'FLZ') !== false) {
            $unit = 'рул.';
        } elseif (strpos($sku, 'REC') !== false) {
            $unit = 'м.';
        }

        return $price_html . ' <span class="me-price-unit">/ ' . esc_html($unit) . '</span>';
    }
}
