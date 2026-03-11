# selectel_log

Линтер для Go, анализирующий лог-записи и проверяющий их соответствие установленным правилам. Работает с логгерами `log/slog` и `go.uber.org/zap`.
Подключается как модульный плагин к [golangci-lint v2](https://golangci-lint.run/).

## Правила

### Правило 1: Лог-сообщения должны начинаться со строчной буквы

```go
// ❌ Неправильно
slog.Info("Starting server on port 8080")

// ✅ Правильно
slog.Info("starting server on port 8080")
```

### Правило 2: Лог-сообщения должны быть только на английском языке

```go
// ❌ Неправильно
slog.Info("запуск сервера")

// ✅ Правильно
slog.Info("starting server")
```

### Правило 3: Лог-сообщения не должны содержать спецсимволы или эмодзи

```go
// ❌ Неправильно
slog.Info("server started! 🚀")

// ✅ Правильно
slog.Info("server started")
```

### Правило 4: Лог-сообщения не должны содержать потенциально чувствительные данные

```go
// ❌ Неправильно
slog.Info("user password: " + password)

// ✅ Правильно
slog.Info("user authenticated successfully")
```

Отслеживаемые ключевые слова: `password`, `passwd`, `secret`, `token`, `api_key`, `apikey`, `auth`, `credential`.

## Поддерживаемые логгеры

- **log/slog** — `Info`, `Debug`, `Warn`, `Error`, `Log`, `LogAttrs`, `*Context`
- **go.uber.org/zap** — `Logger` и `SugaredLogger` (`Info`, `Infof`, `Infow` и т.д.)

## Быстрый старт

### 1. Добавьте `.custom-gcl.yml` в корень вашего проекта

```yaml
version: v2.11.3
plugins:
  - module: 'github.com/FireFly4ik/selectel-linter'
    import: 'github.com/FireFly4ik/selectel-linter'
    version: 'v0.1.0'
```

### 2. Добавьте `.golangci.yml` в корень вашего проекта

```yaml
version: "2"
linters:
  default: none
  enable:
    - selectel_log

  settings:
    custom:
      selectel_log:
        type: module
        original-url: github.com/FireFly4ik/linter-test
        settings:
          disable-upper-case: false # Отключить проверку на использование заглавных букв
          disable-non-english: false # Отключить проверку на неанглийский язык
          disable-sensitive-data: false # Отключить проверку на чувствительные данные
          disable-default-sensitive-data: false # Отключить проверку на стандартные шаблоны чувствительных данных
          custom-sensitive-data-patterns: # Добавить свои шаблоны для чувствительных данных
            - "pssword"

issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  uniq-by-line: false
  fix: false # true для применения автоматических исправлений
```

### 3. Соберите и запустите

```bash
# Установите golangci-lint (если ещё не установлен)
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.3

# Скачайте зависимости
go mod tidy

# Соберите кастомный golangci-lint с плагином
golangci-lint custom

# Очистите кеш (опционально)
golangci-lint cache clean

# Запустите линтер
./custom-gcl run ./...
```

## Настройки

| Параметр | Тип | По умолчанию | Описание |
|---|---|---|---|
| `disable-upper-case` | `bool` | `false` | Отключить правило 1 (заглавные буквы) |
| `disable-non-english` | `bool` | `false` | Отключить правила 2–3 (не англ. символы, спецсимволы) |
| `disable-sensitive-data` | `bool` | `false` | Отключить правило 4 (чувствительные данные) |
| `disable-default-sensitive-data` | `bool` | `false` | Отключить встроенные ключевые слова |
| `custom-sensitive-data-patterns` | `[]string` | `[]` | Дополнительные паттерны для правила 4 |

## Автоисправление

Линтер поддерживает `SuggestedFixes` для правил 1–3:

- **Правило 1**: приводит первую букву к нижнему регистру
- **Правила 2–3**: удаляет недопустимые символы

Для применения используйте флаг `fix: true` в `.golangci.yml`.

## CI/CD

Готовые примеры конфигураций находятся в папке [`ci_cd/`](ci_cd/):

- **GitHub Actions** — [`ci_cd/.github/workflows/ci.yml`](ci_cd/.github/workflows/ci.yml)
- **GitLab CI** — [`ci_cd/.gitlab-ci.yml`](ci_cd/.gitlab-ci.yml)

Скопируйте нужный файл в свой проект и адаптируйте при необходимости.

## Тестирование

```bash
go test -v ./...
```

## Структура проекта

```
selectel-linter/
├── selectel-log.go              # Определение плагина и настроек
├── selectel-log-checker.go      # Реализация правил проверки
├── selectel-log-checker_test.go # Тесты
├── testdata/                    # Тестовые данные
│   └── src/
│       ├── rule1/               # Тесты правила 1
│       ├── rule2/               # Тесты правила 2
│       ├── rule3/               # Тесты правила 3
│       ├── rule4/               # Тесты правила 4
│       └── combo/               # Комбинированные тесты
├── ci_cd/                       # Примеры CI/CD конфигураций
│   ├── .github/workflows/ci.yml # GitHub Actions
│   └── .gitlab-ci.yml           # GitLab CI
├── .golangci.yml                # Конфиг линтера (для разработки)
├── .golangci.example.yml        # Пример конфига для пользователей
├── .custom-gcl.yml              # Конфиг сборки кастомного golangci-lint
├── Makefile
├── go.mod
└── go.sum
```

## Требования

- Go 1.24+
- golangci-lint v2.11.3+
