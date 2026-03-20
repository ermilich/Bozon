# Переменные (DATABASE_URL можно переопределить через $env:DATABASE_URL в PS)
# Используем семантику, которая понятна и Make, и Windows
DB_URL = "postgres://postgres:postgres@127.0.0.1:5432/bozon?sslmode=disable"
M_DIR = internal/infrastructure/db/migrations

.PHONY: migrate-create migrate-up migrate-down migrate-force

# Создание миграции
# Использование: make migrate-create name=add_none_to_policy_enum
migrate-create:
	migrate create -ext sql -dir $(M_DIR) -format "20060102150405" $(name)

# Накатить миграции
# Использование: make migrate-up
migrate-up:
	migrate -database $(DB_URL) -path $(M_DIR) up

# Откатить последнюю миграцию
# Использование: make migrate-down
migrate-down:
	migrate -database $(DB_URL) -path $(M_DIR) down 1

# Принудительно указать версию миграции
# Использование: make migrate-force v=migration_version_num
migrate-force:
	migrate -database $(DB_URL) -path $(M_DIR) force $(v)