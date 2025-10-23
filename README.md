```markdown
🧩 go_project

Коллекция небольших учебных и демонстрационных проектов на Go.  
Каждый подпроект независим и содержит свой `go.mod`.

---

⚙️ Общая информация
- Язык: Go (рекомендуется ≥ 1.20)
- Запуск: каждый подпроект запускается отдельно (`go run .` или `go run ./cmd/server`)
---


🚀 Как запустить
Перейдите в папку нужного проекта и выполните:
```bash
cd <папка_проекта>
go run .
```

Примеры:

```bash
# REST API сервер
cd go-rest-api && go run ./cmd/server

# Запуск тестов
cd bookstore_unittest && go test ./...
```

**📚 Что реализовано**

- sortdemo — сортировки
- json-service — HTTP JSON-сервис
- kvstore-demo — интерфейс key-value и in-memory реализация
- parallel-sum-go — параллельная сумма (goroutines/channels)
- go-cache-demo — кеш с TTL и фоновым очищением
- go-rest-api — пример REST API (router, handlers, service, storage)
- bookstore — структура книг, методы, JSON (de)serialization
- bookstore_unittest — unit-тесты
- config_demo — конфигурация из файла/ENV

**🧰 Полезные команды**

```bash
go mod tidy   # обновить зависимости
go fmt ./...  # форматирование
go vet ./...  # базовая проверка
```