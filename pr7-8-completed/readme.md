# Material Express (Практические работы 7-8)

Полнофункциональный интернет-магазин строительных материалов и инструментов:
- **Backend:** Go 1.27 + Fiber v3 + GORM (PostgreSQL) + JWT-аутентификация + Swagger
- **Frontend:** React 19 + Vite + React Router + CSS-модули
- **Database:** PostgreSQL 18
- **Tests:** Go test (бэкенд), Vitest (unit/компонентные тесты фронтенда), Playwright (E2E-тесты)

---

## Быстрый запуск (Easy Run)

Скрипты автоматического тестирования и запуска развёртывают проект одной командой:
1. Прогоняют unit-тесты бэкенда (`go test ./...`).
2. Прогоняют unit- и E2E-тесты фронтенда (`npm test` / Vitest + Playwright).
3. Собирают оптимизированные multi-stage Docker-образы.
4. Запускают сервисы в Docker Compose (`db`, `server`, `client`).
5. Проверяют health checks и выводят ссылки.

### Linux / macOS (Bash)
```bash
cd pr7-8
chmod +x ./easy_run.sh
./easy_run.sh
```

Параметры запуска:
- `./easy_run.sh --unit-only` — запустить только быстрые unit-тесты (без Playwright E2E).
- `./easy_run.sh --skip-tests` — пропустить этап тестирования и сразу поднять контейнеры.
- `./easy_run.sh --open` — автоматически открыть сайт в браузере (`helium` / `xdg-open`).
- `./easy_run.sh --down` — остановить все запущенные контейнеры.

### Windows (PowerShell)
```powershell
cd pr7-8
.\easy_run.ps1
```

Параметры:
- `.\easy_run.ps1 -UnitOnly` — быстрый запуск только с unit-тестами.
- `.\easy_run.ps1 -SkipTests` — без предварительных тестов.
- `.\easy_run.ps1 -Open` — с автооткрытием в браузере.
- `.\easy_run.ps1 -Down` — остановка сервисов.

---

## Доступные интерфейсы после запуска

- **Магазин (Frontend):** [http://localhost:5173](http://localhost:5173)
- **API сервера (Backend):** [http://localhost:8000](http://localhost:8000)
- **Интерактивный Swagger UI:** [http://localhost:8000/swagger/](http://localhost:8000/swagger/)
- **База данных PostgreSQL:** `localhost:5432` (БД: `base_db`, пользователь: `admin`)

---

## Ручной запуск тестов

### Бэкенд
```bash
cd pr7-8/server
go test -v ./...
```

### Фронтенд
```bash
cd pr7-8/client
npm run test:unit  # Vitest (13 файлов, 92 теста)
npm run test:e2e   # Playwright (3 файла, 15 тестов)
npm test           # Запуск всех тестов разом
```
