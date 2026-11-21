# Справочник CLI

> **Дата:** 2026-11-19
> **Бинарь:** `network-scanner` (исходники `cmd/network-scanner/`, cobra `network-scanner`).
> **Формат:** `network-scanner <команда> [подкоманда] [флаги] [аргументы]`.
> **Справка в терминале:** `network-scanner --help`, `network-scanner <команда> --help`.

## Общие флаги (root commands)

Cobra добавляет к каждой команде:

| Флаг | Описание |
|------|----------|
| `-h, --help` | справка по команде |

Корневая команда (`cmd/network-scanner/cmd/root.go`) регистрирует подкоманды: `scan`, `inventory`, `remote-exec`, `device-control`, `gui`, `version`, `plugins` (см. `cmd/root.go` и `cmd/plugins.go`).

## Версия и сборка

### `version`

```bash
network-scanner version
```

Возвращает версию, время сборки и коммит Git (линкуется через `-ldflags` в `release-build/make.ps1`).

## `scan` — однократное сканирование

```bash
network-scanner scan [flags]
```

Флаги cobra:

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-n, --network <CIDR>` | `""` | CIDR сеть (например, `192.168.1.0/24`) |
| `-p, --ports <range>` | `1-1000` | Диапазон портов (`80,443,8080`, `1-1000`, комбинации) |
| `-t, --timeout <sec>` | `2` | Таймаут в секундах |
| `--threads <n>` | `50` | Количество потоков |
| `--show-closed` | `false` | Показывать закрытые порты |
| `-u, --udp` | `false` | Включить UDP-сканирование |
| `--grab-banners` | `false` | Собирать баннеры/версии сервисов |
| `--os-detect-active` | `false` | Активные эвристики определения ОС |
| `--verbose-port-logs` | `false` | Детальные логи по портам |
| `--security` | `false` | Анализ безопасности после сканирования |
| `--topology` | `false` | Построить топологию после сканирования |
| `--inventory-save` | `false` | Сохранить результат в inventory |
| `--inventory-id <id>` | auto | ID снапшота для inventory |
| `--snmp` | `false` | Включить SNMP-опрос устройств |
| `--snmp-community <c>` | `public` | SNMP community |
| `--snmp-timeout <sec>` | `2` | Таймаут SNMP |
| `--hosts-file <path>` | `""` | Файл с целями (IP, CIDR, ranges) |
| `--export-html` | `false` | Экспорт результатов в HTML |
| `--export-xml` | `false` | Экспорт результатов в XML |
| `--json` | `false` | Вывод результатов в JSON формате |

> Если `--network` не указан, сеть определяется автоматически (или читается из `--hosts-file`).

Примеры:

```bash
# Автоопределение сети
network-scanner scan

# Явная CIDR + UDP + баннеры
network-scanner scan -n 192.168.1.0/24 --udp --grab-banners

# JSON в stdout
network-scanner scan -n 10.0.0.0/24 --json

# Топология + SNMP
network-scanner scan -n 192.168.1.0/24 --topology --snmp --snmp-community public

# Экспорт в HTML
network-scanner scan -n 192.168.1.0/24 --export-html

# Сохранение в inventory
network-scanner scan -n 192.168.1.0/24 --inventory-save --inventory-id home

# Из файла целей
network-scanner scan --hosts-file targets.txt --export-html
```

### REST API (`--api`)

REST API запускается через отдельный режим main.go (см. `api_flags.go`, `api_token.go`) до диспетчера cobra:

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `--api` | `false` | запустить REST API (`:8080`) |
| `--api-token <t>` | env `NETWORK_SCANNER_API_TOKEN` | Bearer-токен |
| `--api-tls-cert <p>` | — | путь к PEM-сертификату |
| `--api-tls-key <p>` | — | путь к PEM-ключу |

Если токен не задан ни флагом, ни env — API работает **без аутентификации** (в stderr предупреждение). Если заданы и сертификат, и ключ — сервер поднимает **HTTPS**, иначе HTTP (в stderr предупреждение).

```bash
# API + токен
network-scanner --api --api-token secret

# HTTPS API
network-scanner --api --api-tls-cert /etc/ssl/cert.pem --api-tls-key /etc/ssl/key.pem
```

## `inventory` — история сканов

```bash
network-scanner inventory [subcommand] [flags]
```

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `--db <path>` | `inventory/network_inventory.db` | путь к SQLite базе |

Подкоманды:

| Подкоманда | Аргументы | Описание |
|------------|-----------|----------|
| `list` | `[limit]` | последние N снапшотов (по умолчанию 10, `0` — все) |
| `diff` | `<idA> <idB>` | разница хостов между снапшотами |
| `save` | — | сохранить текущий снимок инвентаря |

Флаги `list`:

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `--limit <n>` | `10` | максимум снапшотов (0 — без ограничения) |

Флаги `diff`:

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `--history` | `false` | использовать формат вывода истории (comparator) |

Флаги `save`:

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `--id <id>` | auto `scan-<unix>` | ID снапшота |
| `--hosts-file <path>` | `""` | файл с целями вместо живого сканирования |
| `--network <CIDR>` | `""` | CIDR для сканирования перед сохранением |
| `--ports <range>` | `1-1000` | диапазон портов сканирования |
| `--timeout <sec>` | `2` | таймаут сканирования |
| `--threads <n>` | `50` | количество потоков сканирования |

Примеры:

```bash
network-scanner inventory list
network-scanner inventory list 25 --db inventory/network_inventory.db
network-scanner inventory diff scan-1 scan-2
network-scanner inventory save --network 192.168.1.0/24 --ports 1-1000 --id home
```

## `remote-exec` — удалённое выполнение команд (SSH/WMI/WinRM)

```bash
network-scanner remote-exec [flags]
```

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-t, --transport <tr>` | `""` | транспорт: `ssh`, `wmi`, `winrm` |
| `-T, --target <host>` | `""` | целевой хост/IP |
| `-u, --user <name>` | `""` | пользователь |
| `-p, --pass <pwd>` | `""` | пароль |
| `-c, --command <cmd>` | `""` | команда для выполнения |
| `--allow-hosts <csv>` | `""` | список разрешённых хостов (CSV) |
| `--allow-commands <csv>` | `""` | список разрешённых команд (CSV) |
| `--policy-file <path>` | `""` | файл политики (allowlist) |
| `--policy-strict` | `false` | строгая политика |
| `--consent <token>` | `""` | явное согласие: `I_UNDERSTAND` |
| `--dry-run` | **`true`** | только проверка политики без выполнения |
| `--execute` | `false` | реально выполнить команду (требует `--consent I_UNDERSTAND`) |
| `--timeout <sec>` | `5` | таймаут в секундах |
| `--audit-log <path>` | `""` | путь к audit-логу (JSONL) |

> ⚠️ `--dry-run` по умолчанию `true` — для реального выполнения нужно явно указать `--execute --consent I_UNDERSTAND`. Флаги `--dry-run` и `--execute` взаимоисключающие.

Примеры:

```bash
# Пробный прогон (печатает, что было бы выполнено)
network-scanner remote-exec --transport ssh --target 10.0.0.5 --command "uptime"

# Реальное выполнение
network-scanner remote-exec --transport ssh --target 10.0.0.5 --command "uptime" \
    --allow-hosts 10.0.0.5 --allow-commands "uptime" --execute --consent I_UNDERSTAND \
    --audit-log remote-exec.jsonl

# С паролем
network-scanner remote-exec -t ssh -T 10.0.0.1 -u admin -p secret -c "df -h" \
    --allow-hosts 10.0.0.1 --allow-commands "df -h" --execute --consent I_UNDERSTAND
```

## `device-control` — управление устройствами через HTTP API

```bash
network-scanner device-control [flags]
```

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-a, --action <a>` | `""` | действие: `status`, `reboot` |
| `-T, --target <url>` | `""` | HTTP(S) endpoint устройства |
| `--vendor <v>` | `generic-http` | провайдер: `generic-http`, `tp-link-http` |
| `-u, --user <name>` | `""` | username |
| `-p, --pass <pwd>` | `""` | password |
| `--confirm <token>` | `""` | подтверждение reboot: `I_UNDERSTAND` |
| `--timeout <sec>` | `10` | таймаут запроса |
| `--audit-log <path>` | `""` | путь к audit-логу (JSONL) |

> ⚠️ Для `reboot` требуется `--confirm I_UNDERSTAND`.

Примеры:

```bash
# Статус устройства
network-scanner device-control --action status --target http://192.168.1.1

# Удалённый перезапуск (с подтверждением)
network-scanner device-control -a reboot -T http://192.168.1.1 --confirm I_UNDERSTAND --audit-log audit.jsonl
```

## `gui` — графический интерфейс

```bash
network-scanner gui
```

Запускает GUI-приложение (Fyne). В сборке без build-тега `gui` команда выводит сообщение о необходимости отдельной сборки.

## `plugins` — управление плагинами

```bash
network-scanner plugins [subcommand]
```

| Подкоманда | Описание |
|------------|----------|
| `list` | каталоги поиска и таблица плагинов (имя, тип, версия, статус) |

Примеры:

```bash
network-scanner plugins list
```

Каталоги поиска: env `NETWORK_SCANNER_PLUGINS_DIR` (список через разделитель ОС), `./plugins` и пользовательский конфигурационный каталог.

## Экспорт и форматирование

### JSON

`--json` доступен в `scan` (включает JSON в stdout без цветного вывода).

### HTML

`--export-html` в `scan` сохраняет HTML-отчёт.

### XML

`--export-xml` в `scan` сохраняет XML-отчёт.

## Ссылки

- [README](README.md) — обзор
- [USER_GUIDE](USER_GUIDE.md) — пользовательское руководство
- [ARCHITECTURE](ARCHITECTURE.md) — архитектура
- [TECHNICAL](TECHNICAL.md) — технические детали
- [ROADMAP](ROADMAP.md) — план развития
