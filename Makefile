test:
	go test -v ./...

# Сборка кастомного golangci-lint с плагином
module-build:
	go mod tidy
	golangci-lint custom

# Запуск линтера на примере (example.go)
lint: module-build:
	./custom-gcl cache clean
	./custom-gcl run ./...
