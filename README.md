# litellm-memory-mcp

Автономная Go-обёртка MCP над LiteLLM `/v1/memory`. Сервер предоставляет `memory_upsert`, `memory_get`, `memory_list`, `memory_search` и
`memory_delete` через официальный `modelcontextprotocol/go-sdk`.

[![CI/CD](https://github.com/ptrvsrg/litellm-memory-mcp/actions/workflows/ci-cd.yml/badge.svg)](https://github.com/ptrvsrg/litellm-memory-mcp/actions/workflows/ci-cd.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ptrvsrg/litellm-memory-mcp.svg)](https://pkg.go.dev/github.com/ptrvsrg/litellm-memory-mcp)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## Структура проекта

```text
cmd/server/       # исполняемый сервер и выбор транспорта
internal/config/  # ENV-конфигурация
internal/keynorm/ # slugify, транслитерация и валидация ключей
internal/litellm/ # HTTP-клиент LiteLLM
internal/mcp/     # MCP tool-сервис
pkg/memory/       # общие типы и категории домена памяти
skills/           # кросс-агентный Agent Skill
rules/            # always-on инструкции для агентов
```

## Переменные окружения

| Переменная         | Обязательна | По умолчанию | Описание                                                               |
|--------------------|-------------|--------------|------------------------------------------------------------------------|
| `LITELLM_BASE_URL` | Да          | —            | Базовый URL LiteLLM Proxy, например `http://host.docker.internal:4000` |
| `LITELLM_API_KEY`  | Да          | —            | Virtual Key или Master Key с доступом к `/v1/memory`                   |
| `MEMORY_NAMESPACE` | Нет         | `""`         | Корневой slug-префикс изоляции, например `team-core`                   |
| `MCP_TRANSPORT`    | Нет         | `stdio`      | `stdio` или `http`                                                     |
| `MCP_PORT`         | Нет         | `8080`       | Порт Streamable HTTP режима                                            |
| `HTTP_TIMEOUT`     | Нет         | `15s`        | Таймаут запросов к LiteLLM, формат Go duration                         |
| `LOG_LEVEL`        | Нет         | `info`       | `debug`, `info`, `warn` или `error`                                    |

Все логи идут в stderr. Ключи нормализуются в нижний регистр, транслитерируются из кириллицы, очищаются до slug и проверяются на соответствие
`global:<category>:<topic>` или `project:<project>:<category>:<topic>`. Каждый сегмент ограничен 64 символами, полный ключ — 255 символами.

## Запуск локально

```bash
export LITELLM_BASE_URL=http://localhost:4000
export LITELLM_API_KEY=sk-...
go run ./cmd/server
```

Для HTTP транспорта:

```bash
MCP_TRANSPORT=http MCP_PORT=8080 go run ./cmd/server
```

MCP endpoint Streamable HTTP размещён на `http://localhost:8080/`.

## Docker

Собрать образ:

```bash
docker build -t litellm-memory-mcp .
```

Подключить локальный LiteLLM из контейнера в stdio режиме:

```bash
docker run --rm -i \
  --add-host=host.docker.internal:host-gateway \
  -e LITELLM_BASE_URL=http://host.docker.internal:4000 \
  -e LITELLM_API_KEY=sk-... \
  litellm-memory-mcp
```

Для общего HTTP-инстанса:

```bash
docker run --rm -p 8080:8080 \
  --add-host=host.docker.internal:host-gateway \
  -e LITELLM_BASE_URL=http://host.docker.internal:4000 \
  -e LITELLM_API_KEY=sk-... \
  -e MCP_TRANSPORT=http \
  litellm-memory-mcp
```

## Подключение к агентам

Для всех клиентов ниже нужен Docker-образ и доступ к LiteLLM Proxy. Перед запуском задайте значения подключения в окружении:

```bash
export LITELLM_BASE_URL=http://localhost:4000
export LITELLM_API_KEY=sk-...
export MEMORY_NAMESPACE=team-core
```

В примерах используется образ `ghcr.io/ptrvsrg/litellm-memory-mcp:latest`. Замените его на опубликованный образ вашего репозитория или на локальный `litellm-memory-mcp:latest`.

### Claude Code

Репозиторий содержит Claude Code plugin manifest в `.claude-plugin/plugin.json` и MCP-конфигурацию в `.mcp.json`. Для локальной проверки запустите Claude Code с директорией плагина:

```bash
claude --plugin-dir /path/to/litellm-memory-mcp
```

Claude Code возьмёт MCP-сервер из `.mcp.json`. Важно запускать Claude Code из окружения, где доступны `LITELLM_BASE_URL`, `LITELLM_API_KEY` и, при необходимости, `MEMORY_NAMESPACE`, потому что `.mcp.json` передаёт их в Docker через `-e NAME`.

Если плагин опубликован в GitHub marketplace, его можно установить из Claude Code:

```text
/plugin marketplace add ptrvsrg/litellm-memory-mcp
/plugin install litellm-memory@litellm-memory-mcp
```

Для Claude Desktop добавьте сервер в `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "litellm_memory": {
      "command": "docker",
      "args": [
        "run", "--rm", "-i",
        "--add-host=host.docker.internal:host-gateway",
        "-e", "LITELLM_BASE_URL=http://host.docker.internal:4000",
        "-e", "LITELLM_API_KEY=sk-...",
        "-e", "MEMORY_NAMESPACE=team-core",
        "ghcr.io/ptrvsrg/litellm-memory-mcp:latest"
      ]
    }
  }
}
```

После изменения конфигурации перезапустите Claude Desktop.

### OpenAI Codex

Добавьте stdio-сервер через CLI Codex:

```bash
codex mcp add litellm_memory -- \
  docker run --rm -i \
  --add-host=host.docker.internal:host-gateway \
  -e LITELLM_BASE_URL=http://host.docker.internal:4000 \
  -e LITELLM_API_KEY=sk-... \
  -e MEMORY_NAMESPACE=team-core \
  ghcr.io/ptrvsrg/litellm-memory-mcp:latest
```

Проверьте зарегистрированные MCP-серверы:

```bash
codex mcp list
```

Скилл можно установить из GitHub через встроенный `$skill-installer`:

```text
$skill-installer https://github.com/ptrvsrg/litellm-memory-mcp/tree/main/skills/litellm-memory
```

### Cursor

Создайте `.cursor/mcp.json` в проекте или измените глобальный `~/.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "litellm_memory": {
      "command": "docker",
      "args": [
        "run", "--rm", "-i",
        "--add-host=host.docker.internal:host-gateway",
        "-e", "LITELLM_BASE_URL",
        "-e", "LITELLM_API_KEY",
        "-e", "MEMORY_NAMESPACE",
        "ghcr.io/ptrvsrg/litellm-memory-mcp:latest"
      ],
      "env": {
        "LITELLM_BASE_URL": "http://host.docker.internal:4000",
        "LITELLM_API_KEY": "sk-...",
        "MEMORY_NAMESPACE": "team-core"
      }
    }
  }
}
```

Перезапустите Cursor или обновите MCP-серверы через палитру команд. Для установки скилла в проект можно скопировать `skills/litellm-memory` в `.cursor/skills/litellm-memory`, либо использовать общий CLI:

```bash
npx skills add ptrvsrg/litellm-memory-mcp --skill litellm-memory
```

### Проверка подключения

После подключения любой из клиентов должен увидеть пять инструментов:

```text
memory_upsert
memory_get
memory_list
memory_search
memory_delete
```

Для первого запроса удобно вызвать `memory_list` со `scope: "all"`, а затем проверить запись через `memory_upsert` и `memory_get`.

## CI/CD GitHub

Workflow `.github/workflows/ci-cd.yml` запускается для pull request, push в `main` или `master` и semver-тегов вида `v1.2.3`.

На этапе CI выполняются:

- проверка форматирования `gofmt`
- `golangci-lint` с конфигурацией `.golangci.yml`
- `go test -race -cover ./...`
- `go vet ./...`
- `go mod verify`
- `govulncheck` и `gosec`
- проверка Dockerfile и сборка контейнера
- сканирование контейнера Trivy по HIGH и CRITICAL уязвимостям

Публикация в GitHub Container Registry выполняется только для push-событий после успешных проверок. Для push в основную ветку создаются теги `main` или `master` и `sha-<commit>`. Для тега `v1.2.3` создаются `1.2.3`, `latest` и `sha-<commit>`.

Образ публикуется по адресу:

```text
ghcr.io/<owner>/litellm-memory-mcp
```

Для обновления версий Go-зависимостей, Docker base image и GitHub Actions добавлен Dependabot в `.github/dependabot.yml`.

## Инструменты

`memory_upsert` принимает `scope`, `project_name`, `category`, `topic`, `content` и `tags`. `memory_get` и `memory_delete` принимают полный ключ.
`memory_list` фильтрует по `scope`, проекту и категории. `memory_search` ищет в ключе, содержимом и тегах внутри выбранного scope.

При HTTP-ошибках LiteLLM MCP-результат содержит `isError: true`, текст ошибки и `status_code`. Ответ 404 для `memory_get` возвращается как обычный
текст `Memory key not found`, чтобы клиент мог обработать отсутствие записи без исключения.

## Проверка

```bash
make fmt-check
make lint
make test
make vet
go mod verify
```

## Open Source

Проект распространяется по лицензии MIT. Правила участия описаны в `CONTRIBUTING.md`, требования к поведению сообщества — в `CODE_OF_CONDUCT.md`, а процедура сообщения об уязвимостях — в `SECURITY.md`.

Для разработки доступны `Makefile`, шаблоны GitHub Issues и Pull Request. Зависимости Go, Docker base image и GitHub Actions обновляются Dependabot.
