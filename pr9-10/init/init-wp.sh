#!/bin/sh
set -e

wp() {
    /usr/local/bin/wp "$@" --allow-root
}

echo "[INIT] Waiting for database at ${WORDPRESS_DB_HOST:-db:3306}..."

# Ожидание готовности базы данных
max_retries=40
count=0
until wp db check --path=/var/www/html >/dev/null 2>&1 || [ $count -ge $max_retries ]; do
    echo "[INIT] Database not ready yet, waiting 2s... ($count/$max_retries)"
    sleep 2
    count=$((count+1))
done

if [ $count -ge $max_retries ]; then
    echo "[INIT] ERROR: Database connection timed out!"
    exit 1
fi

echo "[INIT] Database is connected!"

# Проверка, установлен ли WordPress
if ! wp core is-installed --path=/var/www/html 2>/dev/null; then
    echo "[INIT] WordPress not installed yet. Running wp core install..."
    wp core install \
        --path=/var/www/html \
        --url="http://localhost:${WP_PORT:-8080}" \
        --title="Material Express — Стройматериалы и инструмент" \
        --admin_user="admin" \
        --admin_password="${WP_ADMIN_PASSWORD:-admin_material_express_2026}" \
        --admin_email="admin@material-express.local" \
        --skip-email
    echo "[INIT] WordPress core installed successfully!"
else
    echo "[INIT] WordPress core is already installed."
fi

# Установка темы Storefront
echo "[INIT] Checking theme Storefront..."
if ! wp theme is-installed storefront --path=/var/www/html 2>/dev/null; then
    if [ -f /init/downloads/storefront.zip ]; then
        echo "[INIT] Installing Storefront theme from local zip..."
        wp theme install /init/downloads/storefront.zip --activate --path=/var/www/html
    else
        echo "[INIT] Downloading Storefront from WordPress.org..."
        wp theme install storefront --version=4.6.2 --activate --path=/var/www/html
    fi
else
    wp theme activate storefront --path=/var/www/html
fi

# Установка плагина WooCommerce
echo "[INIT] Checking WooCommerce plugin..."
if ! wp plugin is-installed woocommerce --path=/var/www/html 2>/dev/null; then
    if [ -f /init/downloads/woocommerce.zip ]; then
        echo "[INIT] Installing WooCommerce from local zip..."
        wp plugin install /init/downloads/woocommerce.zip --activate --path=/var/www/html
    else
        echo "[INIT] Downloading WooCommerce from WordPress.org..."
        wp plugin install woocommerce --version=11.3.0 --activate --path=/var/www/html
    fi
else
    wp plugin activate woocommerce --path=/var/www/html
fi

# Активация кастомного плагина Material Express Builder Helper
echo "[INIT] Activating Material Express Builder Helper plugin..."
wp plugin activate material-express-builder-helper --path=/var/www/html

# Установка русского языка (WordPress core, WooCommerce, Storefront)
echo "[INIT] Applying Russian localization..."
mkdir -p /var/www/html/wp-content/languages/plugins /var/www/html/wp-content/languages/themes
if [ -d /init/languages ]; then
    cp -R /init/languages/. /var/www/html/wp-content/languages/
fi
if [ ! -f /var/www/html/wp-content/languages/ru_RU.mo ]; then
    wp language core install ru_RU --path=/var/www/html
fi
if [ ! -f /var/www/html/wp-content/languages/plugins/woocommerce-ru_RU.mo ]; then
    wp language plugin install woocommerce ru_RU --path=/var/www/html
fi
if [ ! -f /var/www/html/wp-content/languages/themes/storefront-ru_RU.mo ]; then
    wp language theme install storefront ru_RU --path=/var/www/html
fi
wp site switch-language ru_RU --path=/var/www/html

# Базовые настройки WooCommerce
echo "[INIT] Configuring WooCommerce options..."
wp option update woocommerce_currency 'RUB' --path=/var/www/html
wp option update woocommerce_currency_pos 'right_space' --path=/var/www/html
wp option update woocommerce_price_thousand_sep ' ' --path=/var/www/html
wp option update woocommerce_price_decimal_sep ',' --path=/var/www/html
wp option update woocommerce_weight_unit 'kg' --path=/var/www/html
wp option update woocommerce_dimension_unit 'mm' --path=/var/www/html

# Гарантированное открытие витрины для всех пользователей (отключение Coming Soon)
wp option update woocommerce_coming_soon 'no' --path=/var/www/html
wp option update woocommerce_store_pages_only 'no' --path=/var/www/html

# Разрешение свободной регистрации и оформления заказов
wp option update users_can_register 1 --path=/var/www/html
wp option update woocommerce_enable_myaccount_registration 'yes' --path=/var/www/html
wp option update woocommerce_enable_guest_checkout 'yes' --path=/var/www/html
wp option update woocommerce_registration_generate_password 'no' --path=/var/www/html
wp option update woocommerce_registration_generate_username 'no' --path=/var/www/html

# Включение метода оплаты при получении (наличные/курьер) для легкого тестирования
wp option update woocommerce_cod_settings '{"enabled":"yes","title":"Оплата при получении курьеру"}' --format=json --path=/var/www/html || true

# Создание стандартных страниц WooCommerce (Shop, Cart, Checkout, My Account)
wp wc --user=admin tool run install_pages --path=/var/www/html 2>/dev/null || true

# Настройка ЧПУ (Permalinks)
wp rewrite structure '/%postname%/' --hard --path=/var/www/html || true

# Импорт каталога товаров и настройка меню
echo "[INIT] Importing products and catalog structure..."
wp eval-file /init/import-products.php --path=/var/www/html

# Создание предустановленного аккаунта покупателя
if ! wp user get buyer --path=/var/www/html >/dev/null 2>&1; then
    wp user create buyer buyer@material-express.local \
        --role=customer \
        --user_pass="buyer_password_2026" \
        --display_name="Алексей Смирнов" \
        --first_name="Алексей" \
        --last_name="Смирнов" \
        --path=/var/www/html
    echo "[INIT] Demo customer created: login 'buyer', password 'buyer_password_2026'."
fi

# Установка главной страницы магазина (Shop как главная страница)
shop_id=$(wp post list --post_type=page --name=shop --field=ID --path=/var/www/html 2>/dev/null || echo "")
if [ -n "$shop_id" ]; then
    wp option update show_on_front 'page' --path=/var/www/html
    wp option update page_on_front "$shop_id" --path=/var/www/html
    echo "[INIT] Front page set to Shop (ID: $shop_id)."
fi

# Установка корректных прав для веб-сервера Apache
chown -R 33:33 /var/www/html/wp-content || true
chmod -R 775 /var/www/html/wp-content || true
chmod -R 777 /var/www/html/wp-content/plugins/material-express-builder-helper || true

echo "[INIT] SUCCESS: Material Express CMS is fully initialized and ready!"
