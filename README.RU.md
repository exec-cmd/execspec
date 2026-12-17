<div align="center">
  <img src="assets/logo.png" alt="execspec logo" width="128" />
  <h1>execspec</h1>
  <p>Лёгкий spec-driven подход для разработки с ИИ-агентами.</p>

  <p>
    <a href="https://github.com/exec-cmd/execspec/actions/workflows/ci.yml"><img src="https://github.com/exec-cmd/execspec/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
    <a href="https://github.com/exec-cmd/execspec/releases"><img src="https://img.shields.io/github/v/release/exec-cmd/execspec" alt="Release" /></a>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.27+" /></a>
    <a href="docs/user/workflow.md"><img src="https://img.shields.io/badge/local--first-без%20LLM%20и%20сети-informational" alt="Local first" /></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT" /></a>
  </p>

  <p>
    <a href="README.md">English</a> · <strong>Русский</strong>
    &nbsp;|&nbsp;
    <a href="#установка">Установка</a> · <a href="#использование">Использование</a> · <a href="#документация">Документация</a>
  </p>
</div>

## О программе

> [!WARNING]
> Проект в ранней разработке. Форматы файлов и команды могут меняться между минорными версиями без обратной совместимости.

`execspec` объединяет локальную Go-утилиту `xspec` и три встроенных навыка для ИИ-агентов (`execspec`, `execspec-interview`, `execspec-sync`), которые ведут приватную, скрытую от git папку `spec/` рядом с кодом. Бинарник не делает сетевых и LLM-запросов: агент поддерживает живую спецификацию и идеи, а вы управляете решениями в чате.

Когда проект вырастает больше пары файлов, работа с агентами начинает рассыпаться: после сброса контекста теряются ограничения, код расходится со спекой, а агент бросается писать код до прояснения требований. `execspec` держит компактное описание системы (`SYSTEM.md` в маленьких проектах и директория `system/` в больших), разделяет идеи на `raw` и `ready` и подстраивает стиль общения под ваш уровень знаний и язык из настроек.

- **Локальный один бинарник** — никаких LLM-вызовов и сетевых запросов, только работа с Markdown.
- **Приватная папка `spec/`** — автоматически добавляется в `.gitignore` и не засоряет репозиторий.
- **Три встроенных навыка** — `execspec`, `execspec-interview` и `execspec-sync` ставятся одной командой для `claude`, `antigravity`, `agents` или `all`.
- **Настройки без стартовых опросов** — задайте `level`, `lang` и `spec_lang` один раз через `xspec config`.

## Скриншоты

<p align="center">
  <img src="assets/screenshots/workflow.png" alt="Рабочий процесс xspec" width="820" />
</p>

<p align="center">
  <img src="assets/screenshots/help.png" alt="Справка xspec" width="820" />
</p>

## Установка

### Linux / macOS

```sh
curl -fsSL https://raw.githubusercontent.com/exec-cmd/execspec/main/install.sh | sh
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/exec-cmd/execspec/main/install.ps1 | iex
```

Скрипт скачивает `xspec` под вашу платформу и спрашивает, установить ли встроенные навыки глобально. Позже их можно поставить или обновить вручную через `xspec install global` или `xspec install project` с выбором агентов (`claude`, `antigravity`, `agents` или `all`).

### Другие способы

**GitHub Releases:** скачайте готовый бинарник из [Releases](https://github.com/exec-cmd/execspec/releases).

**go install:**

```sh
go install github.com/exec-cmd/execspec/src/xspec@latest
```

**Сборка из исходников:**

```sh
git clone https://github.com/exec-cmd/execspec.git
cd execspec
make build        # -> build/bin/xspec
```

## Использование

### Как проходит работа с агентом

1. **Настройте один раз.** Задайте уровень знаний и язык через `xspec config set level expert` и `xspec config set lang ru` (для отдельного проекта можно переопределить через `--local`).
2. **Инициализация и синхронизация без опросов.** При вызове `execspec` в проекте без `spec/` агент сам создаёт структуру и собирает `SYSTEM.md` (или `system/` для больших проектов) по коду. Навык `execspec-sync` подгоняет спеку к коду или находит и устраняет расхождения кода со спекой.
3. **Идеи `raw` и `ready`.** Баги, расхождения (`drift`) и идеи фич хранятся в `spec/ideas/`. Если приложить `raw`-идею к промпту, агент проведёт структурированное интервью через `execspec-interview` (с вариациями под инженерную разработку, вайбкодинг, продукт/дизайн и исследования/операции) и переведёт идею в `ready`.
4. **Реализация `ready`-идей.** Если приложить `ready`-идею к промпту, агент сразу реализует её или исправит баг, проверит `## Closing criteria`, обновит `SYSTEM.md`/`system/` и архивирует идею командой `xspec done <slug>`.

### Что лежит в `spec/`

Команда `xspec init` создаёт приватную папку `spec/` и добавляет `/spec/` в `.gitignore`:

```text
spec/
  SYSTEM.md      # устройство системы (1-2 экрана) — в больших проектах вырастает в spec/system/
  ideas/         # открытые идеи: <slug>.md (kind: idea|bug|drift, status: raw|ready)
  archive/       # закрытые и отклонённые идеи
  config.yaml    # опциональное переопределение level, lang, spec_lang для проекта
```

## Документация

Документация ведётся на английском языке.

- [Usage](docs/user/usage.md): команды CLI, флаги, настройки и пути установки навыков
- [Workflow](docs/user/workflow.md): форматы файлов, переход `SYSTEM.md` -> `system/`, идеи `raw`/`ready`, интервью и синхронизация
- [Architecture](docs/dev/architecture.md): устройство пакетов и внутренняя логика (см. также [AGENTS.md](AGENTS.md))
