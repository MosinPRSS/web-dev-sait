<?php
/**
 * Plugin Name: Material Express Builder Helper & Core
 * Plugin URI:  https://github.com/MosinPRSS/web
 * Description: Модуль расширения функционала интернет-магазина строительных материалов «Material Express». Включает интерактивный строительный калькулятор сметы, оптовые скидки от объема заказа, бейджи каталога, оптимизацию сценариев авторизации и REST API.
 * Version:     1.1.0
 * Author:      Material Express Team
 * Text Domain: material-express
 */

if (!defined('ABSPATH')) {
    exit; // Прямой доступ запрещен
}

define('ME_BUILDER_PLUGIN_DIR', plugin_dir_path(__FILE__));
define('ME_BUILDER_PLUGIN_URL', plugin_dir_url(__FILE__));

// Подключение модулей
require_once ME_BUILDER_PLUGIN_DIR . 'includes/class-calculator.php';
require_once ME_BUILDER_PLUGIN_DIR . 'includes/class-discounts.php';
require_once ME_BUILDER_PLUGIN_DIR . 'includes/class-badges.php';
require_once ME_BUILDER_PLUGIN_DIR . 'includes/class-api.php';
require_once ME_BUILDER_PLUGIN_DIR . 'includes/class-auth-flow.php';
require_once ME_BUILDER_PLUGIN_DIR . 'includes/class-quick-order.php';
require_once ME_BUILDER_PLUGIN_DIR . 'includes/class-ui-enhancements.php';

final class MaterialExpressCore {
    private static $instance = null;

    public static function get_instance() {
        if (null === self::$instance) {
            self::$instance = new self();
        }
        return self::$instance;
    }

    private function __construct() {
        add_action('wp_enqueue_scripts', [$this, 'enqueue_assets']);
        add_action('init', [$this, 'init_modules']);
    }

    public function init_modules() {
        ME_Auth_Flow::init();
        ME_Calculator::init();
        ME_Discounts::init();
        ME_Badges::init();
        ME_Rest_Api::init();
        ME_Quick_Order::init();
        ME_UI_Enhancements::init();
    }

    public function enqueue_assets() {
        wp_enqueue_style(
            'me-builder-css',
            ME_BUILDER_PLUGIN_URL . 'assets/css/calculator.css',
            [],
            '1.0.0'
        );

        wp_enqueue_script(
            'me-builder-js',
            ME_BUILDER_PLUGIN_URL . 'assets/js/calculator.js',
            ['jquery'],
            '1.0.0',
            true
        );

        wp_localize_script('me-builder-js', 'MaterialExpressData', [
            'ajax_url' => admin_url('admin-ajax.php'),
            'rest_url' => esc_url_raw(rest_url('material-express/v1/')),
            'nonce'    => wp_create_nonce('me_builder_nonce')
        ]);
    }
}

add_action('plugins_loaded', function() {
    MaterialExpressCore::get_instance();
});
