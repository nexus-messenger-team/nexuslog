# NexusLog

Консольная утилита для просмотра логов API [Nexus](https://github.com/nexus-messenger-team/nexus), PostgreSQL и Redis.

## Запуск

Нужен Go 1.27.4. Из корня репозитория выполни `make build`. Для установки в Go bin используй `go install ./cmd/nexuslog`.

```bash
printf '%s\n' '{"level":"INFO","msg":"server started"}' 'PostgreSQL ready' | ./bin/nexuslog --stdin
./bin/nexuslog --compose ../nexus/deploy/docker-compose.yml postgres redis
./bin/nexuslog --compose ../nexus/deploy/staging/compose.yaml --project nexus-stage api db
```

Для Compose нужны Docker CLI с плагином Compose и запущенные контейнеры. Имя проекта и список сервисов можно опустить. По умолчанию NexusLog показывает последние 100 строк каждого контейнера и следит за новыми записями. Ctrl+C завершает просмотр. Контейнеры продолжают работать.

В режиме `--stdin` просмотр заканчивается при EOF. Лимит входной строки — 1 МиБ с учётом префикса Compose, без перевода строки. При превышении лимита чтение прерывается с ошибкой.

## Разработка

Для `make check` нужны `make` и C-компилятор.

```bash
git config --local core.hooksPath .githooks
make check
```
