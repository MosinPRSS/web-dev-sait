<?php
if (!defined('ABSPATH')) {
    exit;
}

class ME_Calculator {
    public static function init() {
        add_shortcode('material_calculator', [__CLASS__, 'render_calculator_shortcode']);
        add_filter('woocommerce_product_tabs', [__CLASS__, 'add_product_calculator_tab']);
        add_action('wp_ajax_me_calculate_materials', [__CLASS__, 'ajax_calculate']);
        add_action('wp_ajax_nopriv_me_calculate_materials', [__CLASS__, 'ajax_calculate']);
        add_action('wp_ajax_me_add_calculated_to_cart', [__CLASS__, 'ajax_add_to_cart']);
        add_action('wp_ajax_nopriv_me_add_calculated_to_cart', [__CLASS__, 'ajax_add_to_cart']);
    }

    /**
     * Добавление вкладки "Калькулятор расхода" в карточку товара WooCommerce
     */
    public static function add_product_calculator_tab($tabs) {
        global $product;
        if (!$product) {
            return $tabs;
        }

        // Проверяем категории товара (стройматериалы, отделочные материалы)
        $categories = wp_get_post_terms($product->get_id(), 'product_cat', ['fields' => 'slugs']);
        $applicable_cats = ['stroymaterialy', 'otdelochnye-materialy'];

        if (array_intersect($applicable_cats, $categories) || empty($categories)) {
            $tabs['material_calculator_tab'] = [
                'title'    => '📐 Калькулятор расхода',
                'priority' => 25,
                'callback' => [__CLASS__, 'render_tab_content']
            ];
        }

        return $tabs;
    }

    public static function render_tab_content() {
        global $product;
        echo '<div class="me-product-tab-calc">';
        echo '<h3>Инженерный расчёт расхода для ' . esc_html($product->get_name()) . '</h3>';
        echo self::render_calculator_shortcode([
            'default_product_id' => $product->get_id(),
            'default_sku' => $product->get_sku()
        ]);
        echo '</div>';
    }

    /**
     * Рендеринг интерфейса калькулятора (шорткод [material_calculator])
     */
    public static function render_calculator_shortcode($atts = []) {
        $atts = shortcode_atts([
            'title' => 'Строительный калькулятор расхода материалов',
            'default_product_id' => 0,
            'default_sku' => ''
        ], $atts, 'material_calculator');

        $selected_type = 'plaster';
        if (!empty($atts['default_product_id']) && function_exists('wc_get_product')) {
            $p = wc_get_product($atts['default_product_id']);
            if ($p) {
                $slug = $p->get_slug();
                if (strpos($slug, 'cement') !== false) {
                    $selected_type = 'cement';
                } elseif (strpos($slug, 'gipsokarton') !== false) {
                    $selected_type = 'drywall';
                } elseif (strpos($slug, 'kraska') !== false) {
                    $selected_type = 'paint';
                } elseif (strpos($slug, 'shpaklevka') !== false) {
                    $selected_type = 'plaster';
                }
            }
        }

        ob_start();
        ?>
        <div class="me-calc-container" id="me-builder-calculator" data-product-id="<?php echo esc_attr($atts['default_product_id']); ?>">
            <div class="me-calc-header">
                <div class="me-calc-icon">🏗️</div>
                <div>
                    <h3 class="me-calc-title"><?php echo esc_html($atts['title']); ?></h3>
                    <p class="me-calc-subtitle">Точный расчёт нужного объёма материалов и добавление в смету</p>
                </div>
            </div>

            <div class="me-calc-body">
                <div class="me-calc-group">
                    <label for="me-calc-type"><strong>Тип строительных работ:</strong></label>
                    <select id="me-calc-type" class="me-calc-select">
                        <option value="plaster" <?php selected($selected_type, 'plaster'); ?>>Шпаклёвка / Штукатурка стен (Vetonit LR+ / Rotband)</option>
                        <option value="drywall" <?php selected($selected_type, 'drywall'); ?>>Монтаж перегородок из гипсокартона (Knauf ГКЛ)</option>
                        <option value="paint" <?php selected($selected_type, 'paint'); ?>>Покраска стен и потолков (Dulux EasyCare)</option>
                        <option value="cement" <?php selected($selected_type, 'cement'); ?>>Стяжка пола и кладочный раствор (Цемент М500)</option>
                    </select>
                </div>

                <div class="me-calc-grid">
                    <div class="me-calc-field">
                        <label for="me-calc-area">Площадь работ ($S$), м²:</label>
                        <input type="number" id="me-calc-area" class="me-calc-input" value="25" min="1" max="10000" step="0.5">
                    </div>

                    <div class="me-calc-field" id="me-field-layer">
                        <label for="me-calc-layer">Толщина слоя ($h$), мм:</label>
                        <input type="number" id="me-calc-layer" class="me-calc-input" value="2" min="0.5" max="100" step="0.5">
                    </div>

                    <div class="me-calc-field" id="me-field-layers-count" style="display: none;">
                        <label for="me-calc-layers-count">Количество слоёв:</label>
                        <select id="me-calc-layers-count" class="me-calc-select">
                            <option value="1">1 слой</option>
                            <option value="2" selected>2 слоя (рекомендуется)</option>
                            <option value="3">3 слоя</option>
                        </select>
                    </div>

                    <div class="me-calc-field">
                        <label for="me-calc-margin">Запас на подрезку и потери:</label>
                        <select id="me-calc-margin" class="me-calc-select">
                            <option value="5">5% (минимальный)</option>
                            <option value="10" selected>10% (стандарт мастера)</option>
                            <option value="15">15% (сложная геометрия)</option>
                        </select>
                    </div>
                </div>

                <div class="me-calc-actions">
                    <button type="button" id="me-calc-submit-btn" class="me-btn me-btn-primary">
                        Рассчитать материалы
                    </button>
                </div>

                <!-- Блок результата расчета -->
                <div id="me-calc-result" class="me-calc-result" style="display: none;">
                    <h4>📋 Ведомость материалов для сметы:</h4>
                    <div id="me-result-details" class="me-result-details"></div>

                    <div class="me-result-cart-action">
                        <button type="button" id="me-add-to-cart-calc-btn" class="me-btn me-btn-accent">
                            🛒 Добавить рассчитанные товары в корзину
                        </button>
                        <span id="me-cart-status" class="me-cart-status"></span>
                    </div>
                </div>
            </div>
        </div>
        <?php
        return ob_get_clean();
    }

    /**
     * AJAX-обработчик расчета расхода стройматериалов
     */
    public static function ajax_calculate() {
        check_ajax_referer('me_builder_nonce', 'nonce');

        $type   = sanitize_text_field($_POST['type'] ?? 'plaster');
        $area   = floatval($_POST['area'] ?? 20);
        $layer  = floatval($_POST['layer'] ?? 2);
        $layers = intval($_POST['layers'] ?? 2);
        $margin = floatval($_POST['margin'] ?? 10);

        if ($area <= 0) {
            wp_send_json_error(['message' => 'Укажите положительную площадь работ.']);
        }

        $margin_factor = 1 + ($margin / 100);
        $result = [];

        switch ($type) {
            case 'plaster':
                // Шпаклевка Vetonit: норма расхода 1.2 кг/м² на 1 мм толщины
                $rate_per_mm = 1.2;
                $total_kg = $area * $layer * $rate_per_mm * $margin_factor;
                $package_kg = 20; // 1 мешок = 20 кг
                $packages = ceil($total_kg / $package_kg);

                // Ищем товар Шпаклёвка в WooCommerce
                $product = self::find_product_by_slug('shpaklevka-vetonit-lr-20kg');
                $price_each = $product ? floatval($product->get_price()) : 899;

                $result = [
                    'material_name' => 'Шпаклёвка финишная Vetonit LR+, 20 кг',
                    'formula' => "S ({$area} м²) × h ({$layer} мм) × 1.2 кг/м² + {$margin}% запас",
                    'total_kg' => round($total_kg, 1),
                    'packages' => $packages,
                    'package_unit' => 'мешков по 20 кг',
                    'product_id' => $product ? $product->get_id() : 0,
                    'price_each' => $price_each,
                    'total_price' => $packages * $price_each,
                    'tips' => 'Для наилучшего сцепления загрунтуйте основание перед шпаклеванием.'
                ];
                break;

            case 'drywall':
                // Лист Knauf 2500x1200 мм = 3.0 м²
                $sheet_area = 3.0;
                $sheets = ceil(($area / $sheet_area) * $margin_factor);
                $screws_count = $sheets * 50; // ~50 саморезов на лист
                $profile_meters = round($area * 2.2 * $margin_factor, 1);

                $product = self::find_product_by_slug('gipsokarton-knauf-2500x1200');
                $price_each = $product ? floatval($product->get_price()) : 559;

                $result = [
                    'material_name' => 'Гипсокартонный лист Knauf 2500×1200×12,5 мм',
                    'formula' => "S ({$area} м²) / 3.0 м² (площадь листа) + {$margin}% на подрезку",
                    'total_kg' => $sheets * 9.5,
                    'packages' => $sheets,
                    'package_unit' => 'листов (ГКЛ)',
                    'extra_items' => [
                        'Профиль направляющий/стоечный' => "{$profile_meters} пог. м",
                        'Саморезы TN 25 по металлу' => "≈ {$screws_count} шт."
                    ],
                    'product_id' => $product ? $product->get_id() : 0,
                    'price_each' => $price_each,
                    'total_price' => $sheets * $price_each,
                    'tips' => 'Рекомендуемый шаг стоечных профилей каркаса — 600 мм.'
                ];
                break;

            case 'paint':
                // Краска Dulux: укрывистость ~ 12 м²/л на один слой
                $coverage_per_liter = 12.0;
                $total_liters = ($area * $layers / $coverage_per_liter) * $margin_factor;
                $can_liters = 10; // банка 10 л
                $cans = ceil($total_liters / $can_liters);

                $product = self::find_product_by_slug('kraska-dulux-easycare-10l');
                $price_each = $product ? floatval($product->get_price()) : 3499;

                $result = [
                    'material_name' => 'Краска интерьерная Dulux EasyCare 10 л',
                    'formula' => "S ({$area} м²) × {$layers} слоя / 12 м²/л + {$margin}% запас",
                    'total_kg' => round($total_liters * 1.35, 1),
                    'total_liters' => round($total_liters, 1),
                    'packages' => $cans,
                    'package_unit' => 'банок по 10 л',
                    'product_id' => $product ? $product->get_id() : 0,
                    'price_each' => $price_each,
                    'total_price' => $cans * $price_each,
                    'tips' => 'Перед нанесением второго слоя выдержите межслойную сушку 2 часа.'
                ];
                break;

            case 'cement':
                // Стяжка пола: цемент М500 в пропорции 1:3 с песком, слой h мм
                // 1 м³ раствора = ~450 кг цемента
                $volume_m3 = $area * ($layer / 1000);
                $cement_kg = $volume_m3 * 450 * $margin_factor;
                $package_kg = 50; // мешок 50 кг
                $packages = ceil($cement_kg / $package_kg);

                $product = self::find_product_by_slug('cement-m500-50kg');
                $price_each = $product ? floatval($product->get_price()) : 349;

                $result = [
                    'material_name' => 'Цемент ЦЕМ II 42,5Н М500, 50 кг',
                    'formula' => "V ({$volume_m3} м³) × 450 кг/м³ вяжущего + {$margin}% запас",
                    'total_kg' => round($cement_kg, 1),
                    'packages' => $packages,
                    'package_unit' => 'мешков по 50 кг',
                    'product_id' => $product ? $product->get_id() : 0,
                    'price_each' => $price_each,
                    'total_price' => $packages * $price_each,
                    'tips' => 'Укрывайте свежую стяжку пленкой в первые 3 дня для набора марочной прочности.'
                ];
                break;
        }

        if (!empty($result) && isset($result['total_kg'])) {
            $weight = floatval($result['total_kg']);
            if ($weight <= 500) {
                $result['vehicle'] = [
                    'name'     => 'Легковой фургон / прицеп (до 500 кг)',
                    'icon'     => '🚗',
                    'capacity' => 'до 500 кг',
                    'desc'     => 'Идеально для компактного ремонта и негабаритных грузов.'
                ];
            } elseif ($weight <= 1500) {
                $result['vehicle'] = [
                    'name'     => 'ГАЗель Next / Соболь (до 1.5 т)',
                    'icon'     => '🚚',
                    'capacity' => 'до 1.5 тонн',
                    'desc'     => 'Оптимально для доставки смесей, профилей и краски в городской черте.'
                ];
            } elseif ($weight <= 5000) {
                $result['vehicle'] = [
                    'name'     => 'Валдай с гидробортом / Манипулятор (до 5 т)',
                    'icon'     => '🚛',
                    'capacity' => 'до 5.0 тонн',
                    'desc'     => 'Подходит для тяжелых поставок (цемент на поддонах, кирпич). Разгрузка манипулятором.'
                ];
            } else {
                $result['vehicle'] = [
                    'name'     => 'Еврофура 20 т / Длинномер',
                    'icon'     => '🚛',
                    'capacity' => 'до 20 тонн',
                    'desc'     => 'Крупнооптовая прямая поставка на строительный объект.'
                ];
            }
        }

        wp_send_json_success($result);
    }

    /**
     * AJAX-добавление рассчитанного количества товара в корзину WooCommerce
     */
    public static function ajax_add_to_cart() {
        check_ajax_referer('me_builder_nonce', 'nonce');

        $product_id = intval($_POST['product_id'] ?? 0);
        $quantity   = intval($_POST['quantity'] ?? 1);

        if (!$product_id || $quantity <= 0) {
            wp_send_json_error(['message' => 'Некорректный идентификатор товара или количество.']);
        }

        if (function_exists('WC') && WC()->cart) {
            $cart_item_key = WC()->cart->add_to_cart($product_id, $quantity);
            if ($cart_item_key) {
                wp_send_json_success([
                    'message' => "Успешно добавлено в корзину ({$quantity} шт.)!",
                    'cart_url' => wc_get_cart_url(),
                    'cart_count' => WC()->cart->get_cart_contents_count()
                ]);
            } else {
                wp_send_json_error(['message' => 'Не удалось добавить товар в корзину (нет на складе).']);
            }
        } else {
            wp_send_json_error(['message' => 'Модуль WooCommerce не активен.']);
        }
    }

    private static function find_product_by_slug($slug) {
        if (!function_exists('wc_get_product')) {
            return null;
        }
        $posts = get_posts([
            'name'        => $slug,
            'post_type'   => 'product',
            'post_status' => 'publish',
            'numberposts' => 1
        ]);
        if (!empty($posts)) {
            return wc_get_product($posts[0]->ID);
        }
        return null;
    }
}
