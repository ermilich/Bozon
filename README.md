## Создание и обновление shema.resolvers.go

cd go-graphql/graph/module && go run github.com/99designs/gqlgen generate

## Структура модулей

Каждый модуль (account, comments, posts) организован по следующей структуре:

- **bll/** — Бизнес-логика (commands и queries)
- **dal/** — Слой доступа к данным (repositories)
- **domain/** — Доменные модели и бизнес-сущности

api слой представлен в schema.resolvers.go

## Запуск через Docker Compose

```bash
cd deploy/docker/local
docker-compose up --build
```

Это создаст PostgreSQL на порту 5432

## Применение миграций базы данных

Установите golang-migrate:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Примените миграции:

```bash
# PowerShell (Windows)
$env:DATABASE_URL="postgresql://postgres:postgres@localhost:5432/bozon?sslmode=disable"
migrate -database $env:DATABASE_URL -path internal/infrastructure/db/migrations up

# Bash/Zsh (Linux/macOS)
export DATABASE_URL="postgresql://postgres:postgres@localhost:5432/backloop?sslmode=disable"
migrate -database $DATABASE_URL -path internal/infrastructure/db/migrations up
```

## Запуск приложения

```bash
go run cmd/main.go
```

Сервер запустится на `http://localhost:8080/`

## Аутентификация

Для работы с защищенными эндпоинтами и для работы JWT, в Headers необходимо написать 

```bash
{ "request.credentials": "include" }
```

## Переключение хранилища

### 1. При запуске через go run

В файле .env выбрать хранилище можно указав в поле STORE_TYPE значние `postgres` или `memory`

### 2. При запуске через Docker

В файле docker-compose.yaml выбрать хранилище можно 
указав в service/backend/environment поле STORE_TYPE значние `postgres` или `memory`
Для применения значения

```bash
cd deploy/docker/local
docker-compose up -d 
```

Если установлено значение `memory`, можно запустить только файл сервера

```bash
cd deploy/docker/local
docker-compose up --no-deps backend
```