# NexusLog

Консольная утилита для просмотра логов API [Nexus](https://github.com/nexus-messenger-team/nexus), PostgreSQL и других компонентов.

## Запуск

Нужен Go 1.27.4. Команды запускаются из корня репозитория.

```bash
go run ./cmd/nexuslog --help
go install ./cmd/nexuslog
```

## Разработка

Для `make check` нужны `make` и C-компилятор.

```bash
git config --local core.hooksPath .githooks
make check
```
