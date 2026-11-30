<?php
if (!defined('ABSPATH')) {
    exit;
}

class ME_Auth_Flow {
    public static function init() {
        // Гарантированное отключение режима "Coming Soon" для обычных пользователей
        add_filter('woocommerce_is_coming_soon', '__return_false', 999);
        add_filter('woocommerce_coming_soon_exclude', '__return_true', 999);

        // Умная переадресация при входе
        add_filter('login_redirect', [__CLASS__, 'handle_login_redirect'], 10, 3);
        add_filter('woocommerce_login_redirect', [__CLASS__, 'handle_wc_login_redirect'], 10, 2);
        add_filter('logout_redirect', [__CLASS__, 'handle_logout_redirect'], 10, 3);

        // Ограничение доступа в панель /wp-admin для обычных покупателей
        add_action('admin_init', [__CLASS__, 'restrict_admin_access']);

        // Отключение технической панели WordPress toolbar для покупателей
        add_action('after_setup_theme', [__CLASS__, 'hide_admin_bar_for_customers']);

        // Добавление интерактивных блоков в личный кабинет WooCommerce
        add_action('woocommerce_account_dashboard', [__CLASS__, 'render_account_dashboard_shortcuts'], 5);

        // Динамические пункты авторизации в главном меню сайта
        add_filter('wp_nav_menu_items', [__CLASS__, 'add_auth_links_to_menu'], 20, 2);

        // Добавление кнопки перехода в магазин на страницу авторизации wp-login.php
        add_action('login_footer', [__CLASS__, 'render_back_to_shop_login_link']);
    }

    /**
     * Переадресация после авторизации через стандартную форму WordPress
     */
    public static function handle_login_redirect($redirect_to, $requested_redirect_to, $user) {
        if ($user instanceof WP_User) {
            // Если администратор или менеджер магазина
            if (user_can($user, 'manage_woocommerce') || user_can($user, 'administrator')) {
                // Если был конкретный запрос на переход - сохраняем его, иначе в админку или магазин
                return !empty($requested_redirect_to) && $requested_redirect_to !== admin_url() ? $requested_redirect_to : admin_url();
            }

            // Для обычных покупателей - переход прямо в каталог магазина
            return home_url('/');
        }
        return $redirect_to;
    }

    /**
     * Переадресация после авторизации в форме WooCommerce (/my-account/)
     */
    public static function handle_wc_login_redirect($redirect, $user) {
        if ($user instanceof WP_User) {
            if (user_can($user, 'manage_woocommerce') || user_can($user, 'administrator')) {
                return $redirect ?: home_url('/');
            }
            // Обычного покупателя перенаправляем на витрину товаров
            return home_url('/');
        }
        return $redirect;
    }

    /**
     * Переадресация после выхода из профиля
     */
    public static function handle_logout_redirect($redirect_to, $requested_redirect_to, $user) {
        return home_url('/');
    }

    /**
     * Защита /wp-admin от случайного перехода обычных пользователей
     */
    public static function restrict_admin_access() {
        if (wp_doing_ajax()) {
            return;
        }

        if (is_user_logged_in() && !current_user_can('edit_posts')) {
            wp_safe_redirect(wc_get_page_permalink('myaccount') ?: home_url('/'));
            exit;
        }
    }

    /**
     * Скрытие серой системной плашки WordPress вверху страницы для клиентов
     */
    public static function hide_admin_bar_for_customers() {
        if (is_user_logged_in() && !current_user_can('edit_posts')) {
            show_admin_bar(false);
        }
    }

    /**
     * Быстрые переходы на витрину и к смете в личном кабинете (/my-account/)
     */
    public static function render_account_dashboard_shortcuts() {
        $current_user = wp_get_current_user();
        $name = $current_user->display_name ?: $current_user->user_login;
        $shop_url = home_url('/');
        $calc_url = home_url('/kalkulyator-stroymaterialov/');

        ?>
        <div class="me-account-welcome-box">
            <div class="me-account-header">
                <h3>Здравствуйте, <?php echo esc_html($name); ?>! 👋</h3>
                <p>Добро пожаловать в личный кабинет «Material Express». Вы можете сразу перейти к выбору товаров или рассчитать смету строительных материалов:</p>
            </div>
            <div class="me-account-actions">
                <a href="<?php echo esc_url($shop_url); ?>" class="me-btn me-btn-primary me-btn-large">
                    🛒 Перейти в каталог стройматериалов
                </a>
                <a href="<?php echo esc_url($calc_url); ?>" class="me-btn me-btn-accent me-btn-large">
                    📐 Онлайн-калькулятор расхода
                </a>
            </div>
        </div>
        <?php
    }

    /**
     * Добавление пунктов "Вход / Профиль / Выход" в навигационное меню
     */
    public static function add_auth_links_to_menu($items, $args) {
        $myaccount_url = wc_get_page_permalink('myaccount') ?: home_url('/my-account/');

        if (is_user_logged_in()) {
            $user = wp_get_current_user();
            $name = esc_html($user->first_name ?: $user->display_name);
            $logout_url = wp_logout_url(home_url('/'));

            $items .= '<li class="menu-item menu-item-user">';
            $items .= '<a href="' . esc_url($myaccount_url) . '">👤 Профиль (' . $name . ')</a>';
            $items .= '</li>';
            $items .= '<li class="menu-item menu-item-logout">';
            $items .= '<a href="' . esc_url($logout_url) . '">🚪 Выйти</a>';
            $items .= '</li>';
        } else {
            $items .= '<li class="menu-item menu-item-login">';
            $items .= '<a href="' . esc_url($myaccount_url) . '">👤 Вход / Регистрация</a>';
            $items .= '</li>';
        }

        return $items;
    }

    /**
     * Ссылка "Вернуться на витрину магазина" на странице wp-login.php
     */
    public static function render_back_to_shop_login_link() {
        echo '<p id="backtoblog" style="text-align:center; margin-top:20px;">';
        echo '<a href="' . esc_url(home_url('/')) . '" style="font-weight:600; text-decoration:none; color:#f97316;">← Вернуться в магазин Material Express</a>';
        echo '</p>';
    }
}
