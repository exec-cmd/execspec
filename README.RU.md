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

`execspec` объединяет локальную Go-утилиту `xspec` и навык для ИИ-агентов, который ведёт приватную, скрытую от git папку `spec/` рядом с кодом. Бинарник не делает сетевых и LLM-запросов: агент сам читает и обновляет Markdown-файлы, а вы управляете решениями в чате.

Когда проект вырастает больше пары файлов, работа с агентами начинает рассыпаться: после сброса контекста забываются ограничения, правки вносятся без проверки границ, а планы теряются в переписке. Тяжёлые SDD-инструменты отвечают на это многостраничными формами, которые быстро забрасывают. `execspec` держит базу короткой, чтобы агент перечитывал её на старте каждой сессии, и выносит весь контроль в чат.

- **Локальный один бинарник** — никаких LLM-вызовов и сетевых запросов, только работа с Markdown.
- **Приватная папка `spec/`** — автоматически добавляется в `.gitignore` и не засоряет репозиторий.
- **Встроенный навык агента** — ставится глобально или на проект для `claude`, `antigravity`, `agents` или `all`.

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

Скрипт скачивает `xspec` под вашу платформу и спрашивает, установить ли встроенный навык глобально. Позже навык можно поставить или обновить вручную через `xspec install global` или `xspec install project` с выбором агентов (`claude`, `antigravity`, `agents` или `all`).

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

Руками редактировать `spec/` и запускать `xspec` почти не нужно. После установки навыка работа идёт через чат:

1. **Старт в проекте.** При первом запуске агент изучает код, задаёт несколько вопросов и собирает черновики `SPEC.md` и `SYSTEM.md` на подтверждение.
2. **Фиксация идей.** Баги, расхождения со спекой и идеи фич скидываются в чат. Простые задачи записываются сразу; размытые или рискованные проходят короткое интервью.
3. **Контроль до кода.** Мелкие правки в одно предложение делаются сразу. Крупные задачи оформляются как пронумерованное обновление со ссылками на идеи, а перед правкой кода агент показывает в чате короткий план (до 10 строк).
4. **Актуальная спека.** Если код расходится с `SYSTEM.md` или `SPEC.md`, агент сообщает об этом в чате. Перед закрытием обновления он актуализирует `SYSTEM.md`, запускает проверки, переносит обновление и связанные идеи в архив и дописывает `HISTORY.md`.

### Что лежит в `spec/`

Команда `xspec init` создаёт приватную папку `spec/` и добавляет `/spec/` в `.gitignore`:

```text
spec/
  SPEC.md       # конституция: Goal, Always, Ask first, Never, Stack, Glossary
  SYSTEM.md     # устройство программы (1-2 экрана): как работает, инварианты, границы
  HISTORY.md    # история завершённых обновлений (свежие сверху)
  ideas/        # ненумерованные идеи: idea, bug или drift
  updates/      # пронумерованные обновления (001-...) со ссылками на идеи
  archive/      # закрытые обновления и закрытые/отклонённые идеи
```

## Документация

Документация ведётся на английском языке.

- [Usage](docs/user/usage.md): команды CLI, флаги и пути установки навыка
- [Workflow](docs/user/workflow.md): форматы файлов, правила конституции, интервью, drift и обновления
- [Architecture](docs/dev/architecture.md): устройство пакетов и внутренняя логика (см. также [AGENTS.md](AGENTS.md))
