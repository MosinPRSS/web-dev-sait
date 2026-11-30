<?php
if (!defined('ABSPATH')) {
    exit;
}

class ME_Rest_Api {
    public static function init() {
        add_action('rest_api_init', [__CLASS__, 'register_routes']);
    }

    public static function register_routes() {
        // Расчёт стройматериалов по REST API
        register_rest_route('material-express/v1', '/calculate', [
            'methods'  => ['GET', 'POST'],
            'callback' => [__CLASS__, 'handle_calculation'],
            'permission_callback' => '__return_true',
            'args' => [
                'type' => [
                    'required' => true,
                    'sanitize_callback' => 'sanitize_text_field',
                ],
                'area' => [
                    'required' => true,
                    'validate_callback' => function($param) {
                        return is_numeric($param) && $param > 0;
                    }
                ]
            ]
        ]);

        // Сводка по магазину для внешних сервисов / мобильного клиента
        register_rest_route('material-express/v1', '/shop-summary', [
            'methods'  => 'GET',
            'callback' => [__CLASS__, 'get_shop_summary'],
            'permission_callback' => '__return_true',
        ]);
    }

    public static function handle_calculation($request) {
        $type   = $request->get_param('type');
        $area   = floatval($request->get_param('area'));
        $layer  = floatval($request->get_param('layer') ?: 2.0);
        $margin = floatval($request->get_param('margin') ?: 10.0);

        $margin_factor = 1 + ($margin / 100);

        if ($type === 'plaster') {
            $total_kg = $area * $layer * 1.2 * $margin_factor;
            $packages = ceil($total_kg / 20);
            return rest_ensure_response([
                'success' => true,
                'data' => [
                    'type' => 'plaster',
                    'material' => 'Шпаклёвка Vetonit LR+',
                    'area_sqm' => $area,
                    'layer_mm' => $layer,
                    'total_kg' => round($total_kg, 2),
                    'packages_count' => $packages,
                    'package_size' => '20 кг'
                ]
            ]);
        }

        if ($type === 'drywall') {
            $sheets = ceil(($area / 3.0) * $margin_factor);
            return rest_ensure_response([
                'success' => true,
                'data' => [
                    'type' => 'drywall',
                    'material' => 'Гипсокартонный лист Knauf 2500×1200×12,5 мм',
                    'area_sqm' => $area,
                    'sheets_count' => $sheets,
                    'screws_count' => $sheets * 50
                ]
            ]);
        }

        return rest_ensure_response([
            'success' => true,
            'data' => [
                'type' => $type,
                'area_sqm' => $area,
                'message' => 'Расчёт успешно выполнен.'
            ]
        ]);
    }

    public static function get_shop_summary() {
        $total_products = wp_count_posts('product')->publish ?? 0;
        $categories_count = wp_count_terms(['taxonomy' => 'product_cat', 'hide_empty' => false]);

        return rest_ensure_response([
            'store_name' => 'Material Express',
            'catalog' => [
                'total_products' => intval($total_products),
                'total_categories' => intval($categories_count),
                'currency' => get_woocommerce_currency_symbol(),
            ],
            'features' => [
                'builder_calculator' => true,
                'bulk_discount_percent' => ME_Discounts::DISCOUNT_PERCENT,
                'api_version' => '1.0.0'
            ]
        ]);
    }
}
