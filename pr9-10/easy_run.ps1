#
# Stanislav "Mosin" Savchenko (c) 2026
# Material Express — Automated WordPress + WooCommerce CMS Startup Runner (PowerShell)
#

[CmdletBinding()]
param (
    [switch]$Open,
    [switch]$Down,
    [switch]$Reset,
    [switch]$Logs,
    [switch]$Help
)

if ($Help) {
    Write-Host "Использование: .\easy_run.ps1 [-Open] [-Down] [-Reset] [-Logs] [-Help]" -ForegroundColor Cyan
    Write-Host "Параметры:"
    Write-Host "  -Open     Автоматически открыть сайт в браузере после запуска"
    Write-Host "  -Down     Остановить контейнеры (docker compose down)"
    Write-Host "  -Reset    Очистить базу данных и развернуть заново (docker compose down -v)"
    Write-Host "  -Logs     Просмотр логов контейнеров в реальном времени"
    Write-Host "  -Help     Справка"
    exit 0
}

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $ScriptDir

# Поиск docker compose
$DockerCompose = "docker compose"
try {
    & docker compose version *>$null
} catch {
    try {
        & docker-compose version *>$null
        $DockerCompose = "docker-compose"
    } catch {
        Write-Error "Docker Compose не найден. Установите Docker Desktop."
        exit 1
    }
}

if ($Down) {
    Write-Host "==> Остановка контейнеров Material Express CMS..." -ForegroundColor Cyan
    Invoke-Expression "$DockerCompose down"
    Write-Host "==> [OK] Сервисы остановлены." -ForegroundColor Green
    exit 0
}

if ($Reset) {
    Write-Host "==> Сброс контейнеров и удаление томов БД..." -ForegroundColor Yellow
    Invoke-Expression "$DockerCompose down -v"
    Write-Host "==> [OK] База данных очищена." -ForegroundColor Green
}

if ($Logs) {
    Invoke-Expression "$DockerCompose logs -f"
    exit 0
}

Write-Host "=====================================================================" -ForegroundColor Cyan
Write-Host "   Material Express — Автоматический запуск CMS (WordPress + WooCommerce)" -ForegroundColor Cyan
Write-Host "=====================================================================" -ForegroundColor Cyan

if (-not (Test-Path ".env")) {
    if (Test-Path ".env.example") {
        Copy-Item ".env.example" ".env"
        Write-Host "==> [OK] Файл .env создан из .env.example" -ForegroundColor Green
    }
}

$WpPort = "8080"
$AdminPassword = "admin_material_express_2026"
if (Test-Path ".env") {
    Get-Content ".env" | ForEach-Object {
        if ($_ -match "^WP_PORT=(.+)$") { $WpPort = $matches[1].Trim() }
        if ($_ -match "^WP_ADMIN_PASSWORD=(.+)$") { $AdminPassword = $matches[1].Trim() }
    }
}

Write-Host "==> Запуск MariaDB, WordPress и автоинициализации..." -ForegroundColor Cyan
Invoke-Expression "$DockerCompose up -d"
if ($LASTEXITCODE -ne 0) {
    Write-Error "Не удалось запустить контейнеры Docker Compose."
    exit 1
}

Write-Host "==> Ожидание готовности базы данных..." -ForegroundColor Cyan
$maxTries = 45
$tries = 0
do {
    Start-Sleep -Seconds 1
    $tries++
    $health = docker inspect -f '{{.State.Health.Status}}' material_express_wp_db 2>$null
} while ($health -ne "healthy" -and $tries -lt $maxTries)
if ($health -ne "healthy") {
    Write-Error "MariaDB не готова. Проверьте: $DockerCompose logs db"
    exit 1
}

Write-Host "==> [OK] База данных готова к подключениям." -ForegroundColor Green

Write-Host "==> Инициализация WordPress, Storefront, WooCommerce и импорт товаров..." -ForegroundColor Cyan
$InitExitCode = docker wait material_express_wp_init
if ($LASTEXITCODE -ne 0 -or "$InitExitCode".Trim() -ne "0") {
    Write-Error "Инициализация CMS не завершена успешно. Проверьте: $DockerCompose logs wp-init"
    exit 1
}

$SiteReady = $false
for ($attempt = 0; $attempt -lt 10; $attempt++) {
    try {
        $Response = Invoke-WebRequest -Uri "http://localhost:$WpPort/" -UseBasicParsing -TimeoutSec 5
        if ($Response.StatusCode -eq 200) {
            $SiteReady = $true
            break
        }
    } catch {
        Start-Sleep -Seconds 1
    }
}
if (-not $SiteReady) {
    Write-Error "Сайт не отвечает успешно на http://localhost:$WpPort/. Проверьте: $DockerCompose logs wordpress"
    exit 1
}
Write-Host "==> [OK] Инициализация CMS успешно завершена!" -ForegroundColor Green

Write-Host ""
Write-Host "=====================================================================" -ForegroundColor Green
Write-Host "   CMS MATERIAL EXPRESS УСПЕШНО РАЗВЁРНУТА И ГОТОВА К РАБОТЕ!" -ForegroundColor Green
Write-Host "=====================================================================" -ForegroundColor Green
Write-Host "   Витрина магазина (Каталог):       http://localhost:$WpPort/" -ForegroundColor White
Write-Host "   Калькулятор стройматериалов:      http://localhost:$WpPort/kalkulyator-stroymaterialov/" -ForegroundColor White
Write-Host "   Личный кабинет покупателя:        http://localhost:$WpPort/my-account/" -ForegroundColor White
Write-Host "       Демо-покупатель:       buyer / buyer_password_2026" -ForegroundColor Yellow
Write-Host "   Панель администратора:            http://localhost:$WpPort/wp-admin/" -ForegroundColor White
Write-Host "       Администратор:         admin / $AdminPassword" -ForegroundColor Yellow
Write-Host "   Кастомный REST API эндпоинт:      http://localhost:$WpPort/wp-json/material-express/v1/shop-summary" -ForegroundColor White
Write-Host "=====================================================================" -ForegroundColor Green
Write-Host ""

if ($Open) {
    Start-Process "http://localhost:$WpPort/"
}
