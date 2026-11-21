# Roadmap

Этот файл — **каноническая точка входа** в roadmap проекта и план реализации.
Он объединяет ранее раздельные `ROADMAP.md` и `IMPLEMENTATION_PLAN.md`
(объединение выполнено 2026-09-23; старый план → [archive/2026-09-cycle/IMPLEMENTATION_PLAN_v1.md](archive/2026-09-cycle/IMPLEMENTATION_PLAN_v1.md)).

## Текущее состояние проекта

**Версия:** v2.4.0 (released 2026-10-20)
**Базовый функционал:** ✅ 100% (13/13 задач)
**v2.1 / v2.2 backlogs:** ✅ выполнены
**Архитектурный слой v2.3 (C1–C7):** ✅ пакеты реализованы с тестами; ✅ интеграция в приложения
**GUI UX-аудит:** ✅ Все P0/P1/P2-дефекты закрыты (см. [UX_AUDIT.md](UX_AUDIT.md))
**GUI responsive layout 14–34" + fullscreen:** ✅ в ветке `feature/gui-responsive-layout-14-34` (8 коммитов, см. этап ниже)
**Тесты:** ✅ 52 пакета ok (`go test ./... -cover`, прогон 2026-10-20)
**Coverage:** scanner 88.1%; api 95.2%; devicecontrol 90.8%; topology 88.3%; apperror 98.4%; commands 97.4%
**Race detector:** ✅ `go test -race ./... -short` — 0 FAIL, 0 DATA RACE (2026-10-20; гонки M2 устранены)
**Дата обновления:** 2026-11-19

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

### Этап GUI: Responsive layout 14–34" + fullscreen (2026-11-14..19) ✅

Ветка `feature/gui-responsive-layout-14-34` (8 коммитов, `0bf8c23..d5c5405`).

- [x] Адаптивные профили макета `compact / normal / wide / ultrawide / fullscreen` по ширине канвы и соотношению сторон (`detectLayoutProfile`, `applyResponsiveLayout`) — 14"…34" включая 21:9.
- [x] `internal/gui/content_layout.go`: коридор `maxWidthLayout` (2400 лог. px) — на ultrawide контент центрируется, а не растягивается.
- [x] Fullscreen переведён на нативный `fyne.Window.SetFullScreen` (GLFW `SetMonitor`) вместо borderless-трюка с `SetWindowPos`: прямой резайз в обход GLFW рассогласовывал viewport и координаты мыши.
- [x] `refreshMenuBar()` не вызывает `SetMainMenu` в fullscreen — перестройка menu-overlay посреди GLFW-перехода monitor→window избыточна; меню переставляется при выходе из fullscreen.
- [x] Кнопка «Полный экран» доступна всегда: `refreshWidgets()` безусловно показывает тулбар, `StopScan` больше его не скрывает.
- [x] Выход из fullscreen восстанавливает размер и центрирует окно внутри рабочей области монитора.
- [x] Watcher (500 мс) сверяет состояние с оконным менеджером через `platform.IsBorderlessFullscreen` (совместим с нативным fullscreen: GLFW тоже снимает `WS_CAPTION`).
- [x] `internal/platform`: `ClientRect` (`GetClientRect`), `MonitorFullRectForWindow`, `SetWindowPos`, чтение/запись стиля окна — для диагностики и borderless-хелперов.
- [x] Диагностика геометрии окна, off по умолчанию: `NS_GEOM_LOG` (дамп canvas/client/monitor rect и scale каждые 200 мс) и `NS_GEOM_CYCLE` (автоцикл 4 переключений fullscreen) — `internal/gui/geom_logger.go`.
- [x] Прогресс сканирования портов: probe-based монотонная шкала (`ab623a8`), локализованные этапы (`Ping/Хосты → Ports/Порты → Complete/Готово`).
- [x] Скорость портового скана: `portProbeTimeoutMax` 500→200 мс, `globalPortProbeBudget` 512→1024, `maxPerHostPortThreads` 64→128, расчёт потоков по фактическому числу alive-хостов.
- [x] Состояние кнопок при старте/остановке скана (`ScanButton.Disable()` / `StopButton.Enable()`).
- [x] Диалог «Все порты (N)» с таблицей порт/протокол/состояние/сервис/версия/баннер; усечение подписей чипов портов (`portChipMaxLabelRunes = 26`) против наложения текста.

**Критерии завершения:** `go build ./...` и `go vet` чисто; `go test ./internal/gui ./internal/gui/controller -short` ok; 4 полных цикла fullscreen через `NS_GEOM_CYCLE` — `canvas.size` равен `GetClientRect` в обоих режимах, `scale` стабилен, окно возвращается внутрь рабочей области; без env-переменных диагностика молчит.

**Открытые хвосты этапа (не блокирующие):**
- [ ] Empty-состояние результатов при очень узкой колонке: подпись сворачивается в вертикальный столбик букв (дефект `buildResultsEmptyState` / `GridWrap`+`VBox`, к fullscreen не относится).
- [ ] Портретный второй монитор (рабочая область уходит в отрицательный Y) — математика `CenterOnScreen` требует проверки.

**Итого закрыто:** 70+ дефектов аудита + 16 пунктов этапа responsive layout/fullscreen. Остались частично: H-05 (hit-зоны тач), S-05 (aria-describedby — нет API Fyne). Нереализуемо в Fyne v2.7.1: H-04, P2-14, P2-2 tooltip, P2-13 анимации.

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

### M1: Повышение core coverage до 85%+ ✅ (закрыто 2026-11-19)
**Фактическое:** scanner 88.1%, api 95.2%, devicecontrol 90.8% | **Цель:** 85%+ | ✅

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
- [x] `docs/GUI.md` — актуализирован 2026-11-19 (fullscreen на нативном `SetFullScreen`, этап responsive layout, диагностика `NS_GEOM_LOG`/`NS_GEOM_CYCLE`, `platform.ClientRect`)
- [x] `docs/ARCHITECTURE.md` — приведён к v2.3/v2.4 (eventbus, cobra-CLI, plugin layer) 2026-11-19
- [ ] Автогенерация docs (godoc → `docs/dev/`)

### M4: Добавить performance benchmarks
- [x] Пакет `internal/benchmark` (замеры сканирования)
- [x] Бенчмарки парсинга/экспорта: `internal/benchmark/topology_report_bench_test.go` (BuildTopology 10/100/1000, ToJSON, SaveGraphML, ToText/ToDOT, RenderScanHTML), `internal/topology/benchmarks_test.go`, `internal/report/bench_test.go` (HTML/Security/PDF)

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
- [x] L4.1 Опциональная анонимная телеметрия — `internal/telemetry` (очередь событий, `SetEnabled`/`IsEnabled`, стата `GetStats`, race-clean тесты)
- [x] L4.2 Opt-out — переключатель в GUI (`telemetry_settings.go`), флаг `Enabled` в конфиге, ключ Preferences `telemetry.enabled`
- [ ] L4.3 Error reporting с consent
- [ ] L4.4 Документация телеметрии (privacy policy, состав собираемых событий)

### E7: Расширения (после релиза v2.3.0) — сводка статуса

| Расширение | Статус | Где |
|---|---|---|
| UDP-скан | ✅ | ветка `feature/p2-udp-scan` (P2-2), `internal/network` UDP prober |
| Event-driven GUI | ✅ | ветка `feature/p2-event-gui` (P2-5), `internal/gui/event_bus.go` |
| Docker-доставка | ✅ | ветка `feature/p3-docker` (P3-1), `Dockerfile` multi-stage + `docker-compose.yml` |
| systemd unit | ✅ | ветка `feature/p3-daemon` (P3-2) |
| Strict TLS в remote-exec | ✅ | ветка `feature/p1-tls-remoteexec` (P1-1), `MinVersion: TLS1.2`, `InsecureSkipVerify=false` по умолчанию |
| Audit-log (JSONL) | ✅ | ветка `feature/p1-audit-log` (P1-2), `internal/audit` |
| plugin-probes | ✅ | `internal/scanner/plugin/builtin_probes.go` (`ServiceProbe`) |
| Prometheus метрики | ✅ | `internal/metrics` (Registry/Counter/Gauge/Histogram, exposition) |
| hostlist importer | 🟡 код есть, в CLI/GUI не подключён | `internal/network/hostlist_importer.go` (TXT/CSV/JSON) |
| PDF-отчёты | 🟡 только отдельная утилита | `cmd/md2pdf` (markdown→PDF), не встроено в `scan`/GUI |
| ICMP ping → docs/тесты | 🟡 | `internal/network` prober, документация неполная |

## 🔴 SECURITY: Остаточные риски (из аудита)

- [x] REST API: Bearer Token auth (P0-1)
- [x] remote-exec: dry-run по умолчанию (P0-2)
- [x] device-control: confirm для reboot (P0-3)
- [x] TLS strict в remote-exec: `MinVersion: TLS1.2`, `InsecureSkipVerify=false` по умолчанию (P1-1)
- [ ] Audit-log для всех изменяющих операций (сейчас только remote-exec, device-control — нет)

## 📅 План релизов

### v2.3.x (Q3 2026) — текущая серия
**Входящие задачи:**
- M1 (core coverage 85%+)
- M2 (govulncheck, docker-compose)
- M3 (ARCHITECTURE.md, автогенерация docs, GUI.md)

**Критерии выхода:**
- [ ] Coverage core ≥ 85%
- [ ] Все CI checks проходят (lint, test, build, govulncheck)
- [ ] Документация обновлена
- [ ] Нет critical bugs

### v2.4.0 (Q4 2026)
**Цель:** Интеграция архитектурного слоя v2.3
- [x] E6: eventbus в scan-цикл (`internal/eventbus` → `builder.Container.WithEventBus`)
- [x] E6: configvalidation в CLI startup (`internal/configvalidation`)
- [x] Event-driven GUI через eventbus (P2-5)
- [x] E7: UDP-скан (P2-2), plugin-probes, Docker (P3-1), systemd (P3-2), strict TLS (P1-1)
- [ ] E7: hostlist importer подключён в CLI/GUI (в коде есть, не интегрирован)
- [ ] E7: PDF-отчёты встроены в `scan`/GUI (сейчас только `cmd/md2pdf`)
- [ ] SECURITY: audit-log для всех изменяющих операций (device-control, export)

### v3.0.0 (Q1 2027)
- Метрики Prometheus + structured logging
- Мультиплатформенное развёртывание (Docker, systemd)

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
- GUI размер: ~33.9 MB (`ldflags -s -w`)
- Бенчмарки: 100+ функций (`internal/benchmark/`, `internal/scanner/benchmarks_test.go`, `internal/topology/benchmarks_test.go`, `internal/report/bench_test.go`)

### Code Quality
- `go build ./...` — чисто
- `golangci-lint run` — 0 замечаний
- `go test ./... -short` — 52/52 ok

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
