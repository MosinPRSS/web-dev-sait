<?php
if (!defined('ABSPATH')) {
    exit;
}

/**
 * Класс реализации быстрого заказа «Купить в 1 клик»
 */
class ME_Quick_Order {

    public static function init() {
        // Кнопка в карточке товара
        add_action('woocommerce_after_add_to_cart_button', [__CLASS__, 'render_quick_order_button'], 15);
        // Кнопка в каталоге
        add_action('woocommerce_after_shop_loop_item', [__CLASS__, 'render_loop_quick_order_button'], 11);
        // Модальное окно в подвале сайта
        add_action('wp_footer', [__CLASS__, 'render_quick_order_modal']);
        // AJAX-обработчики
        add_action('wp_ajax_me_submit_quick_order', [__CLASS__, 'ajax_submit_quick_order']);
        add_action('wp_ajax_nopriv_me_submit_quick_order', [__CLASS__, 'ajax_submit_quick_order']);
    }

    /**
     * Кнопка "Купить в 1 клик" на странице товара
     */
    public static function render_quick_order_button() {
        global $product;
        if (!$product || !$product->is_purchasable() || !$product->is_in_stock()) {
            return;
        }

        $image_id = $product->get_image_id();
        $image_url = $image_id ? wp_get_attachment_image_url($image_id, 'thumbnail') : wc_placeholder_img_src();

        ?>
        <button type="button" 
                class="button me-quick-order-btn me-btn-quick" 
                data-product-id="<?php echo esc_attr($product->get_id()); ?>"
                data-product-name="<?php echo esc_attr($product->get_name()); ?>"
                data-product-price="<?php echo esc_attr($product->get_price()); ?>"
                data-product-image="<?php echo esc_url($image_url); ?>"
                data-source="single">
            ⚡ Купить в 1 клик
        </button>
        <?php
    }

    /**
     * Кнопка "В 1 клик" на карточке товара в каталоге
     */
    public static function render_loop_quick_order_button() {
        global $product;
        if (!$product || !$product->is_purchasable() || !$product->is_in_stock()) {
            return;
        }

        $image_id = $product->get_image_id();
        $image_url = $image_id ? wp_get_attachment_image_url($image_id, 'thumbnail') : wc_placeholder_img_src();

        ?>
        <div class="me-loop-quick-order-wrapper">
            <button type="button" 
                    class="button me-quick-order-btn me-loop-quick-btn" 
                    data-product-id="<?php echo esc_attr($product->get_id()); ?>"
                    data-product-name="<?php echo esc_attr($product->get_name()); ?>"
                    data-product-price="<?php echo esc_attr($product->get_price()); ?>"
                    data-product-image="<?php echo esc_url($image_url); ?>"
                    data-source="loop">
                ⚡ В 1 клик
            </button>
        </div>
        <?php
    }

    /**
     * HTML модального окна быстрого оформления заказа
     */
    public static function render_quick_order_modal() {
        ?>
        <div id="me-quick-modal" class="me-modal-overlay" style="display: none;">
            <div class="me-modal-dialog">
                <button type="button" class="me-modal-close" id="me-modal-close-btn" aria-label="Закрыть">&times;</button>
                
                <div class="me-modal-header">
                    <div class="me-modal-badge">Быстрое оформление</div>
                    <h3 class="me-modal-title">Купить в 1 клик</h3>
                    <p class="me-modal-desc">Оставьте номер телефона, и наш менеджер оперативно согласует доставку и сформирует счет.</p>
                </div>

                <div class="me-modal-product-summary">
                    <img id="me-modal-product-img" src="" alt="Товар" class="me-modal-img">
                    <div class="me-modal-product-info">
                        <div id="me-modal-product-title" class="me-modal-product-name"></div>
                        <div class="me-modal-product-price-row">
                            <span id="me-modal-product-price" class="me-modal-unit-price"></span>
                            <span class="me-modal-total-calc">Итого: <strong id="me-modal-total-sum">0 ₽</strong></span>
                        </div>
                        <div class="me-modal-qty-control">
                            <label for="me-modal-qty">Количество:</label>
                            <div class="me-qty-stepper">
                                <button type="button" class="me-qty-btn me-qty-minus">-</button>
                                <input type="number" id="me-modal-qty" class="me-modal-input-qty" value="1" min="1" max="999">
                                <button type="button" class="me-qty-btn me-qty-plus">+</button>
                            </div>
                        </div>
                    </div>
                </div>

                <form id="me-quick-order-form" class="me-modal-form">
                    <input type="hidden" id="me-modal-product-id" name="product_id" value="">
                    
                    <div class="me-form-group">
                        <label for="me-modal-name">Ваше имя <span class="required">*</span></label>
                        <input type="text" id="me-modal-name" name="name" class="me-modal-input" placeholder="Например, Алексей" required>
                    </div>

                    <div class="me-form-group">
                        <label for="me-modal-phone">Номер телефона <span class="required">*</span></label>
                        <input type="tel" id="me-modal-phone" name="phone" class="me-modal-input" placeholder="+7 (___) ___-__-__" required>
                    </div>

                    <div class="me-form-group">
                        <label for="me-modal-comment">Адрес доставки или комментарий</label>
                        <input type="text" id="me-modal-comment" name="comment" class="me-modal-input" placeholder="г. Москва, ул. Строителей / самовывоз со склада">
                    </div>

                    <div id="me-modal-alert" class="me-modal-alert" style="display: none;"></div>

                    <div class="me-modal-actions">
                        <button type="submit" id="me-modal-submit-btn" class="me-btn me-btn-primary me-btn-full">
                            Подтвердить заказ в 1 клик
                        </button>
                    </div>

                    <div class="me-modal-notice">
                        🔒 Нажимая кнопку, вы соглашаетесь на обработку персональных данных для согласования доставки.
                    </div>
                </form>

                <div id="me-modal-success" class="me-modal-success" style="display: none;">
                    <div class="me-success-icon">🎉</div>
                    <h4>Заказ успешно принят!</h4>
                    <p>Номер вашего заказа: <strong id="me-success-order-id" class="me-order-number">#0000</strong></p>
                    <p class="me-success-sub">Менеджер отдела продаж Material Express уже готовит комплектацию и свяжется с вами по телефону в течение 10 минут.</p>
                    <button type="button" class="me-btn me-btn-primary" id="me-success-close-btn">
                        Вернуться к покупкам
                    </button>
                </div>
            </div>
        </div>
        <?php
    }

    /**
     * AJAX-обработка быстрого заказа и создание WooCommerce Order
     */
    public static function ajax_submit_quick_order() {
        check_ajax_referer('me_builder_nonce', 'nonce');

        $product_id = intval($_POST['product_id'] ?? 0);
        $quantity   = max(1, intval($_POST['quantity'] ?? 1));
        $name       = sanitize_text_field($_POST['name'] ?? '');
        $phone      = sanitize_text_field($_POST['phone'] ?? '');
        $comment    = sanitize_text_field($_POST['comment'] ?? '');

        if (!$product_id) {
            wp_send_json_error(['message' => 'Не указан товар для заказа.']);
        }

        if (empty($name) || strlen($name) < 2) {
            wp_send_json_error(['message' => 'Пожалуйста, укажите ваше имя.']);
        }

        if (empty($phone) || strlen(preg_replace('/[^0-9]/', '', $phone)) < 6) {
            wp_send_json_error(['message' => 'Пожалуйста, укажите корректный контактный номер телефона.']);
        }

        $product = wc_get_product($product_id);
        if (!$product || !$product->is_purchasable()) {
            wp_send_json_error(['message' => 'Данный товар недоступен для покупки.']);
        }

        // Создаем WooCommerce заказ
        $order = wc_create_order();

        if (is_wp_error($order)) {
            wp_send_json_error(['message' => 'Не удалось создать заказ: ' . $order->get_error_message()]);
        }

        // Добавляем позицию
        $order->add_product($product, $quantity);

        // Указываем данные покупателя
        $current_user_id = get_current_user_id();
        if ($current_user_id > 0) {
            $order->set_customer_id($current_user_id);
        }

        $address = [
            'first_name' => $name,
            'last_name'  => '',
            'company'    => '',
            'email'      => '',
            'phone'      => $phone,
            'address_1'  => !empty($comment) ? $comment : 'Быстрый заказ (согласовать адрес по телефону)',
            'address_2'  => '',
            'city'       => 'Москва и область',
            'state'      => '',
            'postcode'   => '',
            'country'    => 'RU'
        ];

        $order->set_address($address, 'billing');
        $order->set_address($address, 'shipping');
        $order->set_payment_method('cod');
        $order->set_payment_method_title('Оплата при получении (наличные / карта курьеру)');

        if (!empty($comment)) {
            $order->set_customer_note('Комментарий покупателя: ' . $comment);
        }

        $order->calculate_totals();

        // Помечаем статус заказа
        $order->update_status('processing', sprintf(
            '⚡ Быстрый заказ в 1 клик. Покупатель: %s, Тел: %s. Ожидает обратного звонка оператора.',
            $name,
            $phone
        ));

        wp_send_json_success([
            'order_id'     => $order->get_id(),
            'order_number' => $order->get_order_number(),
            'total'        => wc_price($order->get_total()),
            'message'      => 'Заказ успешно зарегистрирован в системе!'
        ]);
    }
}
