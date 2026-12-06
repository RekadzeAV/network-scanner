# Документация Network Scanner

Индекс документации проекта. Канонический статус работ — [ROADMAP.md](ROADMAP.md).

> **Дата актуализации:** 2026-11-19
> **Стек:** Go 1.25 · Fyne v2.7.1 · Cobra v1.10 · modernc.org/sqlite
> **Ветка разработки:** `feature/gui-responsive-layout-14-34`

## Основные документы

| Документ | Назначение |
|----------|-----------|
| [../README.md](../README.md) | **Главный документ проекта** — обзор, возможности, быстрый старт |
| [ROADMAP.md](ROADMAP.md) | Канонический roadmap: выполнено / в работе / план |
| [USER_GUIDE.md](USER_GUIDE.md) | Руководство пользователя (GUI + CLI, профили макета, диагностика) |
| [GUI.md](GUI.md) | Архитектура GUI: контроллеры, режимы окна, профили компоновки, темы |
| [CLI_REFERENCE.md](CLI_REFERENCE.md) | Справочник CLI-команд и флагов (cobra) |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Архитектура: слои, поток данных, eventbus, platform, метрики |
| [TECHNICAL.md](TECHNICAL.md) | Технические детали: алгоритмы, зависимости, ограничения |
| [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) | Дерево каталогов и назначение пакетов |
| [../CHANGELOG.md](../CHANGELOG.md) | История изменений |
| [PROJECT_PROMPT.md](PROJECT_PROMPT.md) | Единый промт/технический контекст проекта |

## Установка, сборка, запуск

| Документ | Назначение |
|----------|-----------|
| [INSTALL.md](INSTALL.md) | Установка (кроссплатформенно) |
| [INSTALL_WINDOWS.md](INSTALL_WINDOWS.md) | Установка на Windows |
| [INSTALL_LINUX_CROSS_COMPILER.md](INSTALL_LINUX_CROSS_COMPILER.md) | Кросс-сборка Windows→Linux |
| [QUICKSTART-macOS.md](QUICKSTART-macOS.md) | Быстрый старт на macOS |
| [QUICKSTART_WINDOWS_BUILD.md](QUICKSTART_WINDOWS_BUILD.md) | Быстрая сборка на Windows |
| [BUILD_REQUIREMENTS_WINDOWS.md](BUILD_REQUIREMENTS_WINDOWS.md) | Требования к сборке на Windows |
| [BUILD_STRUCTURE.md](BUILD_STRUCTURE.md) | Структура каталогов релизной сборки |
| [CROSS_COMPILATION_WINDOWS.md](CROSS_COMPILATION_WINDOWS.md) | Кросс-компиляция с Windows |
| [CROSS_COMPILATION_QUICKREF.md](CROSS_COMPILATION_QUICKREF.md) | Краткий справочник кросс-компиляции |
| [SETUP_WINDOWS_CROSS_COMPILE.md](SETUP_WINDOWS_CROSS_COMPILE.md) | Настройка окружения кросс-сборки |
| [GIT_SETUP.md](GIT_SETUP.md) | Настройка Git |
| [deployment.md](deployment.md) | Развёртывание (systemd, .deb/.rpm, Docker) |

**Релизный путь артефактов:** `release-build/test/` (тестовые) и `release-build/release/` (релизные). Сборка — `release-build/make.ps1` или `make gui` / `make cli`.

## Качество, UI/UX, безопасность

| Документ | Назначение |
|----------|-----------|
| [GUI_DESIGN_RECOMMENDATIONS.md](GUI_DESIGN_RECOMMENDATIONS.md) | Рекомендации по дизайну GUI и чек-лист аудита |
| [UX_AUDIT.md](UX_AUDIT.md) | Аудит UX |
| [GUI_SMOKE_CHECKLIST.md](GUI_SMOKE_CHECKLIST.md) | Чек-лист GUI smoke-проверок |
| [GRAPHML_COMPATIBILITY_CHECK.md](GRAPHML_COMPATIBILITY_CHECK.md) | Ручная проверка совместимости GraphML (yEd/Gephi) |
| [LOGGING.md](LOGGING.md) | Система логирования |
| [TEST_NETWORK_PROFILE.md](TEST_NETWORK_PROFILE.md) | Профиль тестовой сети |
| [swagger.yaml](swagger.yaml) | Спецификация REST API (требует regenerate под v2.3+) |
| [../SECURITY.md](../SECURITY.md) | Политика безопасности |

## Планы и отчётные документы цикла 2026-09-15

| Документ | Назначение |
|----------|-----------|
| [UNIFIED_OPTIMIZED_PLAN_2026-09-15.md](UNIFIED_OPTIMIZED_PLAN_2026-09-15.md) | Единый оптимизированный план работ |
| [THREE_PLANS_ANALYSIS_2026-09-15.md](THREE_PLANS_ANALYSIS_2026-09-15.md) | Сравнительный анализ трёх планов |
| [FINAL_PLAN_2026-09-15.md](FINAL_PLAN_2026-09-15.md) | Итоговый план цикла |

## Аудит и управление проектом

- [audit/README.md](audit/README.md) — серия аудит-отчётов (инвентаризация, C4, docs, traceability, tech debt, security, CI/CD, onboarding, maintenance)
- [adr/0001-project-governance.md](adr/0001-project-governance.md) — Architecture Decision Records
- [dev/README.md](dev/README.md) — документация разработчика (godoc-справка)
- [dev/BRANCH_PURPOSE.md](dev/BRANCH_PURPOSE.md) — назначение веток
- [dev/RULESETS.md](dev/RULESETS.md) — правила репозитория и CI

## Проверки и smoke-тесты

```bash
# Linux/macOS
make smoke            # GUI resolution smoke
make smoke-tools      # CLI tools smoke
make smoke-dtrack     # D-track topology export smoke
make smoke-all        # все smoke
make docs-link-check-win   # проверка относительных ссылок в docs/
```

```powershell
# Windows PowerShell
.\scripts\smoke-cli-tools.ps1
.\scripts\smoke-gui-resolution.ps1 -GuiExe .\release-build\test\network-scanner-gui.exe
.\scripts\docs-link-check.ps1
.\scripts\check-gui.ps1
```

Скрипты smoke для GUI печатают матрицу ручной проверки разрешений (`1366x768` … `3440x1440`, оконный и полноэкранный режимы) и критерии приёмки.

## Архив

Завершённые и устаревшие документы — в [archive/](archive/):

- `archive/2026-01-release-cycle/` — релизный цикл 1.0.x / stage2
- `archive/2026-04-docs-sync/` — синхронизация документации 2026-04
- `archive/2026-08-ui-tests/` — цикл UI-тестов 2026-08
- `archive/2026-09-audit/` — аудит и closure-чеклисты v2.0–v2.2
- `archive/2026-09-cycle/` — план цикла 2026-09
- `archive/2026-09-15-docs-sync/` — планы и отчёты, заменённые циклом 2026-09-15
- `archive/2026-09-21-gui-ux/` — заметки по GUI/UX
- `archive/2026-09-22-docs-cleanup/` — устаревшая инструкция по эксплуатации v1.0.x

## Поддержка

При возникновении проблем:

1. Убедитесь, что установлена Go **1.25** или выше.
2. Проверьте, что вы находитесь в локальной сети.
3. Для получения MAC-адресов на некоторых системах требуется запуск с правами администратора.
4. Для проблем с окном GUI (fullscreen, DPI, геометрия) включите диагностику: `NS_GEOM_LOG=1` — см. [USER_GUIDE.md](USER_GUIDE.md#диагностика-проблем-с-окном).
5. Подробная информация — [USER_GUIDE.md](USER_GUIDE.md).
