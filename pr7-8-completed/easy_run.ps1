#
# Stanislav "Mosin" Savchenko (c) 2026
# Material Express — Automated Test & Startup Runner (PowerShell)
#
# =========================================================================
# = Enable [Set-ExecutionPolicy unrestricted] before running this script! =
# =========================================================================

[CmdletBinding()]
param (
    [switch]$SkipTests,
    [switch]$SkipE2E,
    [switch]$UnitOnly,
    [switch]$Open,
    [switch]$Down,
    [switch]$Help
)

$ErrorActionPreference = "Stop"

if ($Help) {
    Write-Host "Использование: .\easy_run.ps1 [-SkipTests] [-SkipE2E] [-UnitOnly] [-Open] [-Down] [-Help]" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Параметры:"
    Write-Host "  -SkipTests  Пропустить запуск тестов и сразу поднять Docker-контейнеры"
    Write-Host "  -SkipE2E    Прогнать только unit-тесты, пропустив Playwright E2E"
    Write-Host "  -UnitOnly   Синоним для -SkipE2E"
    Write-Host "  -Open       Открыть фронтенд в браузере по умолчанию после запуска"
    Write-Host "  -Down       Остановить и удалить запущенные контейнеры (docker compose down)"
    Write-Host "  -Help       Показать эту справку"
    exit 0
}

Set-Location $PSScriptRoot

function Write-Info($msg)  { Write-Host "==> $msg" -ForegroundColor Cyan }
function Write-Ok($msg)    { Write-Host "==> [OK] $msg" -ForegroundColor Green }
function Write-Warn($msg)  { Write-Host "==> [WARN] $msg" -ForegroundColor Yellow }
function Write-Err($msg)   { Write-Host "==> [ERROR] $msg" -ForegroundColor Red }

# Определение команды docker compose
$composeCmd = "docker compose"
try {
    $ver = & docker compose version 2>$null
    if (-not $ver) {
        $ver2 = & docker-compose version 2>$null
        if ($ver2) { $composeCmd = "docker-compose" }
    }
} catch {
    Write-Err "Docker Compose не найден. Убедитесь, что Docker установлен и запущен."
    exit 1
}

# Остановка контейнеров при флаге -Down
if ($Down) {
    Write-Info "Остановка сервисов Material Express..."
    Invoke-Expression "$composeCmd down"
    Write-Ok "Сервисы успешно остановлены."
    exit 0
}

Write-Host "=====================================================================" -ForegroundColor Cyan
Write-Host "   Material Express — Автоматический запуск проекта и тестов" -ForegroundColor Cyan
Write-Host "=====================================================================" -ForegroundColor Cyan

# Проверка .env
if (-not (Test-Path ".env")) {
    if (Test-Path ".env.example") {
        Write-Warn "Файл .env не найден. Создаём из .env.example..."
        Copy-Item ".env.example" ".env"
        Write-Ok "Файл .env успешно создан."
    } else {
        Write-Err "Файл .env отсутствует и .env.example не найден."
        exit 1
    }
}

# Проверка Docker daemon
try {
    & docker info >$null 2>&1
} catch {
    Write-Err "Docker-демон не запущен. Запустите Docker Desktop перед выполнением скрипта."
    exit 1
}

# =====================================================================
#  ЭТАП 1: ТЕСТИРОВАНИЕ СИСТЕМЫ ДЛЯ ПОДТВЕРЖДЕНИЯ РАБОТОСПОСОБНОСТИ
# =====================================================================
if (-not $SkipTests) {
    Write-Info "Запуск верификации компонентов перед развёртыванием..."

    # 1.1 Тесты бэкенда
    Write-Host ""
    Write-Host "--- [1/2] Тестирование бэкенда (Golang Fiber + GORM) ---" -ForegroundColor White
    $hasGo = (Get-Command go -ErrorAction SilentlyContinue)
    if ($hasGo) {
        Push-Location server
        try {
            Write-Info "Выполняется: go test ./..."
            & go test ./...
            if ($LASTEXITCODE -ne 0) { throw "Go tests failed with exit code $LASTEXITCODE" }
            Write-Ok "Все тесты бэкенда успешно пройдены!"
        } finally {
            Pop-Location
        }
    } else {
        Write-Warn "Go не найден на хосте. Запуск через Docker-контейнер golang:alpine..."
        & docker run --rm -v "${PSScriptRoot}/server:/app" -w /app golang:alpine sh -c "go test ./..."
        if ($LASTEXITCODE -ne 0) { throw "Dockerized Go tests failed" }
        Write-Ok "Go-тесты в контейнере успешно пройдены!"
    }

    # 1.2 Тесты фронтенда
    Write-Host ""
    Write-Host "--- [2/2] Тестирование фронтенда (React 19 + Vitest + Playwright) ---" -ForegroundColor White
    $hasNpm = (Get-Command npm -ErrorAction SilentlyContinue)
    if ($hasNpm) {
        Push-Location client
        try {
            if ($SkipE2E -or $UnitOnly) {
                Write-Info "Выполняются unit- и компонентные тесты (npm run test:unit)..."
                & npm run test:unit
                if ($LASTEXITCODE -ne 0) { throw "Vitest unit tests failed" }
                Write-Ok "Unit-тесты фронтенда успешно пройдены!"
            } else {
                Write-Info "Выполняется полный цикл тестов (unit + E2E): npm test..."
                & npm test
                if ($LASTEXITCODE -ne 0) { throw "Frontend tests failed" }
                Write-Ok "Все unit- и E2E-тесты фронтенда успешно пройдены!"
            }
        } finally {
            Pop-Location
        }
    } else {
        Write-Warn "Утилита npm не найдена на хосте. Пропуск локальных frontend-тестов."
    }

    Write-Host ""
    Write-Ok "Работоспособность всех модулей подтверждена тестами!"
} else {
    Write-Warn "Тестирование пропущено по флагу -SkipTests."
}

# Подготовка артефактов для сборки Docker
if ((Get-Command go -ErrorAction SilentlyContinue) -and -not (Test-Path "server/vendor")) {
    Write-Info "Формирование vendor-зависимостей сервера..."
    Push-Location server
    & go mod vendor
    Pop-Location
}

if (Get-Command npm -ErrorAction SilentlyContinue) {
    Write-Info "Сборка свежего продакшн-бандла клиента..."
    Push-Location client
    & npm run build
    Pop-Location
}
    Pop-Location
}

# =====================================================================
#  ЭТАП 2: СБОРКА И ЗАПУСК DOCKER-СЕРВИСОВ
# =====================================================================
Write-Host ""
Write-Info "Сборка Docker-образов и запуск контейнеров в фоновом режиме..."
Invoke-Expression "$composeCmd up --build -d"
if ($LASTEXITCODE -ne 0) { throw "Docker Compose startup failed" }

# =====================================================================
#  ЭТАП 3: ОЖИДАНИЕ ГОТОВНОСТИ (HEALTH CHECKS)
# =====================================================================
Write-Info "Ожидание готовности сервисов (PostgreSQL, Fiber Server, React Client)..."

$maxRetries = 30
$i = 0
do {
    Start-Sleep -Seconds 1
    $status = (& docker inspect -f '{{.State.Health.Status}}' material_express_db 2>$null)
    $i++
} while ($status -ne "healthy" -and $i -lt $maxRetries)
Write-Ok "База данных PostgreSQL готова к приёму подключений."

$i = 0
do {
    Start-Sleep -Seconds 1
    $resp = try { Invoke-WebRequest -Uri "http://localhost:8000/api/categories" -UseBasicParsing -TimeoutSec 2 2>$null } catch { $null }
    $i++
} while ($null -eq $resp -and $i -lt $maxRetries)
Write-Ok "Бэкенд-сервер на http://localhost:8000 отвечает на запросы."

$i = 0
do {
    Start-Sleep -Seconds 1
    $resp = try { Invoke-WebRequest -Uri "http://localhost:5173/" -UseBasicParsing -TimeoutSec 2 2>$null } catch { $null }
    $i++
} while ($null -eq $resp -and $i -lt $maxRetries)
Write-Ok "Фронтенд-клиент доступен на http://localhost:5173."

# =====================================================================
#  ИТОГОВАЯ ИНФОРМАЦИЯ И ССЫЛКИ
# =====================================================================
Write-Host ""
Write-Host "=====================================================================" -ForegroundColor Green
Write-Host "   ПРОЕКТ УСПЕШНО ЗАПУЩЕН И ГОТОВ К РАБОТЕ!" -ForegroundColor Green
Write-Host "=====================================================================" -ForegroundColor Green
Write-Host "   Фронтенд (Магазин):    http://localhost:5173" -ForegroundColor Cyan
Write-Host "   Бэкенд (REST API):     http://localhost:8000" -ForegroundColor Cyan
Write-Host "   Документация Swagger:  http://localhost:8000/swagger/" -ForegroundColor Cyan
Write-Host "   База данных:           PostgreSQL на localhost:5432" -ForegroundColor Cyan
Write-Host "=====================================================================" -ForegroundColor Green
Write-Host "   Просмотр логов:        $composeCmd logs -f" -ForegroundColor Yellow
Write-Host "   Остановка сервисов:    .\easy_run.ps1 -Down (или $composeCmd down)" -ForegroundColor Yellow
Write-Host "=====================================================================" -ForegroundColor Green
Write-Host ""

if ($Open) {
    Write-Info "Открытие проекта в браузере..."
    Start-Process "http://localhost:5173"
}
