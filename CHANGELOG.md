# Changelog

Все значимые изменения в проекте Network Scanner будут документироваться в этом файле.

Формат основан на [Keep a Changelog](https://keepachangelog.com/ru/1.0.0/),
и проект придерживается [Semantic Versioning](https://semver.org/lang/ru/).

## [Unreleased]

### Fixed
- **Fullscreen off-screen / смещение курсора (GUI):** окно после перехода в полный
  экран могло уходить за границы монитора и/или курсор смещался по вертикали.
  Выравнивание — scale-безопасным `CenterOnScreen`; для пересчёта масштаба канвы
  (Fyne v2.7.1 вызывает `detectScale` только в `processMoved`) добавлен
  `forceScaleRefresh` — сдвиг окна на 1px и обратно без изменения размера
  (`window_mode.go`).
- **Автосохранение инвентаря:** `saveInventorySnapshotFromResults` вызывался
  только из тестов, поэтому БД `inventory/network_inventory.db` оставалась пустой
  после скана. Теперь снапшот сохраняется при завершении сканирования
  (`scan_observer.go`, если включено «Автосохранять снапшот»).

### Added
- **Дизайн-токены GUI (RD-DS-01/02/03):** в `internal/gui/theme_tokens.go`
  добавлена шкала отступов (`SpacingXXS…SpacingXXL`, 4-базовая), радиусов
  (`RadiusSM/MD/LG/Pill`) и типографическая лестница
  (`TextCaption/TextBody/TextSubhead/TextHeading`) с хелперами `pad`/`radius`.
  Пилотное применение — `scan_ui.go` (размеры `canvas.Text` через токены).
  План редизайна и реестр ID — `docs/GUI_REDESIGN_PLAN.md`.
- **Отмена скана из статус-бара (RD-FBK-03):** кнопка «Отмена» в зоне прогресса
  статус-бара; включается на старте скана, выключается на всех терминальных
  событиях (`init_ui.go`, `event_bus.go`, `scan_observer.go`).
- **Действие в idle-состоянии результатов (RD-FBK-02):** пустой экран ожидания
  получил кнопку «Запустить сканирование» (`results_view_render.go`).
- **Онбординг первого запуска (RD-ONB-01):** одноразовый баннер «Быстрый старт»
  (`onboarding.go`, pref `scan.ui.onboarding_dismissed`).

### Documentation
- **План редизайна GUI:** `docs/GUI_REDESIGN_PLAN.md` — реестр остаточных
  дефектов с ID (`RD-*`) в стиле `GUI_DESIGN_RECOMMENDATIONS.md`, поэтапный
  план и верификация статуса по коду v2.4.1.
- **План развития плагинов:** в `docs/ROADMAP.md` добавлен раздел «План развития
  плагинов» (4 категории: Discovery, Security, Integration, Automation) как
  отдельный пост-релизный эпик поверх системы плагинов L2.

## [2.4.1] — 2026-12-07

Релиз-доводка (patch): security-хардненинг и рефакторинг без изменения
публичного API и CLI-контрактов. План — в `docs/ROADMAP.md` (раздел «План релизов»).

### Security
- **REST API rate-limit (A1):** `rateLimitMiddleware` больше не заглушка —
  реализован реальный per-IP лимит (fixed window, 1 с) с `429 Too Many
  Requests` и заголовком `Retry-After`. Лимит задаётся
  `Config.RateLimitPerSecond` (по умолчанию 10). Учтён `X-Forwarded-For`/
  `X-Real-IP`.
- **CORS hard-deny (A2):** для origin вне `AllowedOrigins` заголовок
  `Access-Control-Allow-Origin` больше не подменяется на wildcard `*` —
  CORS-заголовки не выставляются, браузер блокирует ответ. Wildcard
  применяется только при явном `"*"` в конфигурации.
- **redact (A4):** расширено покрытие секретов — JSON-поля
  (`"token": "..."`), флаги `--token=...`/`--secret ...`, `access_key`,
  `client_secret`; сужен короткий флаг `-p` (не задевает соседние флаги и
  обычный текст).
- **eventbus (A3):** panic в обработчике события логируется через стандартный
  логгер (работает в release-сборке); ранее подавлялся молча.
- **SECURITY.md (A5):** обновлена таблица поддерживаемых версий (2.4.x) и
  добавлен раздел «Остаточные риски (v2.4.1)».

### Changed / Internal
- **Декомпозиция scanner.go (B2):** ARP-функции вынесены в
  `internal/scanner/arp.go` (тот же пакет `scanner`, без изменения сигнатур и
  поведения). Снижен размер `scanner.go` и риск регрессий.
- **Документация (B1, C1):** в `docs/TECHNICAL.md` добавлена семантика
  `Store.Diff` (ключи `mac:`/`ip:`, поведение при смене MAC); актуализирован
  `docs/ARCHITECTURE.md`.

### Verification
- `go build ./...` — чисто; `go vet ./...` — чисто.
- `go test ./... -short` — 52/52 пакета ok.
- `go test -race ./internal/scanner/ ./internal/eventbus/ ./internal/redact/` —
  0 FAIL, 0 DATA RACE.
- Golden-тесты `internal/display` — ok.

### Dependencies / Security (v2.4.1)
- **Устранены уязвимости (govulncheck → 0 вызываемых):**
  - `golang.org/x/image` v0.24.0 → v0.43.0 (GO-2026-5066/5062/5032/4815, tiff).
  - `github.com/yuin/goldmark` v1.7.8 → v1.7.17 (GO-2026-5320, XSS).
  - `golang.org/x/text` v0.34.0 → v0.38.0 (транзитивно, заодно выровнен).
- **Выравнивание go.mod:** `go mod tidy` — `golang.org/x/text` перенесён в
  блок `// indirect` (был ошибочно в основном блоке).

### Tooling
- **golangci-lint v2:** `.golangci.yml` мигрирован на схему `version: "2"`
  (стандартные пресеты исключений, `staticcheck` без QF*/ST*, `gosec`-исключения
  перенесены). Устранён локальный конфликт тулчейна (Go 1.25/1.26 + Fyne):
  линтер собран локальным Go 1.26, CI lint-job обновлён до
  `golangci/golangci-lint-action@v7` + `version: v2.15.0` + `go-version: '1.26'`.
  Итог: `golangci-lint run ./...` — **0 issues**.
- **Правки под v2-линтер:** errcheck на `<-chan error` (network/arp/scanner),
  type-assertions (app/json-exporter), ineffassign (scan_controller),
  S1016 (win32 Rect), точечные `//nolint:gosec` с обоснованием
  (G115/G602/G703/G706), удалён мёртвый `showPluginErrorsDialog`.

### 2026-11-12: GUI-аудит D-06/N-09/N-03/N-04/S-05 + инфраструктура (docs)

- **D-06 docs/GUI.md:** полная пересборка структуры по `git ls-files` (убран дубль `topology_interactive_map.go`, тестовые файлы; добавлены `controller/` (10 файлов) и `errors/` (3); версия док-та 2.4.1, дата 2026-11-10); gofmt `event_bus*.go`.
- **N-09 локализация:** `inventory_view.go` («Снимок A/B:», 2 ошибки), `init_ui.go` («Уверенность:», «Таймаут (сек):», «Хопы Traceroute:», «DNS-резолвер:», «Мин. серьёзность аудита:», «Операции:»).
- **N-03/N-04:** убран висячий `widget.NewSeparator()` и дублирующая кнопка «Сброс UI»; единая лексика «Сброс панелей» (тулбар + меню + Ctrl+Shift+L).
- **S-05:** новый `setStatusError()` (маркер «✗ », авто-возврат через 4 с) в `status_feedback.go`; `showFieldErrorDelayed` дублирует ошибку валидации в статус-бар (WCAG 3.3.1); новый `scan_validation_ui_test.go` (9 тестов).
- **Merge:** `feature/gui-design` → main `--no-ff` (merge commit `edc54d8`, 13 файлов, +501/−295).
- **Инфраструктура (docs):** перенос `SECURITY.md`, `.dockerignore`, GitHub-шаблонов (`ISSUE_TEMPLATE/`, `PULL_REQUEST_TEMPLATE.md`) из `feature/v2.3.0-plan-continuation`; пересборка `docs/dev/BRANCH_PURPOSE.md` и `docs/dev/RULESETS.md` под актуальные CI-workflow'ы `go.yml`/`release.yml`; добавлены ссылки в `docs/dev/README.md`.

### 2026-11-07: GUI — меню «Плагины» (L2) + аудит check-gui (P4-доп)

- **L2 GUI-меню «Плагины»:** пункт «Плагины» в главном меню; список из `plugin.Loader.Statuses()` с `Checked`-флагом; вкл/выкл через редактирование `plugin.json` (манифест); подменю «Ошибки загрузки» (`LoadError.Error()`); подменю «Каталоги поиска» (`Dirs()`); кнопка «Обновить список» (`Reload()`); `pluginLoader` инициализируется через `NewPluginLoaderFromEnv()`.
- **P4-доп аудит check-gui (point a):** переписан чек «зашитые vs вычисляемые» `color.RGBA{}`; читает файл целиком, вырезает блочные/строчные комментарии, FAIL только для keyed-литералов (`R: 0x12`) и позиционных (`255, 0, 0, 255`); комментарии, `color.RGBA{}`, `byte(r)`, `mix(c.R)` — пропуск; синхронизирована формулировка §13 в `docs/GUI_DESIGN_RECOMMENDATIONS.md` и шапке `theme_tokens.go`.

### 2026-10-30: HTTPS API + remote-exec audit log (P4-security)

- **HTTPS API:** флаги `--api-tls-cert`/`--api-tls-key` (оба обязательны или оба пусты); TLS 1.2+; opt-in; `internal/api/config.go` (`TLSCertFile`/`TLSKeyFile`); `cmd/network-scanner/api_flags.go` (`resolveAPIFlags`); `main.go`/`main_unix.go`; `api_flags_test.go` (7 PASS).
- **remote-exec `--audit-log`:** `recordRemoteExecAudit` (`cmd/network-scanner/cmd/remote_exec.go`) — пишет dry-run/success/fail в указанный файл; раньше флаг был декоративным (только печатал путь); `remote_exec_audit_test.go` (5 PASS).

### 2026-10-30: Plugin system (L2.2–L2.4) + Prometheus метрики (P3)

- **L2.2 Plugin loader:** `internal/plugin/manifest.go` — LoadManifest/SaveManifest, валидация, path traversal защита; `internal/plugin/loader.go` — SearchPaths (env + defaults), LoadAll, WatchForChanges с рекурсивной подписью
- **CLI:** `network-scanner plugins list` — таблица статусов (загружен/выключен/ошибка)
- **L2.3 Примеры плагинов:** onlyup (filter: только open-порты), json-exporter (JSON Lines), alert-report (critical ports 21/22/23/80/443/445/3389)
- **L2.4 Гайд:** `examples/plugins/README.md` — структура, сборка, NETWORK_SCANNER_PLUGINS_DIR, ограничения
- **P3 Prometheus метрики:** `internal/metrics/` — Registry, Counter, Gauge, Histogram с бакетами, WriteTo (Prometheus exposition format), HTTPRequest middleware, InitMetrics (10+ метрик), тесты race-clean
- **ROADMAP:** M1 закрыт (scanner 88.1%, api 95.2%, devicecontrol 90.8%); L1/L2 отмечены ✅

### 2026-10-30: GUI — кастомные темы (L1)

- **`theme_custom.go`:** произвольный `#RRGGBB`, WCAG-коррекция по variant (`adjustAccentForVariant`: тёмная → minLum 0.35, светлая → maxLum 0.65), `deriveAccentVariant` для всех ролей
- **`theme_custom_ui.go`:** `previewSwatch`, `themePreviewContent` (карточки light/dark), диалоги «Произвольный цвет…», «Предпросмотр тем…»
- **`theme_selector.go`:** меню «Акцент → Произвольный цвет…», `applyCustomAccentHex`, `customAccentName = "Custom"`
- **Preferences:** `gui.theme.accent.custom_hex`, сохранение/восстановление при старте
- **16 тестов:** hex-валидация, парсинг, нормализация, blend, luminance, WCAG-контраст, коррекция по variant, Preferences
- **cleanup:** удалены мёртвые поля из `app.go`, `status_feedback.go`, `theme_tokens.go`, `topology_layout.go`
- **Проверки:** `go build ./...` чисто; `go test ./internal/gui/...` ok; `golangci-lint run ./internal/gui/...` 0 замечаний

### 2026-10-20: GUI — финализация UX-аудита (P2-11)

- **Настройки сканирования в диалоге (P2-11):**
  - `settings_dialog.go` — диалог с табами «Пресеты и профиль» / «Производительность», открывается кнопкой «Настройки сканирования» на панели или хоткеем `Ctrl+,`.
  - Панель сканирования упрощена: только основное (сеть, порты, запуск) + кнопка настроек. Accordion удалён.
  - Пункт меню «Инструменты → Настройки сканирования...» добавлен.
  - Все preference keys сохранены — настройки совместимы с предыдущими версиями.
- **Закрыт последний открытый пункт аудита GUI (P2-11).** Все P0, P1, P2-дефекты из `GUI_DESIGN_RECOMMENDATIONS.md` закрыты или признаны нереализуемыми в Fyne v2.7.1.
- **Проверки:** `go build ./...` чисто; `go vet ./...` чисто; `go test ./internal/gui/...` — все ok (~17.5s).

### 2026-10-19: GUI — контраст валидации, колонки таблицы, статус-бар (C-12, N-07, P2-1, P2-10, P2-12)

- **Контраст ошибки валидации (C-12):** `themeColorError()` читает `tokLightError`/`tokDarkError` напрямую (6.54:1 / 7.19:1) вместо Fyne `theme.ColorNameError` (3.26:1 на белом) — теперь соответствует WCAG AA.
- **Центральный блок статус-бара (N-07):** прогресс `37/254 · 15% · осталось 00:41` (`scanProgressCompact`) через `setScanProgress`; очищается при завершении/ошибке/остановке/таймауте скана.
- **Настраиваемые колонки таблицы (P2-12):**
  - `results_columns.go` — чекбоксы видимости колонок, диалог «Видимые колонки», CSV-сохранение в preferences (`scan.results_visible_cols`).
  - `buildTableView` учитывает `resultsVisibleCols` — фильтрует заголовки и ширины; минимум 1 колонка (IP) всегда видна.
  - Кнопка «Колонки» в панели сортировки результатов.
  - Тесты: `TestVisibleColCount_*`, `TestVisibleColIndices`, `TestResultsTableHeadersFiltered`, `TestResultsTableColumnWidthsFiltered`, `TestColumnDefs`.
- **Карточка-секция (P2-1):** `buildToolCard` использует `widget.NewCard` — surface-фон и рамка из токенов `ModernTheme.Color()` (ColorNameButton → surface, ColorNameInputBorder → borderStrong).
- **Фокус-индикатор (P2-10):** `ColorNameFocus` → `p.primary` в `ModernTheme.Color()` — 2 px outline акцентным цветом при фокусе.
- **Проверки:** `go build ./...` чисто; `go vet ./internal/gui/...` чисто; `go test ./internal/gui/...` — все ok (~17.5s).

### 2026-10-18: GUI — зум и слоистая раскладка карты топологии (H-07, H-08)

- **Зум и панорама интерактивной карты (H-07):**
  - `topologyViewport` — слой ввода (scrollable widget), перехватывает колесо мыши и drag-события.
  - Колесо → зум ±1.2×, диапазон 35%–300% (`topoZoomMin=0.35`, `topoZoomMax=3.0`).
  - Drag → панорама с ограничением ±60% размера мира (`topoPanClampRatio=0.6`).
  - Кнопки «+ / − / Сброс карты» в карточке «Интерактивная карта».
  - Scroll-контейнер с динамическим `SetMinSize(worldSize)` — скроллбары появляются при зуме >100%.
  - Hit-зоны узлов/связей масштабируются с zoom (минимум WCAG 2.5.8: 14 px / 12 px).
- **Слоистая раскладка карты (H-08):**
  - Три яруса сверху вниз: ядро (`router`) → дистрибуция (`switch`) → хосты (`host`/`unknown`).
  - Строки внутри яруса центрируются по горизонтали; пустые строки не рисуются.
  - `topologyComputeLayout` — детерминированный порядок узлов в строке (сортировка по ключу).
  - `topologyApplyView` — масштабирование + смещение перед отрисовкой, без накопления ошибки.
- **Центральный блок статус-бара — прогресс N/M и ETA (N-07/P2-9):**
  - Статус-бар: слева — статус/тост, **центр — прогресс** `37/254 · 15% · осталось 00:41`, справа — профиль макета.
  - `scanProgressCompact` — компактная строка без маркеров; очищается при завершении/ошибке/остановке/таймауте скана.
- **Тесты:** `TestClampTopologyZoom`, `TestTopologyZoomBy`, `TestClampTopologyPan`, `TestTopoHitNodeRadius`, `TestTopoLinkHitWidth`, `TestTopologyNodeLayer`, `TestTopologyComputeLayout`, `TestTopologyApplyView`, `TestScanProgressCompact_Format`, `TestScanProgressCompact_EmptyWhenNoProgress`, `TestScanProgressCompact_IncludesETAWhenAvailable`.
- **Проверки:** `go build ./...` чисто; `go vet ./internal/gui/...` чисто; `go test ./internal/gui/...` — все ok (~17.5s).

### 2026-10-17: GUI — обратная связь карты, мёртвый код, локализация фильтров (P2)

- **Обратная связь клика по карте (H-09):** `selectHostByTopologyDevice` показывает тост «Хост … выбран на карте — детали в разделе «Детали хоста»», выбор не молчит при активной другой вкладке.
- **Унификация лексики (N-04):** пункт меню «Вид» → «Сброс панелей (Ctrl+Shift+L)» совпадает с кнопкой тулбара.
- **Удалён мёртвый код (D-02, R-10):** `ModernTheme.Variant()` не входит в `fyne.Theme` и не вызывался; цепочка `hostDetailsMarkdown` → `primeHostDetailsCache` → `prefetchHostDetailsNearby` мертва (рендер через `buildHostDetailsSections`).
- **Локализация подписей фильтров (N-09):** чекбоксы быстрых фильтров типов — «Сетевое устройство», «Компьютер», «Сервер», «Неизвестно»; плейсхолдеры инвентаря — «Снимок A/B».
- **Документация:** `USER_GUIDE.md` — подрежимы и раздел деталей на русском.
- **Проверки:** `go build ./...` чисто; `go test ./internal/gui/... ./internal/gui/controller/...` — все ok.

### 2026-10-18: GUI — карта на полную высоту (N-05) и переключатель подрежимов (N-01)

- **Панель управления топологии в правой колонке (N-05):** карточки SNMP / отчётов / карты перемещены с верхней части вкладки «Топология» в правую колонку (`HSplit`). Карта и текстовый вывод занимают всю доступную высоту (критерий аудита: ≥50% на 1366×768).
- **Адаптивная ширина панели:** `results_view_layout.go` устанавливает `SetMinSize(width, 0)` для `topologyControlsScroll` вместо высоты — compact 220, normal 280, wide 320.
- **Переключатель подрежимов в шапке (N-01):** RadioGroup «Устройства / Безопасность / Инвентарь» перемещён в заголовок области результатов (сразу под заголовком и над фильтром), всегда виден в том числе в режиме Inventory (раньше был ниже диагностик и фильтров).
- **Ctrl+Shift+D:** горячая клавиша для раздела «Устройства»; F1-справка приведена к трём однообразным комбинациям Ctrl+Shift+D/R/I.
- **Локализация (N-09):** «Inventory DB:» → «БД Inventory:», «режим Inventory» → «режим „Инвентарь“», placeholder фильтра → «Имя/IP/MAC/тип», compact-заголовок «OS» → «ОС». Удалён мёртвый `ModernTheme.Variant()` (D-02), цепочка markdown-кэша (R-10), `createThemeSelector` (D-03).
- **Проверки:** `go build ./...` чисто; `go test ./internal/gui/...` — все ok.

### 2026-10-15: GUI — живые результаты и локализованные состояния (P1)

- **Живые результаты во время скана (R-04 / P1-1):**
  - `renderScanResultsView` при состоянии «сканирование» показывает таблицу/карточки, если данные уже поступили; заглушка «Сканирование выполняется» рисуется только пока хостов нет.
  - `publishLiveResults` (интервал 700 мс) публикует снапшот результатов; адаптивный debounce рендера (100–300 мс) предотвращает «залипание» UI.
- **Единый механизм переходов состояний (N-09):**
  - Файл `internal/gui/results_state.go` — `setResultsState(state, found)` обновляет `a.resultsState` и локализованную подпись `a.resultsStateLabel`.
  - Подписи: «Сканирование выполняется…», «Результаты получены: N устройств», «Сканирование остановлено», «Сканирование прервано по таймауту», «Ожидание сканирования».
  - Контроллер (`controller.ScanActions.SetResultsState`) сообщает о переходах — техническое значение `"stopped"`/`"done"`/`"scanning"` в UI не показывается.
- **Сортировка по клику на заголовке (R-03):** заголовок таблицы — кнопки; клик сортирует, ▲/▼ индикатор показывает режим и направление.
- **Моноширинные технические колонки (T-04):** IP и MAC — `Monospace`.
- **Пустые/ошибочные состояния (S-01):** `buildResultsEmptyState` — иконка + заголовок + пояснение + кнопка действия.
- **Ctrl+Shift+I / Ctrl+Shift+R в справке F1 (D-05):** добавлены в `showShortcutsDialog`.
- **Счётчик строк (R-09):** «Строк: показано X из Y» в шапке результатов.
- **Кэш ячеек без Row (P-03):** ключ `{Col, IP}` — кэш устойчив к пересортировке.
- **Тесты:** `results_state_test.go` — 12 тестов (setResultsState, caption, live-render).
- **Проверки:** `go build ./...` чисто; `go test ./internal/gui/...` — все ok.

### 2026-09-24: M2 — устранение гонок данных (`go test -race` зелёный)

- **`internal/ports` — data race в `formatIANAServiceName` (критично):**
  - Причина: пакетная переменная `titleEn = cases.Title(language.English)` (`golang.org/x/text/cases`) использовалась как shared-трансформер; `cases.Caser` **не безопасен для конкурентного использования** (внутренний `cases.context` мутируется при `Transform`).
  - Проявление: `go test -race ./internal/scanner/` — WARNING: DATA RACE между горутинами `scanHost` → `network.GetServiceName` → `ports.LookupServiceName` → `formatIANAServiceName` при параллельном сканировании подсети (port-scan и UDP-scan пути).
  - Решение: `titleEn`/`cases`/`language` удалены; добавлена чистая функция `titleCaseWord` (капитализация через `unicode`), `formatIANAServiceName` переписана без `defer/recover` (защита от паник x/text больше не нужна), добавлен `TrimSpace` для CSV-имён с пробелами. Поведение существующих подписей сохранено (`SSH`, `HTTP-Alt`, `FTP-Data`, `PostgreSQL`, `Distinct`).
  - Тесты: `TestLookupServiceName_Concurrent` (32 горутины × 200 итераций под `-race`), `TestTitleCaseWord`, `TestFormatIANAServiceName_Whitespace`.
- **`internal/network` — гонка в тесте `TestARPCacheRapidRefresh`:** счётчик вызовов `refreshFunc` читался из теста, а инкрементировался в горутине `RefreshAsync` → переведён на `sync/atomic`.
- **Проверки:** `go build ./...` чисто; `go vet` чисто; `golangci-lint run ./...` — 0 замечаний; `go test ./... -short -race` — **0 FAIL, 0 DATA RACE** (ранее `internal/scanner` падал с `DATA RACE`).
- **Прочее:** `.gitignore` — исключение локального scratch-каталога `/.tmp_race/`.

### 2026-09-23: M1–M3 (покрытие, CI-безопасность, документация) + E6 eventbus

- **M1 — покрытие 85%+ по критичным пакетам:**
  - `internal/scanner` **84.6% → 86.2%**: парсинг ARP-таблиц вынесен в чистые функции `parseLinuxARPOutput` / `parseDarwinARPLine` (+13 тестов в `internal/scanner/arp_parse_test.go`); раньше логика разбора была недостижима в тестах (Linux/Darwin ветки)
  - `internal/api` **83.3% → 87.5%**: исправлен сломанный эндпоинт `GET /api/v1/inventory/{id_a}/diff/{id_b}` (маршрут передавал один `{id}`, а хендлер требовал `id_a` + `id_b` → всегда 400); добавлена поддержка `?id_b=` для обратной совместимости; 4 теста вместо нерабочего, `handleInventoryDiff` 18.8% → ~90%
  - `internal/devicecontrol` **87.8%** (после P0-3), `internal/builder` **100%** (тесты E6), `internal/eventbus` **93.5%**
- **M2 — CI-безопасность:**
  - job `govulncheck` в `.github/workflows/ci.yml` (`go install golang.org/x/vuln/cmd/govulncheck@latest` → `govulncheck ./...`)
  - `Dockerfile`: базовый образ `golang:1.23-alpine` → `golang:1.25-alpine` (соответствие `go.mod`); исправлен `org.opencontainers.image.source`
  - `docker-compose.yml`: удалена deprecated-директива `version`, актуализирован `BUILD_TIME`
- **M3 — документация:**
  - `docs/ARCHITECTURE.md`: раздел «Событийная архитектура (eventbus)» (E6) — подключение, события, гарантии; обновлена структура проекта (eventbus/apperror/commands/configvalidation/plugin/benchmark/telemetry); убран дубль ссылки
  - `scripts/gen-godoc.ps1` / `.sh` — генерация godoc (HTML при наличии `godoc`, иначе текстовый дамп) → `docs/dev/godoc/` (gitignored); `docs/dev/README.md`
  - `docs/GUI.md` обновлён до v2.3.0
- **E6 — интеграция eventbus в scan-цикл:**
  - `scanner.NewService(...)` + `WithEventBus(bus)`; публикуются `scan.started`, `scan.completed` (HostCount/OpenPorts/Duration), `scan.failed` (reason)
  - `builder.Container.WithEventBus(bus)` / `GetEventBus()` — fluent API, публикация opt-in (без шины поведение не меняется)
  - Тесты: `internal/scanner/service_impl_eventbus_test.go` (4) + `internal/builder/container_test.go` (2)
- **CLI:** `--api-token=<token>` и env `NETWORK_SCANNER_API_TOKEN` заполняют `api.Config.AuthToken`; сервер предупреждает, если auth отключён (`cmd/network-scanner/api_token.go`, 6 тестов)
- **Проверки:** `go build ./...` чисто; `go test ./... -short` — **0 FAIL**; кросс-сборка linux/darwin/windows с `CGO_ENABLED=0` чиста

### 2026-09-23: Аудит v2.3.0 + security hardening (P0) + консолидация документации (P1)
- **P0-1 REST API auth:** добавлен `authRequiredMiddleware` (Bearer Token) в `internal/api/router.go` + поле `AuthToken` в `api.Config`. `/health` и `/api/docs` остаются публичными; пустой токен отключает проверку (dev/test). Тесты: `internal/api/auth_middleware_test.go` (6 кейсов)
- **P0-2 remote-exec dry-run по умолчанию:** реальное выполнение включается только `--execute` (синоним `--dry-run=false`), требует `--consent I_UNDERSTAND`; в dry-run consent подставляется автоматически. Тесты: `cmd/network-scanner/cmd/remote_exec_test.go` (6 кейсов)
- **P0-3 device-control confirm:** reboot требует `--confirm I_UNDERSTAND`; проверка дублируется в сервисе (`internal/devicecontrol`), обновлены интеграционные тесты
- **Очистка:** удалена `internal/legacy/` (14 файлов мусора — cov-артефакты, логи, launch-скрипты)
- **P1 документация:**
  - `docs/CLI_REFERENCE.md` — полный справочник CLI-флагов (scan/inventory/remote-exec/device-control/gui/history)
  - `CONTRIBUTING.md` — trunk-based branching, Conventional Commits, код-ревью
  - `.github/CODEOWNERS` — карта ответственности по пакетам
  - `docs/ROADMAP.md` — объединён roadmap + `IMPLEMENTATION_PLAN.md` (старый план → `docs/archive/2026-09-cycle/IMPLEMENTATION_PLAN_v1.md`)
  - `QUICKSTART_WINDOWS_BUILD.md` перенесён в `docs/`
  - Актуализированы ссылки в `README.md`, `docs/{README,ARCHITECTURE,PROJECT_STRUCTURE,TECHNICAL,USER_GUIDE,GUI,PROJECT_PROMPT}.md`
- **Артефакты аудита:** `AUDIT_REPORT.md` + `docs/audit/` (01–11)
- **Проверки:** `go build ./...` чисто; `go test ./... -short` — **48 пакетов ok / 0 FAIL**

### 2026-09-22: Единый cobra-диспатч CLI + рабочие inventory-подкоманды (E7/дедупликация)
- **Удалён legacy-диспатчер:** ручной `switch os.Args[1]` в `ExecuteCLI` (scan.go) заменён делегированием в cobra `rootCmd` — единый слой для `scan/inventory/remote-exec/device-control/gui/version` (принцип дедупликации плана). Удалён мёртвый `printUsage` (заменён cobra-справкой)
- **`inventory list|diff|save` реализованы** (были заглушки «требует integration с builder»):
  - `list [limit]` — позиционный limit в приоритете над `--limit`, валидация числа
  - `diff <idA> <idB>` — базовый вывод + `--history` (формат `store.CompareSnapshotsByName` с port-changes)
  - `save` — реальное сканирование (`--hosts-file` / `--network`, `--ports/--timeout/--threads`) → снапшот (`--id`, auto `scan-<unix>`); ранее сохранял пустой набор результатов
  - Общий persistent-флаг `--db` (путь к SQLite), согласован с `scanCommandRun` и `services.NewInventoryService`
- **`main.go` / `main_unix.go`:** `--help`/команды делегируются cobra (вместо legacy-текста); `--version` и `--api` сохранены
- **`root.go`:** добавлена подкоманда `gui` (реализация под build-tag `gui`, заглушка без тега)
- **Тесты:** новый `cmd/network-scanner/cmd/cli_wiring_test.go` — 13 тестов (регистрация команд/флагов, валидация аргументов, default DB-path); coverage пакета `cmd` 0% → 11.6%
- **Проверки:** `go build ./...` чисто; `go vet ./...` чисто; `go test ./...` — 48+ пакетов ok / 0 FAIL; `golangci-lint run ./cmd/...` — 0 замечаний; живые прогоны `inventory list/diff/save` на реальной SQLite

### 2026-09-21: GUI UX-переработка (Этап 1–3)
- **Сканирование:** панель сгруппирована — «Основное» (сеть/порты/запуск/статус) всегда видимо; «Пресеты и профиль», «Производительность и опции» — в `widget.Accordion` (свернуто по умолчанию)
- **Инструменты:** плоская сетка 10 кнопок заменена карточками-категориями «Сетевые утилиты», «Wake-on-LAN», «Управление устройством (HTTP API)», «Аудит и риски»; параметры сгруппированы по своим инструментам
- **Топология:** боковая панель разбита на карточки «Подключение (SNMP)», «Отчёты и превью», «Интерактивная карта»
- **Результаты:** редкие настройки (режим, сортировка, CIDR, пресеты, быстрые фильтры, Inventory DB) вынесены в Accordion «Фильтры и режимы отображения»; в подрежиме `Inventory` сворачивается автоматически
- **Валидация ввода on-the-fly:** CIDR и диапазон портов проверяются при вводе (`configvalidation`), ошибка показывается под полем цветом ошибки темы
- **Статус-бар:** единая точка обратной связи `setStatus`; неблокирующие подтверждения `setStatusToast` (маркер «✓», авто-возврат 4 с)
- **Меню «Справка»:** «Горячие клавиши» (F1) и «О программе» (версия/ОС/Go)

## [2.3.0] - 2026-09-21

### Финализация релиза (E4–E6, 2026-09-15..21)
- **CI-гейты (E4):** golangci-lint 91 → **0** замечаний (errcheck/staticcheck/gosimple/ineffassign/unused); `go.yml`: Go 1.25, `libpcap-dev` во всех job, фиксированная версия линтера v1.64.8; `ci.yml` и `release.yml` приведены к тому же состоянию (Go 1.25, libpcap, тесты `-short`)
- **pcap-абстракция:** интерфейс `livePacketHandle` + build-tagged `openLivePcap`/stub — CLI кросс-собирается с `CGO_ENABLED=0` на linux/windows/darwin (матрица зелёная)
- **Покрытие (E5):** `internal/scanner` 74.0% → **84.7%** (14 тестов: loopback-флоу Scan/scanHost, ветки отмены, fake probers, service-layer Stop/AlreadyRunning), `internal/topology` **88.3%**
- **Архитектурный слой (E6):** решение — `apperror` (98.4%), `commands` (97.4%), `eventbus` (93.5%), `plugin` (60%) остаются протестированным фундаментом без ретрофита легаси-путей; cobra-CLI проверен живым (`ExecuteCLI` → `scanCmd.RunE` → реальный scanner/SNMP/presenter)
- **Сборка:** фикс GUI под Fyne v2.7.1 (CustomShortcut `KeyName`/`Modifier`, `dialog.ShowInformation`, `canvas.Focus`, `AppTabs.Items`); кроссплатформенный Makefile (Windows_NT/`.exe`/mkdir); зависимости `spf13/cobra`, `pflag`, `gorilla/mux` в `go.mod`
- **Итог гейтов:** `go build ./...` чисто; `go test ./...` — **48 пакетов ok / 0 FAIL**; lint 0

### 2026-09-19: Sprint 0 (безопасность) + Sprint 1 (иконки, гигиена GUI)
- **Безопасность (Sprint 0):**
  - `gosec` включён в `.golangci.yml`; цель `make security` (gosec + gofmt + go vet); job `govulncheck` в CI (`.github/workflows/go.yml`)
  - `internal/banner/grab.go`: TLS-клиент повышен до `MinVersion: TLS 1.2` (было TLS 1.0)
  - `internal/devicecontrol/control.go`: валидация `TargetURL` (только http/https, запрет userinfo `user:pass@`, hostname обязателен); `InsecureSkipVerify` явно обоснован `//nolint:gosec`
  - `internal/scanner/icmp_ping.go`: валидация хоста для системного `ping` (только IP/FQDN `[a-zA-Z0-9._-]`, запрет shell-метасимволов и флагов CLI), числа аргументов через `strconv`
  - `cmd/network-scanner/main.go`: HTTP-сервер REST API с таймаутами (ReadHeader/Read/Write/Idle) — устранён gosec G114
  - `internal/snmpcollector/collector.go`: безопасная конвертация SNMP-значений в `int` с проверкой переполнения (gosec G115)
  - `internal/report/*`, `internal/topology/*`, `internal/display/*`: файлы отчётов/экспорта пишутся с правами 0600 (gosec G306)
  - `internal/gui/tools_ui.go`: audit-лог устройства пишется в `os.UserConfigDir()` вместо CWD
  - Итог: `golangci-lint --no-config --enable=gosec ./...` — **0 находок**; `go build/vet/test ./...` — чисто; `go.mod` не изменён (0 новых зависимостей)
- **Гигиена GUI (Sprint 1, частично):**
  - Удалён мёртвый мобильный код: `internal/gui/mobile_layout.go`, `internal/gui/touch_gestures.go` (+3 тест-файла); мобильный GUI не поставлялся (задачи TASK-023…027/L3 были ошибочно закрыты; gomobile-скрипты собирали библиотеку, не Fyne-приложение)
  - Удалены нерабочие скрипты `scripts/build-android.ps1/.sh`, `scripts/build-ios.sh`
  - Создан `internal/gui/icons.go` — единая точка тематических иконок (29 обёрток над встроенными `theme.*Icon()`; внешние ресурсы не используются)
  - Заменены эмодзи-иконки (▶ ⏹ 💾 🗺 ↺) на векторные `theme.*Icon()` во всех 59 кнопках (тулбар, топология, инструменты, сканирование, результаты, безопасность) — иконка + всегда видимая подпись
  - `Device Reboot` визуально выделен: `widget.DangerImportance`
  - Новые тесты: `internal/gui/icons_test.go` (29 иконок non-nil, DangerImportance)

### 2026-09-15: цикл стабилизации (E0–E3 единого плана)
- **Исправление regression `internal/topology`:** реализован `topologyServiceImpl.Export` (json/graphml/dot/text/txt/xml) вместо TODO-заглушки; фикстура `TestSaveGraphMLToBytes` приведена в соответствие с `Validate()`; добавлен детерминированный порядок устройств `sortedDeviceKeys` (устранён недетерминизм DOT/GraphML/XML из-за map-итерации, падал `TestDOTGoldenSnapshot`)
- **Дедупликация `internal/api/topology_handlers.go`:** общий хелпер загрузки снапшота/SNMP/построения топологии; GraphML-экспорт через `SaveGraphMLToBytes()` без временного файла
- **Очистка репозитория:** удалены артефакты корня (`*_cov`, `*.log`, `.tmp/`) и 21 coverage-дубликат в `internal/legacy/`; `.gitignore` дополнен паттернами; `internal/zaclikivaniya.md` перемещён в архив
- **Аудит документации:** 11 завершённых документов перемещены в `docs/archive/2026-09-15-docs-sync/`; актуализированы README, ROADMAP, PROJECT_STRUCTURE, ссылки в ARCHITECTURE/GUI/TECHNICAL/USER_GUIDE; устранены битые ссылки на архивированные файлы; контрольная проверка ссылок — 0 битых
- **Git-гигиена:** удалены сломанные refs `refs/heads/~gvfYSKY.tmp`, `refs/remotes/origin/~gvf*` (подтверждено пользователем); восстановлен случайно утраченный `refs/remotes/origin/main` (dde66e1)
- **Итог прогона:** `go build ./...` чисто; `go test ./... -short -count=1` — **48 пакетов ok, 0 FAIL** (регресс устранён)
- **Синхронизация с origin/main (v2.2.0):** merge `9d9fe83` — удалённый v2.2.0 (ARP-резолвер, D-трек, comparator/nettools/telemetry тесты, Makefile final-release цели) влит в локальный v2.3.0; конфликты разрешены в пользу v2.3-архитектуры (gui SRP, topology Export/детерминизм, api дедупликация), уникальные v2.2-сценарии портированы в `internal/gui/controller/topology_success_status_test.go`; после мержа — 48 пакетов ok, 0 FAIL; **пуш выполнен** (`0178015..9d9fe83`)
- Операционные планы: [FINAL_PLAN_2026-09-15.md](docs/FINAL_PLAN_2026-09-15.md) (F1–F8 ✅), [UNIFIED_OPTIMIZED_PLAN_2026-09-15.md](docs/UNIFIED_OPTIMIZED_PLAN_2026-09-15.md) (E0–E3 ✅; далее E4 CI, E5 coverage, E6 интеграция слоя)

### Архитектурный слой (C1–C7)
- `internal/scanner/plugin/` — plugin-система probe-обработчиков (фазы HostDiscovery/PortScan/ServiceProbe/DeviceInfo)
- `internal/eventbus/` — асинхронная шина событий с panic-protection
- `internal/configvalidation/` — схемы и валидаторы конфигурации (CIDR, порты, хосты)
- `internal/benchmark/` — 19 бенчмарков + baseline + perf-regression gate
- `internal/commands/` — единый диспатч команд CLI/GUI/API (риски, middleware, аудит)
- `internal/apperror/` — стабильные коды ошибок, Detect/Recover, HTTP-маппинг
- Интеграционные/e2e-тесты архитектурного слоя (`internal/commands/e2e_test.go`, `internal/integration/`)

### Покрытие тестами (M1)
- `internal/api` 62.8% → 75.2%, `internal/banner` 72.3% → 90.8%, `internal/network` 77.7% → 85.7%, `internal/scanner` 72.0% → 73.5% (plateau)
- CI: 9 jobs (test, lint, build, smoke, graphml, perf)

## [2.0.0–2.2.0] - 2026-07..2026-09 (ретроспективный свод)

### Performance hardening (v2.0 benchmarks)
- Добавлены comprehensive бенчмарки для критических путей:
  - `internal/scanner/benchmarks_test.go`: 30+ бенчмарков (ParseNetworkRange, ParsePortRange, GetServiceName, IsPortOpen, ScanHost, и т.д.)
  - `internal/network/benchmarks_test.go`: 20+ бенчмарков (ParseNetworkRange, ParsePortRange, GetServiceName, IsPortOpen, IsUDPPortOpen, и т.д.)
  - `internal/topology/benchmarks_test.go`: 20+ бенчмарков (BuildTopology, NormalizeMAC, NodeID, и т.д.)
  - `internal/network/arp_cache_benchmark_test.go`: 10+ бенчмарков (ARPCacheGet, ARPCacheGetBatch, ARPCacheRefresh, ParseWindowsARP, ParseLinuxARP, и т.д.)
- Ключевые результаты бенчмарков (AMD Ryzen 7 7800X3D):
  - `BenchmarkGetServiceName`: 5.5 ns/op, 0 allocs/op (zero-allocation lookup)
  - `BenchmarkParseNetworkRange` (/24): 6.7 µs/op, 268 allocs/op
  - `BenchmarkParsePortRange` (1-100): 3.5 µs/op, 21 allocs/op
  - `BenchmarkBuildTopology` (50 устройств): 29 µs/op, 352 allocs/op
  - `BenchmarkIsPortOpen`: 127 µs/op, 27 allocs/op
  - `BenchmarkARPCacheGet`: 12 ns/op, 0 allocs/op (zero-allocation cache lookup)
  - `BenchmarkARPCacheGetBatch` (100 IP): 6.4 µs/op, 11 allocs/op
  - `BenchmarkParseLinuxARP`: 495 ns/op, 6 allocs/op
- Добавлены stress-тесты для больших диапазонов (IPv6 /112, порты 1-65535)
- Добавлены concurrent-бенчмарки для проверки thread-safety

### Added (Async ARP Caching)
- **Модуль `internal/network/arp_cache.go`:**
  - Асинхронное кэширование ARP-таблицы с фоновым обновлением
  - Конфигурируемый TTL для свежести данных
  - Потокобезопасный доступ через sync.RWMutex
  - Методы: `Get()`, `GetBatch()`, `Refresh()`, `RefreshAsync()`, `GetAll()`
  - Кроссплатформенная поддержка: Windows (`arp -a`) и Linux (`ip neigh` / `arp -n`)
  - Парсеры: `parseWindowsARP()`, `parseLinuxARP()`, `parseLinuxARPFromArpString()`
  - Вспомогательная функция: `ResolveMACBatch()` для разрешения MAC-адресов
- **Тесты:** `internal/network/arp_cache_test.go` — 30+ тестов:
  - Базовые операции: `NewARPCache`, `Get`, `Refresh`, `RefreshAsync`
  - Edge cases: expired entries, concurrent access, invalid MAC
  - Платформенные парсеры: Windows ARP, Linux ARP
  - Stress-тесты: rapid refresh, concurrent Get/Refresh
- **Бенчмарки:** `internal/network/arp_cache_benchmark_test.go` — 10 бенчмарков:
  - `BenchmarkARPCacheGet`: 12 ns/op, 0 allocs/op
  - `BenchmarkARPCacheGetBatch`: 6.4 µs/op (100 IP)
  - `BenchmarkParseLinuxARP`: 495 ns/op
  - `BenchmarkARPCacheConcurrentGet`: 30 ns/op (parallel)

### Added (Incremental CLI Output)
- **Модуль `internal/scanner/incremental.go`:**
  - Инкрементальный вывод через каналы событий
  - Типы событий: `start`, `progress`, `host`, `summary`
  - `IncrementalScanner` — обёртка над `NetworkScanner`
  - `ConsumeEvents()` — чтение событий с handler
  - `PrintEventHandler` — вывод в консоль (verbose/quiet режимы)
  - `CollectEventHandler` — сбор результатов в слайс
  - Поддержка context cancellation
- **Тесты:** `internal/scanner/incremental_test.go` — 30+ тестов
- **Бенчмарки:** 3 бенчмарка (`PrintEventHandler`, `CollectEventHandler`)

### Added (Adaptive Port-Scanning Limits)
- **Модуль `internal/scanner/adaptive_scanner.go`:**
  - Адаптивное управление budget probe на основе метрик сети
  - Конфигурируемые параметры: MinBudget, MaxBudget, InitialBudget, SpeedThreshold, ErrorThreshold
  - Метрики: probesTotal, probesOpen, probesClosed, probesError
  - Автоматическая адаптация: снижение при высоких ошибках, увеличение при низкой нагрузке
  - Интервал адаптации: конфигурируемый (по умолчанию 1s)
  - Методы: `GetBudget()`, `SetBudget()`, `RecordProbe()`, `Adapt()`, `GetMetrics()`, `GetSummary()`
- **Тесты:** `internal/scanner/adaptive_scanner_test.go` — 25+ тестов
  - Базовые операции: GetBudget, SetBudget, RecordProbe
  - Edge cases: error rate, open rate, adapt thresholds
  - Stress-тесты: concurrent probe recording
- **Бенчмарки:** 3 бенчмарка (GetBudget, SetBudget, RecordProbe)

### Исправлено
- **Panic в `internal/ports/db.go` при форматировании имени сервиса:**
  - Добавлена защита `defer/recover` для `titleEn.String()` в `formatIANAServiceName`
  - Исправлена potential index out of range при обработке пустых rune-слайсов
  - Fallback на lowercase при панике в text/cases библиотеке
  - Verified: все бенчмарки проходят без panic

### Документация v2.0
- Полностью обновлена `docs/IMPLEMENTATION_PLAN.md`: добавлен план v2.0 с метриками качества (coverage GUI 60%, core 85%)
- Обновлена `docs/ARCHITECTURE.md` до версии 2.0: добавлена структура DI Container, новые пакеты (builder, contracts, presenter)
- Обновлен `README.md`: добавлена таблица текущего состояния проекта, актуальная структура проекта, компактный список документации
- Обновлены `docs/USER_GUIDE.md`, `docs/TECHNICAL.md`, `docs/GUI.md`, `docs/ROADMAP.md`: синхронизированы ссылки на связанные документы
- Добавлены метрики качества в `docs/IMPLEMENTATION_PLAN.md`: coverage, performance, code quality
- Обновлены внутренние ссылки между документами: удалены устаревшие ссылки, добавлены актуальные

### Инженерный baseline
- Базовые инженерные точки входа в `Makefile`: `make build`, `make test`, `make run`, `make deploy`.
- Скрипты первичной настройки окружения: `scripts/bootstrap.sh` и `scripts/bootstrap.ps1`.
- Локальная интеграционная проверка: `scripts/integration-check.sh` и `scripts/integration-check.ps1`.
- Канонический роадмап `docs/ROADMAP.md`.
- Документация развёртывания и отката: `docs/deployment.md#rollback`.
- ADR-решение по инженерному baseline: `docs/adr/0001-project-governance.md`.
- Руководство по вкладу: `CONTRIBUTING.md`.
- Пример переменных окружения: `config/config.example.env`.
- Базовая pre-commit конфигурация: `.pre-commit-config.yaml`.

### Добавлено (функциональность и платформа)
- Формализован closure P1 для macOS/Linux через обязательный CI job `P1 Closure (Unix)` (матрица `ubuntu-latest` + `macos-latest`) с запуском `./scripts/p1-closure-check.sh`.

- **Этап 1 / P3 (кроссплатформенность, тесты, UX/perf):**
  - Единый execution-слой для внешних утилит с нормализованными кодами ошибок (`not_installed`, `permission_denied`, `timeout`, `network_error`, `unknown`)
  - Унификация пользовательских сообщений ошибок tool-режимов в CLI/GUI
  - CI workflow: lint -> test (Win/Linux/macOS) -> build+smoke + загрузка артефактов
  - Конфигурация линтера в репозитории: `.golangci.yml`
  - Integration-тесты под build tag `integration` + Makefile цель `test-integration`
  - Golden-тесты форматированного вывода (`internal/display/testdata/*.golden.txt`) с обновлением через `UPDATE_GOLDEN=1`
  - Скрипты формального закрытия P3: `scripts/p3-closure-check.sh` и `scripts/p3-closure-check.ps1`
  - Makefile цели для P3: `p3-check`, `p3-check-win`
  - Предупреждение/подтверждение запуска для крупных подсетей в GUI
  - Валидация и ограничение `threads` в диапазоне `1..512` для CLI/GUI
  - Троттлинг UI-обновлений прогресса сканирования в GUI
  - Персистентность рекомендованного GUI-профиля усилена: класс бейджа (`small/medium/large/very-large`) сохраняется отдельно и восстанавливается при старте (с fallback на legacy текст)
  - Бенчмарк `BenchmarkFormatResultsAsTextLarge` и baseline документ `docs/P3_PERF_BASELINE.md`

- **Расширенное управление отображением результатов в GUI (`Сканирование`):**
  - Сортировка по `IP` / `HostName`
  - Лимит отображаемых чипов портов (`12/24/48`)
  - Быстрые фильтры по типам устройств и опция `Только с открытыми портами`
  - Индикатор количества активных фильтров и кнопки быстрого сброса
  - Подрежимы `Devices` / `Security` в UI результатов
  - `Host Details Drawer` с быстрыми действиями (`Ping`, `Traceroute`, `DNS`, `Whois`, `Wake-on-LAN`)
  - Явная встроенная аналитика в render pipeline (`markdown summary` для таблицы, `pie charts` для карточек)
  - `Security Dashboard` (агрегация `audit + risk signatures`, таблица findings, экспорт HTML)
  - Адаптивные профили layout (`compact/normal/wide`) по ширине окна для устойчивого поведения в windowed/fullscreen
  - Runtime-перестройка grid-блоков фильтров/сортировки/operations в compact режиме (1-2 колонки)
  - Адаптивный рендер `Host Details` (вертикальный split в compact) и укороченные заголовки/колонки таблицы
  - Панели управления вкладок `Сканирование`, `Топология`, `Инструменты` переведены на `VScroll` для малых высот окна
  - Адаптивные минимальные высоты панелей по размеру окна, «диагонали» области и `Canvas().Scale()`; перетаскиваемые `VSplit` на вкладках `Сканирование`, `Топология`, `Инструменты` с сохранением в `Preferences` (`scan.ui.scan_tab_split_offset`, `scan.ui.topology_main_split_offset`, `scan.ui.tools_tab_split_offset`)
  - Сохранение split «результаты / Host Details» в подрежиме `Devices` (`scan.ui.host_details_split_offset_v` / `_h` для `VSplit`/`HSplit`)
  - Меню **«Вид»** и сочетание **Ctrl+Shift+L**: сброс расположения панелей и указанных ключей к значениям по умолчанию
  - Вынесена общая логика «прогрев + запись offset в Preferences» в `internal/gui/split_persist.go` (`maybePersistFloatPref`)
- **Operations Runtime в GUI инструментах:**
  - Добавлен `OperationsManager` (`queued/running/success/failed/canceled`) с `Run/Cancel/Retry/List/Subscribe`
  - Во вкладке `Инструменты` добавлен `Operations Center` (история операций + `Retry/Cancel`)
  - Запуски инструментов переведены на единый runtime операций
- **Декомпозиция GUI orchestrator-логики:**
  - Добавлены `internal/gui/scan_controller.go` и `internal/gui/topology_controller.go` для вынесения UI-state переходов scan/topology
- **Персистентность настроек отображения результатов:**
  - Сохраняются и восстанавливаются режим, сортировка, лимит чипов, строка фильтра и быстрые фильтры
  - Добавлено сохранение/восстановление подрежима результатов (`Devices`/`Security`)
- **Экспорт текущего представления из GUI:**
  - `Сохранить результаты` теперь экспортирует отфильтрованный и отсортированный набор устройств (то, что пользователь видит в UI)

- **Этап 1 / P2 (WOL, баннеры, определение ОС):**
  - Wake-on-LAN в CLI: `--wol-mac`, `--wol-broadcast`
  - Выбор интерфейса для WOL в CLI: `--wol-iface` (автоопределение broadcast)
  - Wake-on-LAN в GUI вкладке `Инструменты`
  - Сбор баннеров/версий сервисов: `--grab-banners`
  - Отдельный `Version` в модели порта + вывод в GUI/CLI/JSON
  - Управление показом сырого баннера в CLI: `--show-raw-banners`
  - Переключатель показа raw banner в GUI (с сохранением настройки)
  - Active-режим определения ОС: `--os-detect-active` + переключатель в GUI
  - Добавлено поле `GuessOSReason` (обоснование эвристики) в вывод и экспорт
  - Расширены active-сигнатуры ОС (Windows Server/WinRM, Linux Docker/K8s, Apple mDNS, Android debug)
  - Добавлены unit-тесты для `internal/wol` и `internal/banner` (резолв WOL/broadcast, парсинг версии из баннеров)
  - Успешно пройден локальный closure-прогон на Windows: `.\scripts\p2-closure-check.ps1` (включает `go test ./...`, smoke и sanity P2-флагов)
  - Усилены PowerShell smoke-скрипты: строгая проверка exit code нативных команд и сборка smoke-бинарника во временный `.exe` (устранение flaky-блокировок файла)
  - Усилены Unix smoke-скрипты: временный smoke-бинарник + безопасный cleanup через `trap` (снижение риска конфликтов файла)
  - Обновлены release/closure чеклисты: добавлены явные команды кросс-ОС прогона для Linux/macOS
  - В checklist зафиксирован операционный статус кросс-ОС прогона: Windows подтвержден, Linux/macOS ожидают запуск в целевых средах
  - Добавлены `p2-closure-check` скрипты (Unix/Windows) и Makefile-цели (`p2-check`, `p2-check-win`) для воспроизводимой проверки P2-флагов (баннеры/OS-active/WOL validation)
- **Этап 2 / P2 (управление оборудованием + сигнатуры рисков):**
  - Добавлен модуль `internal/risksignature` с versioned локальной базой сигнатур домашних рисков и explain-выводом причин срабатывания
  - Добавлен CLI флаг `--risk-signatures` для анализа результатов сканирования по сигнатурам рисков
  - Добавлен модуль `internal/devicecontrol` (MVP) для действий `status/reboot` по HTTP API с вендор-адаптерами
  - Добавлены CLI флаги device-control: `--device-action`, `--device-target`, `--device-vendor`, `--device-user`, `--device-pass`, `--device-confirm`, `--device-timeout`, `--audit-log`
  - Для reboot добавлено явное подтверждение `--device-confirm I_UNDERSTAND`
  - Добавлен JSONL audit trail для device-control действий (`audit/device-actions.log`)
  - GUI вкладка `Инструменты` расширена кнопками `Risk Signatures`, `Device Status`, `Device Reboot` и полями `Device Control`
  - В GUI добавлено подтверждение опасного reboot-действия и сохранение device-control параметров в `Preferences`
  - Добавлены вендор-профили device-control: `generic-http`, `tp-link-http`
  - Security HTML report расширен секцией `Risk Signature Findings` (вместе с `CVE Findings`)
  - Добавлены API `RenderSecurityHTMLWithRisk` / `SaveSecurityHTMLWithRisk`
  - Усилен audit-контур security report: metadata-блок (`report-id`, `mode`, `policy`, `unsafe-consent`), явный индикатор `REDACTION: ON|OFF`, warning для unredacted-режима
  - Добавлено автоименование report-файла с `report-id` (`--security-report-file auto`) и вывод `report-id` в CLI после сохранения
  - CI workflow расширен job `Stage2 P3 Closure` (матрица `ubuntu-latest` + `windows-latest`)
  - Скрипты CI статуса/триггера (`check-ci-status.*`, `trigger-ci-workflow.*`) переведены на strict-проверку `Stage2 P1 Closure` + `Stage2 P3 Closure` с fail-fast при незелёных jobs
  - Добавлены unit-тесты для risk signatures, device-control и security report с risk-section
  - Добавлены closure-скрипты Stage2/P2 (`scripts/stage2-p2-closure-check.sh` / `.ps1`) и Makefile-цели (`stage2-p2-check`, `stage2-p2-check-win`)
- **Этап 1 / P1 (инструменты и фильтры):**
- **Инструменты P1 в CLI (`cmd/network-scanner`):**
  - Режимы `--ping`, `--traceroute`, `--dns` (без запуска полного сканирования)
  - Параметры `--dns-server`, `--raw`, `--ping-count`, `--tool-timeout`, `--traceroute-max-hops`
  - Структурная сводка по ping/traceroute + опциональный raw-вывод
- **Этап 2 / P1 (старт реализации):**
  - Добавлены tool-режимы CLI: `--whois`, `--wifi`
  - Добавлен CLI-флаг `--audit-open-ports` для базового аудита рисков по результатам сканирования
  - Добавлен CLI-флаг `--audit-min-severity` для порога критичности (`all|low|medium|high|critical`)
  - В GUI (`Инструменты`) добавлены кнопки `Whois`, `Wi-Fi`, `Аудит портов`
  - В GUI добавлен селектор `Audit min severity` с персистентностью значения
  - Добавлен модуль `internal/audit` с базовыми правилами рисков (telnet/ftp/smb/rdp и др.)
  - Добавлены closure-скрипты Stage2/P1 (`scripts/stage2-p1-closure-check.sh` / `.ps1`) и Makefile-цели (`stage2-p1-check`, `stage2-p1-check-win`)
  - CI workflow расширен job `Stage2 P1 Closure` (матрица `ubuntu-latest` + `windows-latest`)
  - Для `whois` добавлен конфигурируемый RDAP endpoint через `NETWORK_SCANNER_RDAP_BASE_URL` (для детерминированных/offline тестов)
  - Добавлены детерминированные RDAP unit-тесты (`internal/nettools/whois_test.go`) без внешней сети
  - Добавлен CLI e2e тест `TestRunToolsMode_WhoisUsesRDAPFallback` в `cmd/network-scanner/main_test.go`
  - `stage2-p1-closure-check` усилен шагом `go test ./cmd/network-scanner -run Whois` для явной валидации `--whois` в `runToolsMode`
  - Усилен парсинг Wi-Fi Linux (`nmcli`): корректная обработка escaped-разделителей (`\:`) в SSID
  - Усилен парсинг Wi-Fi Windows (`netsh`) для локализованного RU-вывода и нормализации состояния (`connected/disconnected/unknown`)
  - Добавлены unit-тесты Wi-Fi edge-кейсов: SSID с `:`, RU-ключи `netsh`, сценарии `disconnected`/`unknown` и проверка итоговой summary-выдачи
- **Инструменты P1 в GUI (`internal/gui/app.go`):**
  - Вкладка `Инструменты` с кнопками `Ping`, `Traceroute`, `DNS`
  - Поля управления: host, ping count, timeout, traceroute max hops, DNS resolver
  - Сохранение/восстановление настроек инструментов через `fyne.Preferences`
- **Расширенные фильтры P1 в GUI:**
  - Фильтр по CIDR и фильтр по состоянию портов (`all/open/closed/filtered`)
- **Планирование дополнительного развития (D-трек):**
  - В `docs/ROADMAP_P1_P3.md` добавлен структурированный блок `D1..D4` (Topology/Export/GUI hardening)
  - В `docs/DETAILED_BACKLOG_P3_STAGE2.md` добавлен детальный backlog задач дополнительной реализации
  - Пресеты фильтров (слоты `1/2/3`) с сохранением и применением
- **Регрессионные проверки и тесты P1:**
  - CLI smoke для инструментов: `scripts/smoke-cli-tools.sh` / `.ps1`
  - Unit-тесты парсеров ping/traceroute (`internal/nettools`)
  - Unit-тесты фильтров/пресетов/сценариев сохранения (`internal/gui`)
  - `smoke-cli-tools` переведен на offline-stable DNS проверку (без обязательной зависимости от внешнего `1.1.1.1`)
  - В `smoke-cli-tools` добавлен whois e2e шаг через `go test ./cmd/network-scanner -run WhoisUsesRDAPFallback`

### Изменено
- **Рефакторинг GUI-слоя результатов:**
  - Логика вынесена из `app.go` в `internal/gui/results_view.go` и `internal/gui/results_charts.go`
  - Добавлен кэш ресурсов круговых диаграмм для ускорения повторной отрисовки
- **Стабилизация и UX для heavy-сканов в GUI:**
  - Вывод `Ping/Traceroute` в `Инструментах` переведен на совместимый markdown-формат (без HTML `<details>`), что исправляет некорректное отображение raw-текста в `RichText`
  - Добавлен RU-парсинг статистики Windows `ping` (локализованные строки `потеряно`, `минимальное/максимальное/среднее`)
  - Проверка доступности хостов в `DefaultNetworkProber` переведена на параллельный probe с ранним выходом и короткими probe-timeout
  - В `scanner` добавлен адаптивный лимит параллельных порт-проверок на хост (ограничение суммарной нагрузки)
  - В GUI добавлен управляемый автопрофиль сканирования (чекбокс + подсказка + сохранение в preferences)
  - Добавлен цветовой индикатор состояния автопрофиля в UI (`Автопрофиль: ВКЛ/ВЫКЛ`) и кнопка с пояснением логики автокоррекции
- **Вкладка `Сканирование` (layout):**
  - Вертикальный `VSplit` между панелью управления сканом и блоком результатов (перетаскиваемая граница, стартовый offset `0.38`)
  - Вывод инструментов и операций во вкладке `Инструменты` обёрнут в именованные `Scroll` на `App` для стабильных минимальных высот
  - В watcher адаптивного layout сохраняется `Canvas().Scale()` вместе с размером окна, чтобы множитель layout учитывал DPI/масштаб интерфейса

### Документация
- Обновлены `README.md`, `docs/USER_GUIDE.md`, `docs/TECHNICAL.md`, `docs/GUI_SMOKE_CHECKLIST.md` под новые CLI/GUI инструменты, фильтры и поведение сохранения.
- Обновлены `README.md` и `docs/USER_GUIDE.md` по Stage2 P2 (`Risk Signatures`, `Device Control`, troubleshoot и примеры).
- Обновлен `docs/RELEASE_ACCEPTANCE_CHECKLIST.md` проверками Stage2 P2 (GUI flow, confirm reboot, audit log, security report sections).
- Добавлены smoke-скрипты проверки GUI матрицы разрешений: `scripts/smoke-gui-resolution.ps1` и `scripts/smoke-gui-resolution.sh`.
- Добавлен `docs/RELEASE_OPERATIONS_CHEATSHEET.md` с единым набором closure-команд (`P1/P2/P3/Stage2-P1/Stage2-P2`) для релизного дежурства.
- В `docs/RELEASE_OPERATIONS_CHEATSHEET.md` добавлен `6-command runbook (copy/paste)` для быстрого релизного прогона (включая `stage2-p3-closure-check`).
- В `docs/USER_GUIDE.md` добавлен `6-command runbook (copy/paste)` (Unix/PowerShell) и явное включение `p3-closure-check`/`stage2-p3-closure-check` в блок быстрой проверки этапов.
- В `docs/TECHNICAL.md` синхронизирован `6-command runbook (copy/paste)` (Unix/PowerShell) и добавлен `p3-closure-check` в секцию closure-проверок.
- В `README.md` добавлен синхронизированный `6-command runbook` (Unix/PowerShell) с ссылкой на `docs/RELEASE_OPERATIONS_CHEATSHEET.md`.
- В `README.md` добавлена пометка о синхронизации терминов runbook с `docs/USER_GUIDE.md` и `docs/TECHNICAL.md`.
- Синхронизированы `docs/README.md`, `docs/TECHNICAL.md`, `docs/USER_GUIDE.md` под усиленные Stage2/P1 проверки (`whois` в smoke/closure и RDAP fallback e2e).
- Добавлен краткий релиз-итог `docs/RELEASE_SUMMARY_UI_RESULTS.md`.
- Добавлена дорожная карта приоритетов P1–P3: `docs/ROADMAP_P1_P3.md` (ссылка в корневом `README.md`).
- Добавлен детализированный backlog по этапам: `docs/DETAILED_BACKLOG_P3_STAGE2.md`.
- Для D-track hardening добавлены и синхронизированы документы:
  - `docs/GRAPHML_COMPATIBILITY_CHECK.md` — протокол ручной проверки импорта GraphML (yEd/Gephi)
  - `docs/D_TRACK_EVIDENCE_TEMPLATE.md` — стандартный evidence-блок для PR/release
  - обновлены ссылки и инструкции в `README.md`, `docs/USER_GUIDE.md`, `docs/TECHNICAL.md`, `docs/RELEASE_ACCEPTANCE_CHECKLIST.md`.
- Обновлен `docs/RELEASE_OPERATIONS_CHEATSHEET.md`: добавлен раздел `Stage2/P3 Sign-off Commands` (closure -> ci-status -> trigger-ci -> finalize-signoff) для Unix/Windows.
- Добавлен `docs/RELEASE_SUMMARY_STAGE2_P3.md` с кратким статусом закрытия Stage2/P3 и списком remaining шагов до formal close.
- Добавлен `docs/RELEASE_READINESS_STAGE2_P3_PR_SNIPPET.md` (ready-to-paste PR block для Stage2/P3, EN/RU short/long).
- Добавлен `docs/FINAL_PR_COMMENT_STAGE2_P3_READY.md` (готовый финальный PR-комментарий по Stage2/P3, RU).
- Синхронизированы статусы фаз до `100%` в `docs/ROADMAP_P1_P3.md` для Stage 1 (`P1/P2/P3`) и Stage 2 (`P1/P2/P3`) по подтвержденным closure-прогонам Windows.
- Полностью актуализирован `docs/DETAILED_BACKLOG_P3_STAGE2.md` (чекбоксы Stage 1 P3 и Stage 2 P1/P2/P3 переведены в закрытое состояние).
- Актуализирован `docs/P1_CLOSURE_CHECKLIST.md` (противоречия со статусами roadmap устранены, блок `Post-P1` синхронизирован по P2).
- Добавлены operational документы:
  - `docs/RELEASE_READY_GAP_LIST.md` (приоритизированный backlog `P0/P1/P2` до финального sign-off)
  - `docs/CHECKLIST_STATUS_INDEX.md` (единый индекс статусов checklist-документов)
  - `docs/P0_SIGNOFF_RUNBOOK.md` (пошаговый runbook закрытия блокирующего `P0`)
- Обновлены ссылки в `docs/README.md`, `docs/RELEASE_READINESS_SNAPSHOT.md`, `docs/RELEASE_ACCEPTANCE_CHECKLIST.md` для единой навигации по release/closure контексту.
- В `docs/P3_CLOSURE_CHECKLIST.md` и `docs/RELEASE_ACCEPTANCE_CHECKLIST.md` явно зафиксирован текущий CI blocker (`GITHUB_TOKEN` отсутствует, последние `ci.yml` runs = `failure`) и шаги разблокировки.

### Исправлено
- `scripts/stage2-p3-closure-check.ps1`: устранены ложные падения PowerShell на ожидаемых stderr/warning сообщениях native-команд; closure-check стабильно проходит end-to-end на Windows.

### Инфраструктура релизного закрытия
- Добавлен preflight-скрипт `scripts/p0-signoff-preflight.ps1` и Makefile-цель `p0-preflight-win` для раннего выявления блокеров (`GITHUB_TOKEN`, runtime для Unix closure, green CI evidence).
- Обновлен `docs/RELEASE_OPERATIONS_CHEATSHEET.md`: добавлен раздел `P0 preflight` и ссылка на `docs/P0_SIGNOFF_RUNBOOK.md` для быстрого разбора блокеров перед CI sign-off.
- Обновлен `docs/RELEASE_READINESS_SNAPSHOT.md`: зафиксирован текущий preflight-статус `BLOCKED` и добавлена команда быстрой проверки `p0-signoff-preflight`.
- Обновлены навигационные ссылки в `docs/P3_CLOSURE_CHECKLIST.md` и `docs/RELEASE_ACCEPTANCE_CHECKLIST.md` (runbook/gap/index/cheatsheet).
- Обновлен `docs/README.md`: добавлен quick-start блок preflight перед финальным sign-off.
- Обновлен `docs/RELEASE_ACCEPTANCE_CHECKLIST.md`: добавлен `Quick unblock` блок (preflight + `p3-close-all-win`).
- Обновлен `docs/RELEASE_READY_GAP_LIST.md`: добавлена ссылка на `docs/RELEASE_OPERATIONS_CHEATSHEET.md` как быстрый операционный набор.
- Добавлен `docs/STAGE2_100_COMMIT_READY.md` с кратким commit-ready итогом Stage2 и унифицированным quick-unblock сценарием.
- Обновлен корневой `README.md`: добавлена ссылка на `docs/STAGE2_100_COMMIT_READY.md` в релизно-операционном индексе.
- Добавлен `docs/COMMIT_READY_STAGE2_SIGNOFF.md` с готовыми вариантами commit message и составом Stage2 sign-off пакета.
- Обновлены `docs/USER_GUIDE.md` и `docs/TECHNICAL.md`: добавлен preflight-блок (`p0-signoff-preflight`) в секции closure/sign-off.
- Обновлен `docs/ROADMAP.md` (entry-point): добавлены ссылки на release/closure operational документы (`acceptance/snapshot/gap/index/runbook/stage2 commit-ready`).
- Обновлен `docs/RELEASE_OPERATIONS_CHEATSHEET.md`: добавлены ссылки на `STAGE2_100_COMMIT_READY.md` и `COMMIT_READY_STAGE2_SIGNOFF.md`.
- Добавлен `scripts/docs-link-check.ps1` + Makefile-цель `docs-link-check-win` для проверки локальных markdown-ссылок; добавлен раздел `Docs sanity` в `docs/RELEASE_OPERATIONS_CHEATSHEET.md`.
- Обновлены `README.md` и `docs/README.md`: добавлены команды быстрого запуска `docs-link-check` перед коммитом.
- Добавлен агрегирующий статус-скрипт `scripts/stage2-signoff-status.ps1` и Makefile-цель `stage2-signoff-status-win` (closure + docs sanity + P0 preflight одной командой); добавлен раздел в `docs/RELEASE_OPERATIONS_CHEATSHEET.md`.
- Обновлены `README.md`, `docs/README.md` и `docs/P0_SIGNOFF_RUNBOOK.md`: добавлены команды запуска `stage2-signoff-status` как единой точки контроля готовности Stage2 sign-off.
- `.gitignore`: добавлен каталог `build/` для локальных и релизных артефактов (скрипты сборки выводят в `build/release/`); корневой `release/` в ignore для совместимости со старыми локальными путями; добавлены шаблоны `security-report-{redacted,unredacted}-*.html` в корне (ручные прогоны `--security-report-file auto`).

### D-Track evidence (template for release notes)

При релизе с изменениями topology/export hardening рекомендуется фиксировать:

- Smoke/CI:
  - PASS `smoke-d-track-topology-export` (`.sh/.ps1`)
  - PASS job `D-Track Smoke (Topology Export)`
  - URL CI run
- Export consistency:
  - эквивалентность множеств узлов/связей между `json` и `graphml`
  - наличие `source_type`/`confidence`/`evidence` в GraphML
- Graphviz fallback:
  - корректный экспорт `png/svg` при наличии `dot`
  - fallback в `json` при отсутствии `dot`
- External compatibility:
  - yEd import PASS
  - Gephi import PASS

### D-Track Evidence (current snapshot)

- Smoke / CI:
  - [x] Windows smoke: `.\scripts\smoke-d-track-topology-export.ps1` PASS
  - [ ] Linux/macOS smoke: `./scripts/smoke-d-track-topology-export.sh` (pending)
  - [ ] CI job `D-Track Smoke (Topology Export)` (pending)
  - [ ] CI URL: pending
- Export Consistency (`json` vs `graphml`):
  - [x] Node-set equivalence: PASS
  - [x] Edge-set equivalence: PASS
  - [x] GraphML metadata keys present: `source_type`, `confidence`, `evidence`
- Graphviz Fallback:
  - [x] Without `dot`: command does not fail, fallback JSON is generated, diagnostic message is present
  - [ ] With `dot`: direct `png/svg` generation (pending)
- External Compatibility:
  - [ ] yEd import PASS (pending)
  - [ ] Gephi import PASS (pending)

## [1.0.4] - 2026-03-27

### Добавлено
- **Формализованный SNMP отчет в topology режиме:**
  - Новый API `CollectWithReport(...)` в `internal/snmpcollector`
  - Метрики: `TotalSNMPTargets`, `Connected`, `Partial`, `Failed`
  - Детализация ошибок по устройствам (`connect_error`, `query_error`)
- **Модель происхождения/достоверности связей в топологии:**
  - Поля `Link.SourceType` (`lldp|fdb|inferred`)
  - Поля `Link.Confidence` (`high|medium|low`)
  - Поле `Link.Evidence` для диагностируемости
- **Regression smoke-проверки CLI:**
  - `scripts/smoke-cli-no-topology.sh` / `.ps1`
  - `scripts/smoke-cli-topology.sh` / `.ps1`

### Изменено
- **Улучшена дедупликация связей LLDP/FDB:**
  - При конфликте для одной пары endpoint выбирается связь с более высоким confidence
  - LLDP-связи имеют приоритет над FDB при равном endpoint наборе
- **CLI и GUI переведены на расширенный SNMP flow:**
  - Используется `CollectWithReport(...)` вместо "немого" сбора
  - В интерфейсах выводится итог SNMP-опроса (ok/partial/failed)
- **Документация синхронизирована с текущей реализацией:**
  - Обновлены `README.md`, `docs/USER_GUIDE.md`, `docs/TECHNICAL.md`, `docs/ARCHITECTURE.md`

### Исправлено
- **Фильтрация MAC-адресов в FDB-логике топологии:**
  - Исправлена обработка multicast через проверку I/G бита первого байта
  - Отфильтрованы `broadcast` и `00:00:00:00:00:00`
  - Исключены self-MAC связи коммутатора
- **Устойчивость GUI при длительном построении топологии:**
  - Блокировка действий построения/сохранения/превью на время SNMP+Build
  - Возврат кнопок в рабочее состояние после завершения/ошибки

## [1.0.3] - 2026-02-27

### Добавлено
- **Улучшенное отображение результатов в GUI:**
  - Результаты сканирования теперь отображаются в табличном формате
  - Таблица устройств с колонками: HostName / IP / MAC / Порты / Протокол / Тип устройства / Производитель
  - Сетевая аналитика в виде таблицы протоколов (Telnet, SSH, FTP, HTTP, HTTPS, SMB и т.д.)
  - Таблица типов устройств (Network Device / Computer / Server)
- **Новые режимы работы в консольном приложении:**
  - Режим 1: Не закрывать окно по окончании процесса сканирования (ожидание нажатия Enter)
  - Режим 2: Автоматическое сохранение результатов рядом с исполняемым файлом в формате txt
  - Интерактивный выбор режима при запуске приложения

### Исправлено
- **Критические исправления в скриптах сборки:**
  - Добавлен `CGO_ENABLED=1` для всех GUI сборок (macOS, Linux) - Fyne требует CGO
  - Исправлен скрипт `build-macos.sh`: добавлен CGO для GUI и создание universal binary для GUI
  - Исправлен скрипт `build.sh`: добавлен CGO для всех GUI сборок
  - Исправлен `go.mod`: `github.com/jung-kurt/gofpdf/v2` теперь прямая зависимость
- **Обновлена документация:**
  - Обновлена версия в "Инструкция по эксплуатации.md" до 1.0.3
  - Исправлены несоответствия версий в документации

### Улучшено
- Расширен маппинг типов устройств для корректной группировки в аналитике
- Улучшена структура отображения результатов (таблицы вместо списков)
- Имена файлов результатов включают дату и время сканирования
- Улучшена обработка ошибок в скриптах сборки для macOS

## [1.0.2] - 2026-02-27

### Исправлено
- **Критическое исправление зависаний в Windows:**
  - Исправлено зависание при сканировании портов (этап 2)
  - Добавлены таймауты для всех сетевых операций:
    - DNS запросы (`net.LookupAddr`) - таймаут 2 секунды
    - ARP команды в Windows (`arp -a`) - таймаут 3 секунды
    - Получение сетевых интерфейсов (`net.Interfaces`) - таймаут 3-5 секунд
    - Получение адресов интерфейсов (`iface.Addrs`) - таймаут 1-2 секунды
  - MAC адрес и hostname теперь получаются асинхронно и не блокируют сканирование портов
  - Улучшена функция `IsPortOpen` с использованием `net.Dialer` для лучшей работы в Windows
  - Добавлена более частая проверка контекста отмены в цикле сканирования портов
  - Ограничена частота обновления прогресса (каждые 5 хостов) для предотвращения блокировки UI
  - Улучшено закрытие TCP соединений

## [1.0.1] - 2026-02-27

### Исправлено
- Исправлена ошибка "Error in Fyne call thread" при проверке доступности хостов
  - Все обновления UI из горутин теперь обернуты в `fyne.Do()` для выполнения в главном потоке
  - Исправлены обновления прогресса сканирования
  - Исправлены обновления результатов сканирования
  - Исправлены периодические обновления UI
  - Исправлена обработка таймаутов
  - Исправлено автоопределение сети

## [1.0.0] - 2024-12-27

### Добавлено
- CLI версия сканера локальной сети
- GUI версия с графическим интерфейсом (Fyne)
- Автоматическое определение локальной сети
- Сканирование активных хостов
- Сканирование TCP портов
- Определение MAC адресов через ARP
- Определение типов устройств по открытым портам
- Определение производителя по MAC адресу (OUI)
- Детальная аналитика по протоколам и портам
- Красивый табличный вывод результатов
- Сохранение результатов в файл (GUI версия)
- Кроссплатформенная поддержка (Windows, macOS, Linux)
- Многопоточное сканирование с настраиваемым количеством потоков
- Обработка сигналов для корректного завершения
- Подробная документация

### Технические детали
- Использование Go 1.21+ (на момент релиза 1.0.0)
- Библиотеки: gopacket, go-pretty, fyne
- Модульная архитектура
- Параллельное сканирование через горутины

### Известные ограничения
- Только TCP порты (UDP не поддерживается на момент релиза 1.0.0)
- MAC адреса могут не определяться без прав администратора
- Эвристическое определение типов устройств

