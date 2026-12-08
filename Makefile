BINARY := bin/app
PKG    := ./cmd/api

.PHONY: build run test fmt vet tidy clean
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
