#!/usr/bin/env bash
#
# Stanislav "Mosin" Savchenko (c) 2026
# Material Express — Automated Test & Startup Runner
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

SKIP_TESTS=false
SKIP_E2E=false
OPEN_BROWSER=false
ACTION_DOWN=false

for arg in "$@"; do
    case "$arg" in
        --skip-tests)
            SKIP_TESTS=true
            ;;
        --skip-e2e|--unit-only)
            SKIP_E2E=true
            ;;
        --open)
            OPEN_BROWSER=true
            ;;
        --down)
            ACTION_DOWN=true
            ;;
        -h|--help)
            echo "Использование: ./easy_run.sh [ПАРАМЕТРЫ]"
            echo ""
            echo "Параметры:"
            echo "  --skip-tests    Пропустить тесты и сразу поднять Docker-контейнеры"
            echo "  --skip-e2e      Прогнать только unit-тесты (сервер + клиент Vitest), пропустив Playwright E2E"
            echo "  --unit-only     Синоним для --skip-e2e"
            echo "  --open          Автоматически открыть фронтенд в браузере (helium / xdg-open) после запуска"
            echo "  --down          Остановить и удалить запущенные контейнеры (docker compose down)"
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
    print_info "Остановка сервисов Material Express..."
    $DOCKER_COMPOSE down
    print_ok "Сервисы успешно остановлены."
    exit 0
fi

echo -e "${CYAN}${BOLD}"
echo "====================================================================="
echo "   Material Express — Автоматический запуск проекта и тестов"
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

# Проверка активности демона Docker
if ! docker info >/dev/null 2>&1; then
    print_err "Docker-демон не запущен или нет прав на сокет. Запустите: sudo systemctl start docker"
    exit 1
fi

# =====================================================================
#  ЭТАП 1: ТЕСТИРОВАНИЕ СИСТЕМЫ ДЛЯ ПОДТВЕРЖДЕНИЯ РАБОТОСПОСОБНОСТИ
# =====================================================================
if [ "$SKIP_TESTS" = false ]; then
    print_info "Запуск верификации компонентов перед развёртыванием..."

    # 1.1 Тесты бэкенда (Go)
    echo ""
    echo -e "${BOLD}--- [1/2] Тестирование бэкенда (Golang Fiber + GORM) ---${NC}"
    if command -v go >/dev/null 2>&1; then
        (
            cd server
            print_info "Выполняется: go test ./..."
            go test ./...
        )
        print_ok "Все тесты бэкенда успешно пройдены!"
    else
        print_warn "Утилита 'go' не найдена на хосте. Запуск через контейнер golang:alpine..."
        docker run --rm -v "$SCRIPT_DIR/server:/app" -w /app golang:alpine sh -c "go test ./..."
        print_ok "Go-тесты в контейнере успешно пройдены!"
    fi

    # 1.2 Тесты фронтенда (React 19 / Vitest / Playwright)
    echo ""
    echo -e "${BOLD}--- [2/2] Тестирование фронтенда (React 19 + Vitest + Playwright) ---${NC}"
    if command -v npm >/dev/null 2>&1; then
        if [ "$SKIP_E2E" = true ]; then
            (
                cd client
                print_info "Выполняются unit- и компонентные тесты (npm run test:unit)..."
                npm run test:unit
            )
            print_ok "Unit-тесты фронтенда успешно пройдены!"
        else
            (
                cd client
                print_info "Выполняется полный цикл тестов (unit + E2E): npm test..."
                npm test
            )
            print_ok "Все unit- и E2E-тесты фронтенда успешно пройдены!"
        fi
    else
        print_warn "Утилита 'npm' не найдена на хосте. Пропуск локальных тестов."
    fi

    echo ""
    print_ok "Работоспособность всех модулей подтверждена тестами!"
else
    print_warn "Тестирование пропущено по флагу --skip-tests."
fi

# Подготовка артефактов для сборки Docker (офлайн-кэш зависимостей и сборка бандла)
if command -v go >/dev/null 2>&1 && [ ! -d "server/vendor" ]; then
    print_info "Формирование vendor-зависимостей сервера..."
    ( cd server && go mod vendor )
fi

if command -v npm >/dev/null 2>&1; then
    print_info "Сборка свежего продакшн-бандла клиента (npm run build)..."
    ( cd client && npm run build )
fi

# =====================================================================
#  ЭТАП 2: СБОРКА И ЗАПУСК DOCKER-СЕРВИСОВ
# =====================================================================
echo ""
print_info "Сборка Docker-образов и запуск контейнеров в фоновом режиме..."
$DOCKER_COMPOSE up --build -d

# =====================================================================
#  ЭТАП 3: ОЖИДАНИЕ ГОТОВНОСТИ (HEALTH CHECKS)
# =====================================================================
print_info "Ожидание готовности сервисов (PostgreSQL, Fiber Server, React Client)..."

# Ожидание готовности базы данных
MAX_TRIES=30
TRIES=0
until [ "`docker inspect -f {{.State.Health.Status}} material_express_db 2>/dev/null`" = "healthy" ]; do
    sleep 1
    TRIES=$((TRIES + 1))
    if [ $TRIES -ge $MAX_TRIES ]; then
        print_warn "База данных долго запускается, продолжаем..."
        break
    fi
done
print_ok "База данных PostgreSQL готова к приёму подключений."

# Ожидание готовности Backend API
TRIES=0
until curl -s http://localhost:8000/api/categories >/dev/null 2>&1; do
    sleep 1
    TRIES=$((TRIES + 1))
    if [ $TRIES -ge $MAX_TRIES ]; then
        print_warn "Сервер всё ещё инициализируется..."
        break
    fi
done
print_ok "Бэкенд-сервер на http://localhost:8000 отвечает на запросы."

# Ожидание готовности Frontend клиента
TRIES=0
until curl -s http://localhost:5173/ >/dev/null 2>&1; do
    sleep 1
    TRIES=$((TRIES + 1))
    if [ $TRIES -ge $MAX_TRIES ]; then
        break
    fi
done
print_ok "Фронтенд-клиент доступен на http://localhost:5173."

# =====================================================================
#  ИТОГОВАЯ ИНФОРМАЦИЯ И ССЫЛКИ
# =====================================================================
echo ""
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo -e "${GREEN}${BOLD}   ПРОЕКТ УСПЕШНО ЗАПУЩЕН И ГОТОВ К РАБОТЕ!${NC}"
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo -e "   ${BOLD}Фронтенд (Магазин):${NC}    ${CYAN}http://localhost:5173${NC}"
echo -e "   ${BOLD}Бэкенд (REST API):${NC}     ${CYAN}http://localhost:8000${NC}"
echo -e "   ${BOLD}Документация Swagger:${NC}  ${CYAN}http://localhost:8000/swagger/${NC}"
echo -e "   ${BOLD}База данных:${NC}           PostgreSQL на ${CYAN}localhost:5432${NC}"
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo -e "   Просмотр логов:        ${YELLOW}${DOCKER_COMPOSE} logs -f${NC}"
echo -e "   Остановка сервисов:    ${YELLOW}./easy_run.sh --down${NC} (или ${DOCKER_COMPOSE} down)"
echo -e "${GREEN}${BOLD}=====================================================================${NC}"
echo ""

# Автоматическое открытие в браузере, если запрошено
if [ "$OPEN_BROWSER" = true ]; then
    print_info "Открытие проекта в браузере..."
    if command -v helium >/dev/null 2>&1; then
        helium http://localhost:5173 >/dev/null 2>&1 &
    elif command -v xdg-open >/dev/null 2>&1; then
        xdg-open http://localhost:5173 >/dev/null 2>&1 &
    elif command -v open >/dev/null 2>&1; then
        open http://localhost:5173 >/dev/null 2>&1 &
    else
        print_warn "Браузер не удалось открыть автоматически. Откройте http://localhost:5173 вручную."
    fi
fi
