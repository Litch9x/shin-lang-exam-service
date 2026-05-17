# shin-lang / exam-service

Service quản lý **đề thi mock**: TOEIC / IELTS / JLPT (N5–N1) / HSK (1–6) ...

## Stack
- Go 1.22 + Gin + GORM + PostgreSQL 16
- golang-migrate, go-i18n/v2, golang-jwt/v5

## Endpoints

| Method | Path                    | Mô tả                                |
|--------|-------------------------|--------------------------------------|
| GET    | `/healthz`              | Health check                         |
| GET    | `/api/v1/exams`         | List (filter `learn`, `level`, page) |
| GET    | `/api/v1/exams/:id`     | Get one                              |
| POST   | `/api/v1/exams`         | Create                               |
| PUT    | `/api/v1/exams/:id`     | Update                               |
| DELETE | `/api/v1/exams/:id`     | Delete                               |
| GET    | `/swagger/exam`         | Swagger UI                           |

Bảo vệ bởi JWT do `auth-service` phát hành.

## Mô hình

- `exams` — đề thi (code, language, level, name_vi/en/ja/zh, duration_min, question_count)
- `exam_attempts` — lượt làm bài (schema sẵn, chưa wire endpoint)

## Chạy local

```bash
cp .env.example .env
docker compose -f ../docker-compose.yml up -d exam-db
go run ./cmd/server
```

## Tests

```bash
go test ./...
```

## ENV

| Var          | Default      |
|--------------|--------------|
| APP_PORT     | 8084         |
| DB_HOST      | localhost    |
| DB_PORT      | 5432         |
| DB_USER      | exam         |
| DB_PASSWORD  | exampass     |
| DB_NAME      | exam_db      |
| JWT_SECRET   | (đồng bộ)    |
