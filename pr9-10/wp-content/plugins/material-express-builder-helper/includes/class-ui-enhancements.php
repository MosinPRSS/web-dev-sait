<?php
if (!defined('ABSPATH')) {
    exit;
}

/**
 * Класс визуальных улучшений витрины Material Express (Storefront & WooCommerce)
 */
class ME_UI_Enhancements {

    public static function init() {
        // Верхняя контактная полоса
        add_action('storefront_before_header', [__CLASS__, 'render_top_header_bar'], 5);
        // Промо-баннер и преимущества на главной странице магазина
        add_action('woocommerce_before_shop_loop', [__CLASS__, 'render_shop_hero_banner'], 5);
        // Кастомный копирайт в подвале сайта
        add_filter('storefront_credit', [__CLASS__, 'custom_storefront_credit']);
    }

    /**
     * Верхняя информационная полоса над шапкой магазина
     */
    public static function render_top_header_bar() {
        ?>
        <div class="me-topbar">
            <div class="me-topbar-container">
                <div class="me-topbar-left">
                    <span class="me-topbar-item">
                        <span class="me-topbar-icon">🚚</span>
                        <strong>Экспресс-доставка за 2 часа</strong> по Москве и области
                    </span>
                    <span class="me-topbar-divider">•</span>
                    <span class="me-topbar-item">
                        <span class="me-topbar-icon">📍</span>
                        Склад-магазин: <strong>ул. Строителей, д. 12</strong>
                    </span>
                </div>
                <div class="me-topbar-right">
                    <span class="me-topbar-item">
                        <span class="me-topbar-icon">🕒</span>
                        Ежедневно: <strong>08:00 – 21:00</strong>
                    </span>
                    <span class="me-topbar-divider">•</span>
                    <a href="tel:+78005553535" class="me-topbar-phone">
                        <span class="me-topbar-icon">📞</span>
                        <strong>+7 (800) 555-35-35</strong>
                    </a>
                </div>
            </div>
        </div>
        <?php
    }

    /**
     * Презентационный баннер и УТП магазина перед сеткой товаров
     */
    public static function render_shop_hero_banner() {
        if (!is_shop() || is_paged() || is_search()) {
            return;
        }
        ?>
        <div class="me-hero-banner">
            <div class="me-hero-content">
                <div class="me-hero-badge">Прямые поставки от заводов-производителей</div>
                <h1 class="me-hero-title">Строительные и отделочные материалы Material Express</h1>
                <p class="me-hero-subtitle">
                    Комплексное снабжение строительных объектов, оптовые цены для мастеров и оперативная отгрузка со склада за 2 часа.
                </p>
                
                <div class="me-hero-features">
                    <div class="me-feature-card">
                        <div class="me-feature-icon">⚡</div>
                        <div class="me-feature-text">
                            <strong>Быстрая логистика</strong>
                            <span>Собственный автопарк от каблучка до 20-тонных фур с манипулятором</span>
                        </div>
                    </div>
                    <div class="me-feature-card">
                        <div class="me-feature-icon">💰</div>
                        <div class="me-feature-text">
                            <strong>Скидки от объема</strong>
                            <span>До 10% автоматической скидки при заказе от 20 000 ₽</span>
                        </div>
                    </div>
                    <div class="me-feature-card">
                        <div class="me-feature-icon">📐</div>
                        <div class="me-feature-text">
                            <strong>Инженерный калькулятор</strong>
                            <span>Точный расчет расхода смесей, ГКЛ и краски прямо в карточке товара</span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <?php
    }

    /**
     * Фирменный копирайт в футере темы Storefront
     */
    public static function custom_storefront_credit($credit) {
        ob_start();
        ?>
        <div class="me-footer-credits">
            <div class="me-footer-branding">
                <strong>Material Express &copy; 2026</strong> — Федеральная сеть оптово-розничных поставок строительных материалов.
            </div>
            <div class="me-footer-links">
                <span>Отдел продаж: <a href="tel:+78005553535">+7 (800) 555-35-35</a></span>
                <span>Электронная почта: <a href="mailto:order@material-express.ru">order@material-express.ru</a></span>
                <span>Все цены на сайте указаны с учетом НДС 20%. ГОСТ-сертификаты на всю продукцию.</span>
            </div>
        </div>
        <?php
        return ob_get_clean();
    }
}
