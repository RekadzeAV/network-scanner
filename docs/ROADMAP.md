# Roadmap

Этот файл — **каноническая точка входа** в roadmap проекта и план реализации.
Он объединяет ранее раздельные `ROADMAP.md` и `IMPLEMENTATION_PLAN.md`
(объединение выполнено 2026-09-23; старый план → [archive/2026-09-cycle/IMPLEMENTATION_PLAN_v1.md](archive/2026-09-cycle/IMPLEMENTATION_PLAN_v1.md)).

## Текущее состояние проекта

**Версия:** v2.4.1 (patch-релиз 2026-12-07; v2.4.0 released 2026-10-20)
**Базовый функционал:** ✅ 100% (13/13 задач)
**v2.1 / v2.2 backlogs:** ✅ выполнены
**Архитектурный слой v2.3 (C1–C7):** ✅ пакеты реализованы с тестами; ✅ интеграция в приложения
**GUI UX-аудит:** ✅ Все P0/P1/P2-дефекты закрыты (см. [UX_AUDIT.md](UX_AUDIT.md))
**Тесты:** ✅ 52 пакета ok (`go test ./... -cover`, прогон 2026-12-07)
**Coverage:** scanner 88.1%; api 95.2%; devicecontrol 90.8%; topology 88.3%; apperror 98.4%; commands 97.4%
**Race detector:** ✅ `go test -race ./... -short` — 0 FAIL, 0 DATA RACE (2026-12-07)
**Дата обновления:** 2026-12-07

### Этап v2.4.1: Release hardening (2026-12-07) ✅

Patch-доводка без изменения публичного API/CLI. Детали — в [CHANGELOG.md](../CHANGELOG.md).

- [x] A1 REST API rate-limit: `rateLimitMiddleware` реализован (per-IP, fixed window, 429 + Retry-After)
- [x] A2 CORS hard-deny: wildcard `*` для недоверенного origin убран
- [x] A3 eventbus: panic в обработчике логируется (ранее подавлялся молча)
- [x] A4 redact: расширено покрытие (JSON, `--token=`, `access_key`, `client_secret`), сужен `-p`
- [x] A5 SECURITY.md: поддерживаемые версии + раздел «Остаточные риски (v2.4.1)»
- [x] B1 TECHNICAL.md: задокументирована семантика `Store.Diff` (ключи mac/ip, смена MAC)
- [x] B2 Декомпозиция: ARP-функции → `internal/scanner/arp.go` (тот же пакет, без изменения поведения)
- [x] B3 Верификация: build/vet чисто, 52/52 ok, race 0, golden ok

## Завершённые этапы (100%)

### Этап 1: Критические исправления
- [x] 1.1 Добавить `main.Version` и переменные сборки
- [x] 1.2 Mock-сервисы для тестирования
- [x] 1.3 Унифицировать error handling

### Этап 2: Функциональные улучшения
- [x] 2.1 REST API (POST /scan, GET /inventory)
- [x] 2.2 Экспорт отчётов (PDF/HTML)
- [x] 2.3 История сканирований (сравнение снапшотов)
- [x] 2.4 Alerting (система уведомлений)

### Этап 3: Продвинутые функции
- [x] 3.1 SNMP сбор данных
- [x] 3.2 Topology discovery (построение карты сети)
- [x] 3.3 GUI интерфейс (Fyne framework, 108 файлов после SRP)

### Этап v2.1: Сервисы и контроллеры
- [x] Пакетная обработка SNMP (BatchSNMPClient)
- [x] TopologyService.Export (json/graphml/dot/text)
- [x] ScannerService.Stop (graceful shutdown)
- [x] AuditService, DeviceControlService, WOL, NetTools
- [x] Plugin system (OSFilter, CSVExporter, dynamic loader)
- [x] ARP cache (асинхронное кэширование)
- [x] Incremental CLI output
- [x] Adaptive port-scanning limits
- [x] Permissions check (cross-OS)

### Этап v2.2: SRP Refactoring + IPv6
- [x] SRP Refactoring: app.go 2780→605 строк (-78%)
- [x] 12 новых модульных файлов в gui/
- [x] IPv6 Support (dual-stack detection, GUI indicators)
- [x] GUI Smoke Tests (24 smoke-теста)

### Этап D-Track: Stabilization
- [x] Topology hardening (confidence downgrade, deterministic sort)
- [x] Export hardening (JSON validation, GraphML keys)
- [x] GUI UX hardening (pagination, presets, analytics)

### Этап v2.3.1: Единый CLI + inventory-подкоманды (2026-09-22)
- [x] Дедупликация диспатча: `ExecuteCLI` делегирует в cobra `rootCmd` (удалён legacy-`switch`)
- [x] `inventory list` — реализация + `--limit` / позиционный limit
- [x] `inventory diff` — реализация + `--history` (comparator/port-changes)
- [x] `inventory save` — реальное сканирование → снапшот (`--hosts-file`/`--network`, `--id`)
- [x] Подкоманда `gui` в cobra root; общий persistent-флаг `--db`
- [x] Тесты `cli_wiring_test.go` (13), coverage `cmd` 0% → 11.6%, lint 0

### Этап M2: Устранение гонок данных (2026-09-24) ✅
- [x] `internal/ports`: устранена гонка в `formatIANAServiceName` — общий `cases.Caser`
      (`golang.org/x/text/cases`) из пакетного состояния вызывался параллельно из
      горутин сканирования (`scanner.scanHost`); заменён чистой `titleCaseWord`
      (без x/text, без `recover`), убран неиспользуемый `go.mod`-импорт
- [x] `internal/network`: `TestARPCacheRapidRefresh` читал счётчик refreshFunc
      без синхронизации — переведён на `atomic`
- [x] Регрессионные тесты: `TestLookupServiceName_Concurrent`,
      `TestTitleCaseWord`, `TestFormatIANAServiceName_Whitespace` (`internal/ports`)
- [x] Проверка: `go test -race ./... -short` — **0 FAIL, 0 DATA RACE**

### Этап GUI UX: Аудит и реализация (2026-10-14..20) ✅

Все P0/P1/P2-дефекты из `GUI_DESIGN_RECOMMENDATIONS.md` закрыты или признаны нереализуемыми в Fyne v2.7.1.

#### Темы, цвет, контраст (C-01…C-15)
- [x] C-01…C-03: Меню темы работает, «системная» = `NewSystemTheme()` с `followSystem`, палитра вариант-зависимая
- [x] C-04/D-01: Мёртвый `ThemeManager` удалён
- [x] C-05…C-09: WCAG AA контраст для всех статусных цветов, disabled-текст, foreground
- [x] C-10/C-13: Accent-пресеты с `OnPrimary` контрастом, `autoOnColor`
- [x] C-12: Валидация — токены `tokLightError`/`tokDarkError` (6.54:1 / 7.19:1)
- [x] C-14/P2-3: Иконка приложения — процедурный SVG (векторный, темизируется)

#### Масштаб, плотность, типографика (T-01…T-06)
- [x] T-01: `FYNE_SCALE=1` убран, авто-HiDPI работает
- [x] T-04: IP/MAC — моноширинный шрифт (`Monospace=true`)
- [x] T-06/D-04: `minWindowWidth` применён (1024 px)

#### Навигация и архитектура (N-01…N-09)
- [x] N-01: Переключатель подрежимов в шапке области результатов
- [x] N-02: `Ctrl+4`/`Ctrl+5` открывают подрежимы вкладки «Сканирование»
- [x] N-05: Карта топологии на полную высоту (панель в правой колонке)
- [x] N-07: Статус-бар с прогрессом `N/M · 15% · осталось 00:41`
- [x] N-08/P2-7: Developer-лексика локализована, «Устройства/Безопасность/Инвентарь»

#### Результаты: таблица, карточки, детали (R-01…R-12)
- [x] R-01: Заголовок таблицы — фиксированная строка Fyne
- [x] R-02: Селектор сортировки присваивает `a.resultsSort` и сохраняет настройку
- [x] R-03: Сортировка по клику на заголовок с индикатором ▲/▼
- [x] R-04: Live-результаты во время скана
- [x] R-05: Чипы портов — семантический компонент с палитрой состояний
- [x] R-09: Счётчик строк «Строк: показано X из Y»
- [x] R-11: `truncateStr` rune-safe

#### Состояния и прогресс (S-01…S-06)
- [x] S-01: Empty/error-состояния — иконка + заголовок + пояснение + кнопка
- [x] S-02: Прогресс-бар `Max=1`, `SetValue(ev.Percent)` — реальный прогресс
- [x] S-04: Тосты ✓/✗ в статус-баре
- [x] S-06: Debounce рендера вместо полного rebuild при ресайзе

#### Карта топологии (H-01…H-09)
- [x] H-01/H-02: Кликабельные узлы и связи с hit-зонами
- [x] H-07: Зум (колесо, ±1.2×, 35–300%) и панорама (drag) карты
- [x] H-08: Слоистая раскладка (router → switch → host)
- [x] H-09: Выбор узла на карте → выделение в таблице + тост

#### Производительность (P-01…P-05)
- [x] P-01: Тикер 500 мс (было 300), адаптивный debounce
- [x] P-03: Кэш ячеек `{Col, IP}` без `Row`
- [x] P-05: Кэш pie-картинок инвалидируется при смене темы

#### Мёртвый код и документация (D-01…D-06)
- [x] D-01: `ThemeManager` удалён
- [x] D-05: `Ctrl+Shift+I`/`Ctrl+Shift+R` зарегистрированы и показаны в F1

#### P2-полировка
- [x] P2-1: Карточка-секция `buildToolCard` с surface-фоном и рамкой
- [x] P2-7: Русификация `Devices/Security/Inventory` → `Устройства/Безопасность/Инвентарь`

### Этап P4-security: HTTPS API + audit-log (2026-10-30) ✅

- [x] HTTPS API: флаги `--api-tls-cert`/`--api-tls-key` (оба обязательны или оба пусты); TLS 1.2+; opt-in; `internal/api/config.go` (`TLSCertFile`/`TLSKeyFile`); `cmd/network-scanner/api_flags.go` (`resolveAPIFlags`); `api_flags_test.go` (7 PASS).
- [x] remote-exec `--audit-log`: `recordRemoteExecAudit` — пишет dry-run/success/fail; раньше флаг был декоративным; `remote_exec_audit_test.go` (5 PASS).

### Этап P4-доп: аудит check-gui (point a) + L2 plugin menu (2026-11-07) ✅

- [x] check-gui point (a): переписан чек «зашитые vs вычисляемые» `color.RGBA{}`; FAIL только для keyed/позиционных числовых литералов; синхронизирована формулировка §13.
- [x] L2 GUI-меню «Плагины»: `setupPluginsMenu()`, toggle через манифест, Reload, Dirs(), LoadErrors().
- [x] P2-8: Детали хоста сгруппированы: «Идентификация / Сеть / Порты»
- [x] P2-9: Прогресс-бар с `Max=1`
- [x] P2-10: Фокус-индикатор 2 px primary
- [x] P2-11: Настройки в отдельном диалоге (`Ctrl+,`, табы «Пресеты»/«Производительность»)
- [x] P2-12: Настраиваемые колонки таблицы (диалог «Колонки» с чекбоксами)

**Итого закрыто:** 70+ дефектов. Остались частично: H-05 (hit-зоны тач), S-05 (aria-describedby — нет API Fyne). Нереализуемо в Fyne v2.7.1: H-04, P2-14, P2-2 tooltip, P2-13 анимации.

### Этап E: Аудит и security hardening (2026-09-23)
- [x] E0 Regression `internal/topology` — исправлен (48/48 пакетов green)
- [x] E1 Очистка репозитория: удалена `internal/legacy/` (14 файлов мусора)
- [x] E2 Аудит документации: `docs/audit/01–11` + `AUDIT_REPORT.md`
- [x] E5 Coverage: scanner 84.7%, topology 88.3%, apperror 98.4%, commands 97.4%
- [x] P0-1 Bearer Token auth middleware для REST API (+ 6 тестов)
- [x] P0-2 remote-exec: dry-run **по умолчанию** (`--execute` + `--consent I_UNDERSTAND`)
- [x] P0-3 device-control: reboot требует `--confirm I_UNDERSTAND` (проверка и в сервисе)
- [x] P1-1 `docs/CLI_REFERENCE.md` — полный справочник CLI-флагов
- [x] P1-2 `CONTRIBUTING.md`: trunk-based branching + Conventional Commits + CODEOWNERS
- [x] P1-3 `.github/CODEOWNERS` — карта ответственности
- [x] P1-5 Унификация `CHANGELOG.md` (дубликат `docs/CHANGELOG.md` удалён)
- [x] P1-6 `QUICKSTART_WINDOWS_BUILD.md` перенесён в `docs/`
- [x] P1-7 Объединение `ROADMAP.md` + `IMPLEMENTATION_PLAN.md` в этот документ

## Текущий план

- **Аудит (канонический отчёт):** [../AUDIT_REPORT.md](../AUDIT_REPORT.md)
- **Артефакты аудита:** [audit/README.md](audit/README.md)
- **Единый оптимизированный план:** [UNIFIED_OPTIMIZED_PLAN_2026-09-15.md](UNIFIED_OPTIMIZED_PLAN_2026-09-15.md) — канонический операционный план
- **Финальный план цикла 2026-09-15 (F1–F8):** [FINAL_PLAN_2026-09-15.md](FINAL_PLAN_2026-09-15.md) — F1–F7 выполнены
- **Три плана анализа:** [THREE_PLANS_ANALYSIS_2026-09-15.md](THREE_PLANS_ANALYSIS_2026-09-15.md)
- **План реализации v2.3 (архив):** [archive/2026-09-cycle/IMPLEMENTATION_PLAN_v1.md](archive/2026-09-cycle/IMPLEMENTATION_PLAN_v1.md)

## 🟡 MEDIUM: Текущий приоритет

### M1: Повышение core coverage до 85%+
**Текущее:** scanner 84.7%, api 82.6%, devicecontrol 73.5% | **Цель:** 85%+ | **Оценка:** 4-5 дней

**Что нужно сделать:** дописать тесты для критических пакетов (scanner, api, devicecontrol).

**Критерии завершения:**
- [x] M1 (core coverage ≥ 85%: scanner 88.1%, api 95.2%, devicecontrol 90.8%)

### M2: CI/CD стабилизация
- [x] Lint `golangci-lint run` — 0 замечаний
- [x] Test `go test ./... -short` — 52/52 пакета ok
- [x] `go test -race ./... -short` — 0 FAIL, 0 DATA RACE (2026-09-24)
- [x] Добавить `govulncheck` в CI
- [x] Добавить `docker-compose.yml` + CI-сборка образа

### M3: Улучшение документации
- [x] `docs/CLI_REFERENCE.md`
- [x] `.github/CODEOWNERS`
- [x] `CONTRIBUTING.md` (branching, commits, ответственность)
- [ ] Актуализировать `docs/ARCHITECTURE.md` под v2.3
- [ ] Автогенерация docs (godoc → `docs/dev/`)
- [ ] Обновить `docs/GUI.md`

### M4: Добавить performance benchmarks
- [x] Пакет `internal/benchmark` (замеры сканирования)
- [ ] Бенчмарки для парсинга/экспорта (topology, report)

## 🟢 LOW: По желанию

### L1: UI theme customization ✅ (завершено 2026-10-28, ветка feature/gui-design)
**Текущее:** Light/Dark/System + 7 акцентных пресетов | **Цель:** Пользовательские темы | ✅
- [x] L1.1 Light/Dark/System (реализовано ранее, C-01…C-03)
- [x] L1.2 Кастомные цвета (`internal/gui/theme_custom.go`: произвольный #RRGGBB, вывод акцентных ролей, WCAG-коррекция по варианту темы)
- [x] L1.3 Сохранение настроек темы (Preferences: `gui.theme.accent.custom_hex`, восстановление при старте)
- [x] L1.4 Preview темы (диалог «Предпросмотр тем»: карточки светлого/тёмного вариантов; меню «Акцент → Произвольный цвет…»)

### L2: Plugin system (реальные плагины)
- [x] L2.1 Plugin interface + registry (`internal/plugin`, `internal/scanner/plugin`)
- [x] L2.2 Загрузка плагинов из директории (dynamic loader)
- [x] L2.3 Примеры плагинов (filter, export, alert)
- [x] L2.4 Гайд по созданию плагинов
**Статус:** ✅ L2 завершён (feature/l2-plugin-loader)

### L3: Mobile support — ❌ НЕ ПЛАНИРУЕТСЯ (отменено 2026-09-19)
**Решение:** мобильный GUI не поставляется.

> Задачи L3.1–L3.4 ранее ошибочно отмечались выполненными в
> `PLAN_STABILIZATION_V2.md` (заглушки с TODO были приняты за готовность).
> Фактически `gomobile bind` собирает только Go-библиотеку, а не Fyne-GUI;
> мёртвый код (`mobile_layout.go`, `touch_gestures.go`) и нерабочие скрипты
> (`build-android.*`, `build-ios.sh`) удалены. Если мобильный GUI потребуется —
> оформить отдельным эпиком (~3–5 недель: FyneApp.toml, `fyne package`,
> CI, touch-жесты, тестирование на устройствах).

### L4: Telemetry (опционально)
- [ ] L4.1 Опциональная анонимная телеметрия
- [ ] L4.2 Opt-out + privacy policy
- [ ] L4.3 Error reporting с consent
- [ ] L4.4 Документация телеметрии

## 🔴 SECURITY: Остаточные риски (из аудита)

- [x] REST API: Bearer Token auth (P0-1)
- [x] remote-exec: dry-run по умолчанию (P0-2)
- [x] device-control: confirm для reboot (P0-3)
- [x] REST API: реальный rate-limit + CORS hard-deny (v2.4.1, A1/A2)
- [ ] TLS в remoteexec — строгий режим реализован (`StrictTLS`); остаётся
      сделать строгий режим обязательным для всех транспортов (v2.5)
- [ ] Аудит-лог для всех изменяющих операций (частично; расширение в v2.5)

## 📅 План релизов

### v2.4.1 (Q4 2026) — текущий релиз ✅
**Цель:** release hardening (security + рефакторинг), без новой функциональности.
- A1–A5 (security), B1–B3 (стабильность/декомпозиция), C (docs).
- **Критерии выхода:** ✅ build/vet чисто, 52/52 ok, race 0, golden ok, CI green.

### v2.5.0 (Q1 2027) — следующий
- Расширения E7 (ICMP/UDP/PDF/plugin-probes), event-driven GUI.
- Обязательный строгий TLS remoteexec; полный аудит-лог изменяющих операций.
- Эвристика Diff «тот же IP → Changed» (после B1).

### v2.3.x (Q3 2026) — завершённая серия
**Критерии выхода (выполнены):**
- [x] Coverage core ≥ 85%
- [x] Все CI checks проходят (lint, test, build, govulncheck)
- [x] Документация обновлена
- [x] Нет critical bugs

### v3.0.0 (Q1 2027+)
- Метрики Prometheus + structured logging
- Мультиплатформенное развёртывание (Docker, systemd)

## 🔌 План развития плагинов (отдельная задача после релиза)

> База уже есть: система плагинов L2 (`internal/plugin`, `internal/scanner/plugin`,
> dynamic loader, примеры filter/export/alert) завершена. Ниже — план **реальных
> прикладных плагинов** поверх неё. Это отдельный эпик **после релиза** (не входит
> в v2.4.1/v2.5.0), на развитие проекта.

### Категория 1: Обнаружение и идентификация (Discovery & Fingerprinting)

| Плагин | Назначение | Польза |
|---|---|---|
| ICMP/UDP Prober | Активные методы обнаружения хостов помимо TCP-пробинга (ICMP ping, UDP-пробинг) | Универсальность: устройства без TCP-ответа часто отвечают на ICMP/UDP; заявленная цель E7 |
| SNMP Scanner | Опрос по SNMP (sysDescr, uptime, интерфейсы) | Стандарт управления оборудованием; критичные данные о конфигурации/state в корпоративных сетях |
| mDNS/Bonjour Resolver | Обнаружение устройств/сервисов через multicast DNS | IoT, принтеры, Apple-техника, медиа-серверы; пассивное обнаружение без заметного трафика |
| DHCP Sniffer | Пассивное прослушивание DHCP-трафика | Обнаружение устройств в момент подключения, даже если они не отвечают на активные запросы |

### Категория 2: Безопасность и оценка уязвимостей (Security & Vulnerability Assessment)

| Плагин | Назначение | Польза |
|---|---|---|
| CVE Lookup (NVD) | Сопоставление сервисов/версий с CVE из NIST NVD (кэш + офлайн-режим) | Ключевая функция современного сканера: не просто порты, а оценка опасности |
| Shodan Integration | Пассивная разведка через API Shodan (геолокация, провайдер, vulns) | Обогащение результатов без доп. пакетов в сеть; скрытность и контекст |
| Risk Signature Engine | Проверка баннеров/ответов по сигнатурам риска (устаревшие версии, небезопасные конфиги) | Развитие `--risk-signatures` в подключаемые сигнатуры (аналог NSE vuln) |
| Auth Checker (Brute-force) | Проверка устойчивости паролей (SSH/FTP/HTTP Basic) по словарям | Аудит политик аутентификации; свои словари и лимит попыток |

### Категория 3: Интеграция и уведомления (Integration & Notification)

| Плагин | Назначение | Польза |
|---|---|---|
| Exporter (JSON/CSV/SARIF) | Экспорт результатов в структурированные форматы | SARIF для GitHub Code Scanning / DevSecOps CI/CD |
| Webhook/Apprise Notifier | Уведомления о завершении/новых/подозрительных устройствах (Slack, Telegram, Discord) | События в сети в реальном времени |
| Home Assistant Publisher | Публикация устройств/статуса в Home Assistant (MQTT/REST) | Автоматизация умного дома; авто-сущности для новых устройств |

### Категория 4: Управление и автоматизация (Management & Automation)

| Плагин | Назначение | Польза |
|---|---|---|
| Remote Exec | Выполнение команд на удалённых хостах (SSH) в рамках/после скана | Развитие MVP P3; гибкая policy-безопасность; сбор конфигов/обновление агентов |
| Scheduler/Daemon | Запуск скана по расписанию (cron) в фоновом режиме | Непрерывный мониторинг вместо разового использования; задел `daemon/` |

### Фазировка (после релиза)

- **Фаза A (Discovery):** ICMP/UDP Prober, SNMP Scanner, mDNS, DHCP Sniffer.
- **Фаза B (Security):** CVE Lookup (NVD), Risk Signature Engine, Shodan, Auth Checker.
- **Фаза C (Integration):** Exporter (JSON/CSV/SARIF), Webhook/Apprise, Home Assistant.
- **Фаза D (Automation):** Remote Exec (policy), Scheduler/Daemon (cron).

**Критерии приёмки плагина:** соответствие интерфейсу L2, unit-тесты, безопасность
(по умолчанию безопасные настройки, dry-run/policy для активных методов), запись в
`CHANGELOG`, обновление `docs/PLUGINS.md`.

## 📋 Метрики качества

### Code Coverage (2026-10-30)
| Пакет | Coverage | Цель |
|-------|----------|------|
| scanner | 88.1% | ≥85% ✅ |
| topology | 88.3% | ≥80% ✅ |
| apperror | 98.4% | ≥90% ✅ |
| commands | 97.4% | ≥90% ✅ |
| api | 95.2% | ≥85% ✅ |
| devicecontrol | 90.8% | ≥85% ✅ |

### Performance
- CLI размер: ~60.6 MB
- GUI размер: ~58.5 MB
- Планируется: ldflags `-s -w` + upx для уменьшения

### Code Quality
- `go build ./...` — чисто
- `golangci-lint run` — 0 замечаний
- `go test ./... -short` — 48/48 ok

## 🔄 Процесс разработки

Ветвление и коммиты — см. [../CONTRIBUTING.md](../CONTRIBUTING.md) (trunk-based, Conventional Commits).

### 1. Planning
Еженедельный обзор roadmap; новые задачи — только в этот документ.

### 2. Development
Короткие PR в `main` (trunk-based), Conventional Commits.

### 3. Review
Обязательный review по [CODEOWNERS](../.github/CODEOWNERS), CI green (lint, test, build).

### 4. Release
Тег `vX.Y.Z`, обновление [../CHANGELOG.md](../CHANGELOG.md), артефакты в `build/`.

## 📝 Notes

### Зависимости между задачами
- M1 (coverage) не зависит от E6 (интеграция слоя).
- E6 (eventbus/configvalidation) требует стабильного core (M1).

### Риски
- Рост связанности при интеграции eventbus → mitigation: событийный контракт в `internal/contracts`.
- Coverage GUI остаётся низким → приоритет на бизнес-логику (controller), а не UI-инициализацию.

## Ссылки

- Структура проекта: [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md)
- Архитектура: [ARCHITECTURE.md](ARCHITECTURE.md)
- Техническая документация: [TECHNICAL.md](TECHNICAL.md)
- Руководство пользователя: [USER_GUIDE.md](USER_GUIDE.md)
- CLI-справочник: [CLI_REFERENCE.md](CLI_REFERENCE.md)
- История изменений: [../CHANGELOG.md](../CHANGELOG.md)
- Архив завершённых документов: [archive/](archive/)

## Maintenance rules

- Обновлять этот файл при изменениях структуры roadmap и плана.
- Единственный актуальный операционный план — `UNIFIED_OPTIMIZED_PLAN_2026-09-15.md`; новые датированные этапы добавлять только туда.
- Завершённые планы и отчёты перемещать в `docs/archive/<YYYY-MM-cycle>/` и обновлять ссылки.
- Не создавать дублирующих индексных документов — индекс навигации ведётся в [README.md](README.md).
