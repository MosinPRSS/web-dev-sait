<?php
/**
 * Скрипт автоматического наполнения каталога товаров Material Express
 * Запускается через WP-CLI: wp eval-file /init/import-products.php
 */

if (!defined('ABSPATH')) {
    exit;
}

if (!class_exists('WooCommerce')) {
    echo "WooCommerce не активирован!\n";
    exit(1);
}

$json_path = '/init/seed_products.json';
if (!file_exists($json_path)) {
    echo "Файл {$json_path} не найден!\n";
    exit(1);
}

$raw = file_get_contents($json_path);
$products = json_decode($raw, true);
if (!$products) {
    echo "Ошибка парсинга JSON!\n";
    exit(1);
}

echo "=== Импорт категорий и товаров Material Express ===\n";

// Удаление тестовой записи "Hello world!"
$hello_post = get_post(1);
if ($hello_post && $hello_post->post_name === 'hello-world') {
    wp_delete_post(1, true);
    echo "Тестовая запись 'Hello world!' удалена.\n";
}

// Хелпер загрузки изображений в медиатеку WordPress
function me_get_or_upload_image($filename) {
    static $image_cache = [];
    if (isset($image_cache[$filename])) {
        return $image_cache[$filename];
    }

    $image_path = '/init/images/' . $filename;
    if (!file_exists($image_path)) {
        // Fallback to pila.png if specific image not found
        $image_path = '/init/images/pila.png';
        $filename = 'pila.png';
    }

    if (!file_exists($image_path)) {
        return 0;
    }

    $existing = get_posts([
        'post_type'      => 'attachment',
        'meta_key'       => '_wp_attached_file',
        'meta_value'     => $filename,
        'meta_compare'   => 'LIKE',
        'numberposts'    => 1,
        'post_status'    => 'inherit'
    ]);

    if (!empty($existing)) {
        $image_cache[$filename] = $existing[0]->ID;
        return $existing[0]->ID;
    }

    $upload_dir = wp_upload_dir();
    $target_file = $upload_dir['path'] . '/' . $filename;
    if (copy($image_path, $target_file)) {
        $filetype = wp_check_filetype(basename($target_file), null);
        $attachment = [
            'guid'           => $upload_dir['url'] . '/' . basename($target_file),
            'post_mime_type' => $filetype['type'],
            'post_title'     => 'Material Express - ' . pathinfo($filename, PATHINFO_FILENAME),
            'post_content'   => '',
            'post_status'    => 'inherit'
        ];
        $attach_id = wp_insert_attachment($attachment, $target_file);
        require_once(ABSPATH . 'wp-admin/includes/image.php');
        $attach_data = wp_generate_attachment_metadata($attach_id, $target_file);
        wp_update_attachment_metadata($attach_id, $attach_data);
        $image_cache[$filename] = $attach_id;
        echo "Загружено новое медиа: {$filename} (ID: {$attach_id})\n";
        return $attach_id;
    }

    return 0;
}

// Карта категорий slug -> term_id
$category_map = [];

foreach ($products as $item) {
    $cat_slug = $item['category_slug'];
    $cat_name = $item['category_name'];

    if (!isset($category_map[$cat_slug])) {
        $term = get_term_by('slug', $cat_slug, 'product_cat');
        if (!$term) {
            $inserted = wp_insert_term($cat_name, 'product_cat', ['slug' => $cat_slug]);
            if (!is_wp_error($inserted)) {
                $category_map[$cat_slug] = $inserted['term_id'];
                echo "Создана категория: {$cat_name} ({$cat_slug})\n";
            }
        } else {
            $category_map[$cat_slug] = $term->term_id;
        }
    }

    $image_file = !empty($item['image']) ? $item['image'] : 'pila.png';
    $attachment_id = me_get_or_upload_image($image_file);

    // Проверяем, существует ли уже товар по SKU
    $existing_id = wc_get_product_id_by_sku($item['sku']);
    if ($existing_id) {
        $existing_product = wc_get_product($existing_id);
        if ($existing_product) {
            // Обновляем фото товара на уникальное
            if ($attachment_id > 0 && $existing_product->get_image_id() != $attachment_id) {
                $existing_product->set_image_id($attachment_id);
                $existing_product->save();
                echo "Обновлено фото товара: [{$item['sku']}] {$item['name']} -> {$image_file}\n";
            }
        }
        continue;
    }

    $product = new WC_Product_Simple();
    $product->set_name($item['name']);
    $product->set_slug($item['slug']);
    $product->set_sku($item['sku']);
    $product->set_regular_price($item['price']);
    $product->set_description($item['description']);
    $product->set_short_description("Бренд: {$item['brand']} | Единица: {$item['unit']}");
    $product->set_manage_stock(true);
    $product->set_stock_quantity($item['stock']);
    $product->set_stock_status($item['stock'] > 0 ? 'instock' : 'outofstock');
    $product->set_catalog_visibility('visible');

    if (isset($category_map[$cat_slug])) {
        $product->set_category_ids([$category_map[$cat_slug]]);
    }

    if ($attachment_id > 0) {
        $product->set_image_id($attachment_id);
    }

    // Добавляем характеристики
    if (!empty($item['attributes'])) {
        $attributes_data = [];
        $position = 0;
        foreach ($item['attributes'] as $attr) {
            $attribute = new WC_Product_Attribute();
            $attribute->set_id(0);
            $attribute->set_name($attr['name']);
            $attribute->set_options([$attr['value']]);
            $attribute->set_position($position++);
            $attribute->set_visible(true);
            $attribute->set_variation(false);
            $attributes_data[] = $attribute;
        }
        $product->set_attributes($attributes_data);
    }

    $saved_id = $product->save();
    echo "Импортирован товар: [{$item['sku']}] {$item['name']} -> ID {$saved_id}\n";
}

// Создаем страницу "Калькулятор стройматериалов" с шорткодом, если её нет
$calc_page = get_page_by_path('kalkulyator-stroymaterialov');
if (!$calc_page) {
    $calc_page_id = wp_insert_post([
        'post_title'   => 'Калькулятор стройматериалов',
        'post_name'    => 'kalkulyator-stroymaterialov',
        'post_content' => '<!-- wp:paragraph --><p>Воспользуйтесь инженерным онлайн-калькулятором для точного расчёта стройматериалов на объекте:</p><!-- /wp:paragraph -->[material_calculator]',
        'post_status'  => 'publish',
        'post_type'    => 'page'
    ]);
    echo "Создана страница калькулятора (ID: {$calc_page_id})\n";
} else {
    $calc_page_id = $calc_page->ID;
}

// Настраиваем навигационное меню сайта
$menu_name = 'Главное меню';
$menu_exists = wp_get_nav_menu_object($menu_name);

if (!$menu_exists) {
    $menu_id = wp_create_nav_menu($menu_name);
    $shop_page_id = wc_get_page_id('shop');
    $cart_page_id = wc_get_page_id('cart');
    $myaccount_page_id = wc_get_page_id('myaccount');

    wp_update_nav_menu_item($menu_id, 0, [
        'menu-item-title'   => 'Каталог товаров',
        'menu-item-object'  => 'page',
        'menu-item-object-id' => $shop_page_id,
        'menu-item-type'    => 'post_type',
        'menu-item-status'  => 'publish'
    ]);

    if ($calc_page_id) {
        wp_update_nav_menu_item($menu_id, 0, [
            'menu-item-title'   => '📐 Калькулятор сметы',
            'menu-item-object'  => 'page',
            'menu-item-object-id' => $calc_page_id,
            'menu-item-type'    => 'post_type',
            'menu-item-status'  => 'publish'
        ]);
    }

    wp_update_nav_menu_item($menu_id, 0, [
        'menu-item-title'   => '🛒 Корзина',
        'menu-item-object'  => 'page',
        'menu-item-object-id' => $cart_page_id,
        'menu-item-type'    => 'post_type',
        'menu-item-status'  => 'publish'
    ]);

    if ($myaccount_page_id) {
        wp_update_nav_menu_item($menu_id, 0, [
            'menu-item-title'   => '👤 Личный кабинет',
            'menu-item-object'  => 'page',
            'menu-item-object-id' => $myaccount_page_id,
            'menu-item-type'    => 'post_type',
            'menu-item-status'  => 'publish'
        ]);
    }

    // Привязываем меню к теме Storefront (primary / hand-held)
    $locations = get_theme_mod('nav_menu_locations');
    $locations['primary'] = $menu_id;
    $locations['handheld'] = $menu_id;
    set_theme_mod('nav_menu_locations', $locations);
    echo "Главное меню создано и привязано к теме Storefront.\n";
}

// Обновление стандартных страниц WooCommerce на русский язык и классические надежные шорткоды
$cart_page_id = wc_get_page_id('cart');
if ($cart_page_id) {
    wp_update_post([
        'ID'           => $cart_page_id,
        'post_title'   => 'Корзина',
        'post_content' => '[woocommerce_cart]'
    ]);
}
$checkout_page_id = wc_get_page_id('checkout');
if ($checkout_page_id) {
    wp_update_post([
        'ID'           => $checkout_page_id,
        'post_title'   => 'Оформление заказа',
        'post_content' => '[woocommerce_checkout]'
    ]);
}
$myaccount_page_id = wc_get_page_id('myaccount');
if ($myaccount_page_id) {
    wp_update_post([
        'ID'         => $myaccount_page_id,
        'post_title' => 'Личный кабинет'
    ]);
}
$shop_page_id = wc_get_page_id('shop');
if ($shop_page_id) {
    wp_update_post([
        'ID'         => $shop_page_id,
        'post_title' => 'Каталог товаров'
    ]);
}

// Настройка удобных e-commerce виджетов в боковой панели (sidebar-1)
$sidebars_widgets = get_option('sidebars_widgets', []);
$sidebars_widgets['sidebar-1'] = [
    'woocommerce_product_search-2',
    'woocommerce_product_categories-2',
    'woocommerce_price_filter-2',
    'woocommerce_products-2'
];
update_option('sidebars_widgets', $sidebars_widgets);

// Конфигурация виджета поиска
$search_widget = get_option('widget_woocommerce_product_search', []);
$search_widget[2] = ['title' => 'Поиск стройматериалов'];
update_option('widget_woocommerce_product_search', $search_widget);

// Конфигурация виджета категорий
$cat_widget = get_option('widget_woocommerce_product_categories', []);
$cat_widget[2] = [
    'title'              => 'Категории товаров',
    'count'              => 1,
    'hierarchical'       => 1,
    'dropdown'           => 0,
    'show_children_only' => 0,
    'hide_empty'         => 0,
    'max_depth'          => ''
];
update_option('widget_woocommerce_product_categories', $cat_widget);

// Конфигурация виджета фильтра цен
$price_widget = get_option('widget_woocommerce_price_filter', []);
$price_widget[2] = ['title' => 'Фильтр по цене (₽)'];
update_option('widget_woocommerce_price_filter', $price_widget);

// Конфигурация виджета товаров (хиты продаж)
$products_widget = get_option('widget_woocommerce_products', []);
$products_widget[2] = [
    'title'   => 'Популярные товары',
    'number'  => 4,
    'show'    => '',
    'orderby' => 'rand',
    'order'   => 'desc',
    'hide_free' => 0,
    'show_hidden' => 0
];
update_option('widget_woocommerce_products', $products_widget);

echo "Виджеты боковой панели настроены на e-commerce фильтры.\n";
echo "=== Импорт успешно завершен! ===\n";
