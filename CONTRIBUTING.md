# Contributing

Спасибо за вклад в `litellm-memory-mcp`.

## Локальная разработка

Требуется Go `1.27.5` и Docker для проверки контейнерного образа.

```bash
git clone https://github.com/ptrvsrg/litellm-memory-mcp.git
cd litellm-memory-mcp
go test ./...
go vet ./...
make lint
```

Для запуска сервера задайте `LITELLM_BASE_URL` и `LITELLM_API_KEY`, затем выполните:

```bash
go run ./cmd/server
```

## Перед pull request

- запустите `gofmt -w` для изменённых Go-файлов
- проверьте `go test -race ./...`
- проверьте `go vet ./...`
- проверьте `make lint`
- не добавляйте ключи, токены и другие секреты
- обновите документацию, если меняется публичное поведение
- добавьте тесты для новой логики

Pull request должен содержать небольшое описание проблемы и решения. Изменения должны оставаться сфокусированными на одной задаче.

## Стиль commit-сообщений

Используйте короткие сообщения в повелительном наклонении, например `Add memory prefix validation` или `Fix Docker startup documentation`.

## Обсуждение изменений

Для предложений и вопросов используйте GitHub Issues. Уязвимости описывайте по процедуре из `SECURITY.md`.
