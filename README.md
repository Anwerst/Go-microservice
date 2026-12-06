# Go Microservice

Микросервис на Go 1.22+ по ТЗ: CRUD для пользователей, конкурентная (асинхронная) обработка, rate limiting 1000 RPS, endpoint `/metrics` для Prometheus, контейнеризация + запуск через docker-compose и MinIO (S3-compatible).

## Стек
- Go 1.22+
- gorilla/mux (роутинг)
- golang.org/x/time/rate (rate limiting)
- prometheus/client_golang (метрики)
- minio-go (S3/MinIO)

## API
Base: `http://localhost:8080`

- `GET /api/users` - список пользователей
- `GET /api/users/{id}` - получить пользователя
- `POST /api/users` - создать пользователя
- `PUT /api/users/{id}` - обновить пользователя
- `DELETE /api/users/{id}` - удалить пользователя

Дополнительно:
- `GET /metrics` - метрики Prometheus
- `GET /healthz` - liveness

### Примеры запросов
Создать:
```bash
curl -s -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ivan","email":"ivan@example.com"}'
```

Обновить:
```bash
curl -s -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Ivan Petrov","email":"ivan.petrov@example.com"}'
```

Удалить:
```bash
curl -i -X DELETE http://localhost:8080/api/users/1
```

## Запуск

### Локально
```bash
go mod tidy
go run ./main.go
```

### Docker Compose
```bash
docker-compose up --build
```

Порты:
- app: `8080`
- minio: `9000` (S3) и `9001` (console)

## Нагрузочное тестирование
Команда:
```bash
wrk -t12 -c500 -d60s http://localhost:8080/api/users
```

Важно:
- Тестируйте после `docker-compose up --build`
- Если видите 429 (Too Many Requests) и низкий RPS - увеличьте `RATE_BURST` (например до 20000) и повторите.
