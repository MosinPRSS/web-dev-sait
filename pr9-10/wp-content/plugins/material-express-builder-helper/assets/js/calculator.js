/**
 * Интерактивный калькулятор и быстрый заказ Material Express
 */
(function($) {
    'use strict';

    $(document).ready(function() {
        /* =========================================================
           1. СТРОИТЕЛЬНЫЙ КАЛЬКУЛЯТОР
           ========================================================= */
        var $calc = $('#me-builder-calculator');
        var currentResult = null;

        if ($calc.length) {
            // Переключение типов работ
            $('#me-calc-type').on('change', function() {
                var type = $(this).val();
                if (type === 'paint') {
                    $('#me-field-layer').hide();
                    $('#me-field-layers-count').show();
                } else if (type === 'drywall') {
                    $('#me-field-layer').hide();
                    $('#me-field-layers-count').hide();
                } else {
                    $('#me-field-layer').show();
                    $('#me-field-layers-count').hide();
                }
                $('#me-calc-result').slideUp(200);
            });

            // Инициализация видимости полей при загрузке (если предустановлен тип)
            var initialType = $('#me-calc-type').val();
            if (initialType === 'paint') {
                $('#me-field-layer').hide();
                $('#me-field-layers-count').show();
            } else if (initialType === 'drywall') {
                $('#me-field-layer').hide();
                $('#me-field-layers-count').hide();
            }

            // Кнопка расчета
            $('#me-calc-submit-btn').on('click', function(e) {
                e.preventDefault();
                var $btn = $(this);
                $btn.prop('disabled', true).text('Выполняем расчет...');

                var data = {
                    action: 'me_calculate_materials',
                    nonce: MaterialExpressData.nonce,
                    type: $('#me-calc-type').val(),
                    area: $('#me-calc-area').val(),
                    layer: $('#me-calc-layer').val(),
                    layers: $('#me-calc-layers-count').val(),
                    margin: $('#me-calc-margin').val()
                };

                $.post(MaterialExpressData.ajax_url, data, function(response) {
                    $btn.prop('disabled', false).text('Рассчитать материалы');

                    if (response.success && response.data) {
                        currentResult = response.data;
                        renderResult(currentResult);
                    } else {
                        alert(response.data ? response.data.message : 'Ошибка расчёта.');
                    }
                }).fail(function() {
                    $btn.prop('disabled', false).text('Рассчитать материалы');
                    alert('Не удалось связаться с сервером калькулятора.');
                });
            });

            function renderResult(data) {
                var html = '<table class="me-table">';
                html += '<tr><td><strong>Рекомендуемый товар:</strong></td><td>' + escapeHtml(data.material_name) + '</td></tr>';
                html += '<tr><td><strong>Формула расчёта:</strong></td><td><code>' + escapeHtml(data.formula) + '</code></td></tr>';
                html += '<tr><td><strong>Требуемое количество:</strong></td><td><strong style="color:#f97316; font-size:1.15em;">' + data.packages + ' ' + escapeHtml(data.package_unit) + '</strong> (' + data.total_kg + ' кг)</td></tr>';
                html += '<tr><td><strong>Ориентировочная сумма:</strong></td><td><strong>' + (data.total_price || 0).toLocaleString('ru-RU') + ' ₽</strong> (' + data.price_each + ' ₽ / ед.)</td></tr>';

                if (data.vehicle) {
                    html += '<tr class="me-vehicle-row"><td><strong>Рекомендуемый транспорт:</strong></td><td>' +
                        '<div class="me-vehicle-card">' +
                            '<span class="me-vehicle-icon">' + escapeHtml(data.vehicle.icon) + '</span>' +
                            '<div class="me-vehicle-info">' +
                                '<div class="me-vehicle-name">' + escapeHtml(data.vehicle.name) + '</div>' +
                                '<div class="me-vehicle-desc">' + escapeHtml(data.vehicle.desc) + '</div>' +
                            '</div>' +
                        '</div>' +
                    '</td></tr>';
                }

                if (data.extra_items) {
                    html += '<tr><td><strong>Сопутствующие материалы:</strong></td><td>';
                    for (var key in data.extra_items) {
                        html += '<div>• ' + escapeHtml(key) + ': <strong>' + escapeHtml(data.extra_items[key]) + '</strong></div>';
                    }
                    html += '</td></tr>';
                }

                if (data.tips) {
                    html += '<tr><td><strong>Совет мастера:</strong></td><td><em>' + escapeHtml(data.tips) + '</em></td></tr>';
                }
                html += '</table>';

                $('#me-result-details').html(html);
                $('#me-cart-status').text('');
                $('#me-calc-result').slideDown(300);

                if (data.product_id) {
                    $('#me-add-to-cart-calc-btn').show();
                } else {
                    $('#me-add-to-cart-calc-btn').hide();
                }
            }

            // Добавление в корзину из калькулятора
            $('#me-add-to-cart-calc-btn').on('click', function(e) {
                e.preventDefault();
                if (!currentResult || !currentResult.product_id) {
                    alert('Товар для добавления не определен.');
                    return;
                }

                var $btn = $(this);
                $btn.prop('disabled', true).text('Добавляем в корзину...');

                $.post(MaterialExpressData.ajax_url, {
                    action: 'me_add_calculated_to_cart',
                    nonce: MaterialExpressData.nonce,
                    product_id: currentResult.product_id,
                    quantity: currentResult.packages
                }, function(resp) {
                    $btn.prop('disabled', false).text('🛒 Добавить рассчитанные товары в корзину');
                    if (resp.success) {
                        $('#me-cart-status').html('✅ ' + escapeHtml(resp.data.message) + ' <a href="' + resp.data.cart_url + '" style="text-decoration:underline; font-weight:700;">Перейти в корзину →</a>');
                        $(document.body).trigger('wc_fragment_refresh');
                    } else {
                        $('#me-cart-status').html('❌ ' + escapeHtml(resp.data ? resp.data.message : 'Ошибка'));
                    }
                }).fail(function() {
                    $btn.prop('disabled', false).text('🛒 Добавить рассчитанные товары в корзину');
                    alert('Ошибка соединения с корзиной.');
                });
            });
        }

        /* =========================================================
           2. БЫСТРЫЙ ЗАКАЗ В 1 КЛИК (QUICK ORDER MODAL)
           ========================================================= */
        var currentQuickProduct = {
            id: 0,
            name: '',
            price: 0,
            image: ''
        };

        function updateModalTotal() {
            var qty = parseInt($('#me-modal-qty').val(), 10) || 1;
            if (qty < 1) qty = 1;
            var total = qty * currentQuickProduct.price;
            $('#me-modal-total-sum').text(total.toLocaleString('ru-RU') + ' ₽');
        }

        // Открытие модального окна по клику на кнопку
        $(document).on('click', '.me-quick-order-btn', function(e) {
            e.preventDefault();
            var $btn = $(this);

            currentQuickProduct.id = parseInt($btn.data('product-id'), 10) || 0;
            currentQuickProduct.name = $btn.data('product-name') || '';
            currentQuickProduct.price = parseFloat($btn.data('product-price')) || 0;
            currentQuickProduct.image = $btn.data('product-image') || '';

            // Если клик со страницы товара, берём количество из основного инпута количества
            var pageQty = 1;
            var $singleQty = $('form.cart input[name="quantity"]');
            if ($singleQty.length && $btn.data('source') === 'single') {
                pageQty = parseInt($singleQty.val(), 10) || 1;
            }

            $('#me-modal-product-id').val(currentQuickProduct.id);
            $('#me-modal-product-title').text(currentQuickProduct.name);
            $('#me-modal-product-price').text(currentQuickProduct.price.toLocaleString('ru-RU') + ' ₽ / шт.');
            $('#me-modal-qty').val(pageQty);

            if (currentQuickProduct.image) {
                $('#me-modal-product-img').attr('src', currentQuickProduct.image).show();
            } else {
                $('#me-modal-product-img').hide();
            }

            updateModalTotal();

            // Сброс состояния формы
            $('#me-modal-alert').hide().text('');
            $('#me-quick-order-form').show();
            $('#me-modal-success').hide();
            $('#me-modal-submit-btn').prop('disabled', false).text('Подтвердить заказ в 1 клик');

            $('#me-quick-modal').fadeIn(200);
            $('#me-modal-name').focus();
        });

        // Кнопки + и -
        $('.me-qty-minus').on('click', function() {
            var $input = $('#me-modal-qty');
            var val = parseInt($input.val(), 10) || 1;
            if (val > 1) {
                $input.val(val - 1).trigger('change');
            }
        });

        $('.me-qty-plus').on('click', function() {
            var $input = $('#me-modal-qty');
            var val = parseInt($input.val(), 10) || 1;
            $input.val(val + 1).trigger('change');
        });

        $('#me-modal-qty').on('input change', function() {
            var val = parseInt($(this).val(), 10);
            if (isNaN(val) || val < 1) {
                $(this).val(1);
            }
            updateModalTotal();
        });

        // Закрытие модального окна
        function closeModal() {
            $('#me-quick-modal').fadeOut(200);
        }

        $('#me-modal-close-btn, #me-success-close-btn').on('click', function(e) {
            e.preventDefault();
            closeModal();
        });

        $('#me-quick-modal').on('click', function(e) {
            if ($(e.target).is('#me-quick-modal')) {
                closeModal();
            }
        });

        $(document).on('keydown', function(e) {
            if (e.key === 'Escape' && $('#me-quick-modal').is(':visible')) {
                closeModal();
            }
        });

        // Отправка формы быстрого заказа
        $('#me-quick-order-form').on('submit', function(e) {
            e.preventDefault();
            var $submitBtn = $('#me-modal-submit-btn');
            var $alert = $('#me-modal-alert');
            $alert.hide();

            var name = $.trim($('#me-modal-name').val());
            var phone = $.trim($('#me-modal-phone').val());
            var comment = $.trim($('#me-modal-comment').val());
            var qty = parseInt($('#me-modal-qty').val(), 10) || 1;
            var productId = parseInt($('#me-modal-product-id').val(), 10);

            if (!name) {
                $alert.text('Пожалуйста, введите ваше имя').show();
                return;
            }

            if (!phone) {
                $alert.text('Пожалуйста, укажите телефон для связи').show();
                return;
            }

            $submitBtn.prop('disabled', true).text('Регистрация заказа...');

            $.post(MaterialExpressData.ajax_url, {
                action: 'me_submit_quick_order',
                nonce: MaterialExpressData.nonce,
                product_id: productId,
                quantity: qty,
                name: name,
                phone: phone,
                comment: comment
            }, function(response) {
                $submitBtn.prop('disabled', false).text('Подтвердить заказ в 1 клик');

                if (response.success && response.data) {
                    $('#me-success-order-id').text('#' + response.data.order_number);
                    $('#me-quick-order-form').slideUp(200);
                    $('#me-modal-success').slideDown(250);
                    $(document.body).trigger('wc_fragment_refresh');
                } else {
                    $alert.text(response.data ? response.data.message : 'Ошибка оформления заказа.').show();
                }
            }).fail(function() {
                $submitBtn.prop('disabled', false).text('Подтвердить заказ в 1 клик');
                $alert.text('Не удалось связаться с сервером. Пожалуйста, повторите попытку.').show();
            });
        });

        function escapeHtml(text) {
            if (!text) return '';
            var map = {
                '&': '&amp;',
                '<': '&lt;',
                '>': '&gt;',
                '"': '&quot;',
                "'": '&#039;'
            };
            return String(text).replace(/[&<>"']/g, function(m) { return map[m]; });
        }
    });
})(jQuery);
