# Структура проекта Network Scanner

**Версия:** 2.4.0  
**Дата обновления:** 2026-11-19

## Текущая структура (актуальная)

```
network-scanner/
├── cmd/
│   ├── network-scanner/    # CLI точка входа
│   │   ├── main.go         # Точка входа CLI
│   │   ├── api_flags.go    # Флаги HTTPS API (--api-tls-cert/--api-tls-key)
│   │   ├── cmd/            # Команды CLI (scan, security, topology, plugins, inventory, remote-exec, device-control)
│   │   └── dpi_windows.go  # DPI awareness для Windows
│   ├── gui/                # GUI точка входа
│   └── md2pdf/             # Конвертация markdown в PDF
├── internal/
│   ├── platform/           # Кроссплатформенные системные вызовы (DPI awareness, Win32 rect/window style)
│   │   ├── dpi.go
│   │   ├── dpi_windows.go  # Per-Monitor V2 DPI awareness
│   │   └── win32_windows.go # GetWindowRect, GetClientRect, MonitorFromWindow, SetWindowPos, IsBorderlessFullscreen
│   ├── builder/            # DI Container и сборка зависимостей
│   ├── contracts/          # Service interfaces (общие интерфейсы)
│   ├── services/           # Service wrappers и factory
│   ├── scanner/            # Ядро сканирования
│   │   ├── scanner.go      # NetworkScanner
│   │   ├── interfaces.go   # Интерфейсы (NetworkProber, PortScanner, и т.д.)
│   │   ├── deviceclassifier/ # Определение типов устройств
│   │   ├── plugin/         # Plugin-система probe-обработчиков (v2.3 C1)
│   │   └── daemon/         # Daemon mode для фоновой работы
│   ├── eventbus/           # Шина событий для decoupling (v2.3 C2, E6)
│   ├── configvalidation/   # Валидация конфигурационных схем (v2.3 C3)
│   ├── benchmark/          # Бенчмарки и baseline производительности (v2.3 C4)
│   ├── commands/           # Единый слой диспатча команд CLI/GUI/API (v2.3 C5)
│   ├── apperror/           # Единая обработка ошибок со стабильными кодами (v2.3 C6)
│   ├── features/           # Feature flags (v2.3)
│   ├── integration/        # Интеграционные тесты пайплайна (v2.3 C7)
│   ├── network/            # Сетевые операции
│   │   ├── network.go      # Определение сети, парсинг CIDR
│   │   ├── prober.go       # NetworkProber (ping, ARP)
│   │   ├── port_scanner.go # PortScanner (TCP/UDP)
│   │   ├── hostlist_importer.go # Импорт списков хостов (TXT/CSV/JSON)
│   │   └── parser.go       # Парсинг диапазонов
│   ├── display/            # Вывод результатов (CLI)
│   ├── presenter/          # Презентеры (CLI, JSON, XML)
│   ├── gui/                # GUI компоненты (Fyne, ~140 файлов)
│   │   ├── app.go          # Composition Root (App, NewApp, Run)
│   │   ├── window_mode.go  # Контроллер fullscreen/windowed (ToggleFullscreen, watcher)
│   │   ├── content_layout.go # maxWidthLayout для ultrawide (2400 лог. px)
│   │   ├── geom_logger.go  # Диагностика геометрии (NS_GEOM_LOG, NS_GEOM_CYCLE)
│   │   ├── controller/     # Контроллеры GUI (SRP, 10 файлов)
│   │   ├── errors/         # Обработка ошибок GUI (3 файла)
│   │   └── inventory/      # Представление инвентаря
│   ├── topology/           # Построение топологии сети
│   ├── snmpcollector/      # SNMP сбор данных
│   ├── security/           # Анализ безопасности
│   ├── cve/                # Поиск уязвимостей (CVE-базы)
│   ├── audit/              # Аудит открытых портов
│   ├── risksignature/      # Risk Signatures
│   ├── devicecontrol/      # Device Control (HTTP API)
│   ├── remoteexec/         # Remote Exec (SSH/WMI/WinRM, TLS strict)
│   ├── inventory/          # Инвентаризация (SQLite)
│   ├── comparator/         # Сравнение снапшотов
│   ├── alerting/           # Система уведомлений
│   ├── api/                # REST API (Bearer-token auth, HTTPS, /metrics endpoint)
│   ├── metrics/            # Prometheus метрики (Registry, Counter, Gauge, Histogram)
│   ├── telemetry/          # Телеметрия (метрики, opt-in)
│   ├── report/             # Экспорт отчетов (PDF/HTML)
│   ├── banner/             # Banner grabbing
│   ├── osdetect/           # Определение ОС
│   ├── ports/              # Базы портов и сервисов
│   ├── cache/              # Кэширование (DNS, MAC)
│   ├── batch/              # Батч-обработка (SNMP)
│   ├── profiler/           # CPU/Memory profiling
│   ├── wol/                # Wake-on-LAN
│   ├── nettools/           # Сетевые инструменты (ping, traceroute, dns, whois, wifi)
│   ├── diff/               # Сравнение сканирований
│   ├── redact/             # Маскирование чувствительных данных
│   ├── errors/             # Единая система ошибок
│   ├── logger/             # Логирование
│   ├── mock/               # Mock-сервисы для тестирования
│   └── legacy/             # Архивированный код
├── scripts/                # Скрипты сборки и тестов
├── docs/                   # Документация
│   └── dev/godoc/          # Сгенерированная godoc-справка (GODOC_DUMP.txt)
├── config/                 # Конфигурационные файлы
├── inventory/              # База данных инвентаризации (SQLite)
├── build/                  # Локальные артефакты (в .gitignore)
│   └── release/            # Выход релизных скриптов (YYYY-MM-DD-N/)
├── release-build/          # Артефакты сборки (test/ и release/)
├── .github/workflows/      # CI/CD
├── go.mod                  # Зависимости проекта
├── go.sum                  # Checksums зависимостей
├── .gitignore              # Игнорируемые файлы
└── README.md               # Корневой README
```

## Преимущества структуры

1. **Соответствие стандартам Go:**
   - Стандартная структура Go проектов
   - `cmd/` для точек входа
   - `internal/` для внутренних пакетов

2. **Модульность и разделение ответственности:**
   - Каждый модуль отвечает за свою область
   - DI Container для сборки зависимостей
   - Интерфейсы из `internal/contracts/`

3. **Расширяемость:**
   - Легко добавлять новые модули
   - Четкое разделение кода и документации
   - Удобнее для поддержки

4. **Тестируемость:**
   - Mock-сервисы в `internal/mock/`
   - Unit-тесты для каждого пакета
   - Integration-тесты с build tag

## Связанные документы

- [ARCHITECTURE.md](ARCHITECTURE.md) - Архитектура проекта
- [ROADMAP.md](ROADMAP.md) - Roadmap и план реализации v2.4
- [UX_AUDIT.md](UX_AUDIT.md) - Реестр статуса UX-аудита GUI
- [USER_GUIDE.md](USER_GUIDE.md) - Руководство пользователя
- [TECHNICAL.md](TECHNICAL.md) - Техническая документация

---

**Версия документа:** 2.3.0  
**Последнее обновление:** 2026-09-15

