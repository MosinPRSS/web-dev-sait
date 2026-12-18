#!/usr/bin/env bash
#
# Stanislav "Mosin" Savchenko (c) 2026
# Material Express — Automated WordPress + WooCommerce CMS Startup Runner
#
# ===========================================
# = Do "chmod +x ./easy_run.sh" before run! =
# ===========================================

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Цвета для вывода
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m'

print_info()  { echo -e "${CYAN}==>${NC} ${BOLD}$1${NC}"; }
print_ok()    { echo -e "${GREEN}==> [OK]${NC} $1"; }
print_warn()  { echo -e "${YELLOW}==> [WARN]${NC} $1"; }
print_err()   { echo -e "${RED}==> [ERROR]${NC} $1"; }

OPEN_BROWSER=false
ACTION_DOWN=false
ACTION_RESET=false
ACTION_LOGS=false

for arg in "$@"; do
    case "$arg" in
        --open)
            OPEN_BROWSER=true
            ;;
        --down)
            ACTION_DOWN=true
            ;;
        --reset)
            ACTION_RESET=true
            ;;
        --logs)
            ACTION_LOGS=true
            ;;
        -h|--help)
            echo "Использование: ./easy_run.sh [ПАРАМЕТРЫ]"
            echo ""
            echo "Параметры:"
            echo "  --down          Остановить контейнеры (docker compose down)"
            echo "  --reset         Очистить данные БД и перезапустить установку с нуля (docker compose down -v)"
            echo "  --logs          Просмотр логов контейнеров в реальном времени"
            echo "  -h, --help      Показать эту справку"
            exit 0
            ;;
        *)
            print_err "Неизвестный параметр: $arg. Используйте --help для справки."
            exit 1
            ;;
    esac
done

# Определение команды docker compose
if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    DOCKER_COMPOSE="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
    DOCKER_COMPOSE="docker-compose"
else
    print_err "Docker Compose не найден. Пожалуйста, установите Docker и Docker Compose."
    exit 1
fi

# Остановка контейнеров
if [ "$ACTION_DOWN" = true ]; then
    print_info "Остановка сервисов Material Express CMS..."
    $DOCKER_COMPOSE down
    print_ok "Сервисы успешно остановлены."
    exit 0
fi

# Сброс и полная переустановка
if [ "$ACTION_RESET" = true ]; then
    print_info "Сброс всех контейнеров и томов БД..."
    $DOCKER_COMPOSE down -v
    print_ok "Все данные очищены. Перезапуск развёртывания..."
fi

# Просмотр логов
if [ "$ACTION_LOGS" = true ]; then
    $DOCKER_COMPOSE logs -f
    exit 0
fi

echo -e "${CYAN}${BOLD}"
echo "====================================================================="
echo "   Material Express — Автоматический запуск CMS (WordPress + WooCommerce)"
echo "====================================================================="
echo -e "${NC}"

# Проверка файла .env
if [ ! -f .env ]; then
    if [ -f .env.example ]; then
        print_warn "Файл .env не найден. Создаём из .env.example..."
        cp .env.example .env
        print_ok "Файл .env успешно создан."
    else
        print_err "Файл .env отсутствует и .env.example не найден."
        exit 1
    fi
fi

# Загрузка переменных окружения для вывода ссылок
# shellcheck disable=SC1091
source .env 2>/dev/null || true
WP_PORT="${WP_PORT:-8080}"
WP_ADMIN_PASSWORD="${WP_ADMIN_PASSWORD:-admin_material_express_2026}"

# Проверка активности демона Docker
if ! docker info >/dev/null 2>&1; then
    print_err "Docker недоступен. Проверьте запуск демона и права текущего пользователя командой: docker info"
    exit 1
fi

# =====================================================================
#  ЭТАП 1: ЗАПУСК DOCKER-СЕРВИСОВ
# =====================================================================
print_info "Запуск MariaDB, WordPress и контейнера автоинициализации..."
$DOCKER_COMPOSE up -d

# =====================================================================
#  ЭТАП 2: ОЖИДАНИЕ ГОТОВНОСТИ БАЗЫ ДАННЫХ
# =====================================================================
print_info "Ожидание готовности MariaDB..."
MAX_TRIES=45
TRIES=0
until [ "`docker inspect -f {{.State.Health.Status}} material_express_wp_db 2>/dev/null`" = "healthy" ]; do
    sleep 1
    TRIES=$((TRIES + 1))
    if [ $TRIES -ge $MAX_TRIES ]; then
        print_err "MariaDB не готова после ${MAX_TRIES} секунд. Проверьте: $DOCKER_COMPOSE logs db"
        exit 1
    fi
done
print_ok "База данных MariaDB готова к подключениям."

# =====================================================================
#  ЭТАП 3: ОЖИДАНИЕ ЗАВЕРШЕНИЯ АВТОИНИЦИАЛИЗАЦИИ (WP-CLI)
# =====================================================================
print_info "Выполняется первичная настройка WordPress, Storefront, WooCommerce и импорт каталога..."
print_info "(Это занимает около 15-30 секунд при первом запуске)"

# Ждём завершения wp-init контейнера
INIT_EXIT_CODE=$(docker wait material_express_wp_init)
if [ "$INIT_EXIT_CODE" != "0" ]; then
    print_err "Инициализация CMS завершилась с кодом ${INIT_EXIT_CODE}. Проверьте: $DOCKER_COMPOSE logs wp-init"
    exit 1
fi

print_ok "Инициализация CMS, темы Storefront, плагинов и каталога товаров завершена!"

# =====================================================================
#  ЭТАП 4: ПРОВЕРКА ОТВЕТА ВЕБ-СЕРВЕРА
# =====================================================================
TRIES=0
until curl --fail --silent --location --max-time 5 "http://localhost:${WP_PORT}/" >/dev/null 2>&1; do
    sleep 1
    TRIES=$((TRIES + 1))
    if [ $TRIES -ge 10 ]; then
        print_err "Сайт не отвечает успешно на http://localhost:${WP_PORT}/. Проверьте: $DOCKER_COMPOSE logs wordpress"
        exit 1
    fi
done
print_ok "Веб-сервер WordPress доступен на http://localhost:${WP_PORT}."

# =====================================================================
#  ИТОГОВАЯ ИНФОРМАЦИЯ И ССЫЛКИ
# =====================================================================
echo ""
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo -e "${GREEN}${BOLD}   CMS MATERIAL EXPRESS УСПЕШНО РАЗВЁРНУТА И ГОТОВА К РАБОТЕ!${NC}"
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo -e "   ${BOLD}Витрина магазина (Каталог):${NC}          ${CYAN}http://localhost:${WP_PORT}/${NC}"
echo -e "   ${BOLD}Инженерный калькулятор сметы:${NC}        ${CYAN}http://localhost:${WP_PORT}/kalkulyator-stroymaterialov/${NC}"
echo -e "   ${BOLD}Личный кабинет покупателя:${NC}          ${CYAN}http://localhost:${WP_PORT}/my-account/${NC}"
echo -e "       Демо-покупатель:       ${YELLOW}buyer${NC} / ${YELLOW}buyer_password_2026${NC}"
echo -e "   ${BOLD}Панель администратора (WP-Admin):${NC}    ${CYAN}http://localhost:${WP_PORT}/wp-admin/${NC}"
echo -e "       Администратор:         ${YELLOW}admin${NC} / ${YELLOW}${WP_ADMIN_PASSWORD}${NC}"
echo -e "   ${BOLD}Кастомный REST API эндпоинт:${NC}         ${CYAN}http://localhost:${WP_PORT}/wp-json/material-express/v1/shop-summary${NC}"
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo -e "   Просмотр логов:        ${YELLOW}./easy_run.sh --logs${NC} (или ${DOCKER_COMPOSE} logs -f)"
echo -e "   Остановка сервисов:    ${YELLOW}./easy_run.sh --down${NC}"
echo -e "   Сброс к чистой базе:   ${YELLOW}./easy_run.sh --reset${NC}"
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo ""
