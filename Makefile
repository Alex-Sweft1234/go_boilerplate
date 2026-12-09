BINARY := bin/app
PKG    := ./cmd/api

.PHONY: build run test fmt vet tidy clean db-up db-down db-reset db-psql migrate-up migrate-down migrate-status migrate-auto
# Компилирует API в бинарник bin/app
build:
	go build -o $(BINARY) $(PKG)

# Запускает API без компиляции бинарника (для разработки)
run:
	go run $(PKG)

# Прогоняет все тесты проекта
test:
	go test ./...

# Форматирует код согласно gofmt
fmt:
	go fmt ./...

# Статический анализ кода (поиск ошибок)
vet:
	go vet ./...

# Приводит go.mod/go.sum в порядок (скачивает/убирает зависимости)
tidy:
	go mod tidy

# Удаляет собранный бинарник (папку bin)
clean:
	rm -rf bin

# Поднимает PostgreSQL в Docker (docker-compose.yaml)
db-up:
	docker compose up -d --wait postgres

# Останавливает контейнеры (БД остаётся на диске)
db-down:
	docker compose down

# Полностью сбрасывает БД: удаляет данные и пересоздаёт контейнер
db-reset:
	docker compose down -v
	docker compose up -d --wait postgres

# Открывает psql-консоль внутри контейнера PostgreSQL
db-psql:
	docker compose exec postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

# Генерирует SQL-миграцию из разницы между моделями и базой после make migrate-up
migrate-auto:
	go run ./cmd/migrate auto $(name)

# Применяет неприменённые миграции к базе
migrate-up:
	go run ./cmd/migrate up

# Откатывает последнюю группу миграций, применённую одним migrate-up.
# Down-миграции могут удалять таблицы и данные.
migrate-down:
	go run ./cmd/migrate down

# Показывает статус миграций (применена/не применена)
migrate-status:
	go run ./cmd/migrate status
