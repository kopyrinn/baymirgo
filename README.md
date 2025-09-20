# Баймир - Платформа для ремонта станков

Платформа, где владельцы заводов и предприятий могут размещать заявки о поломках станков, а инженеры откликаются с ценовыми предложениями.

## Архитектура

Проект построен на основе Clean Architecture с использованием Go и следующих технологий:

- **Backend**: Go + Gin
- **База данных**: PostgreSQL (основные данные) + MongoDB (логирование)
- **ORM**: sqlx
- **Файловое хранилище**: Minio
- **Аутентификация**: JWT токены
- **Миграции**: golang-migrate

## Структура проекта

```
├── cmd/
│   └── server/          # Точка входа приложения
├── internal/
│   ├── entities/        # Бизнес-сущности
│   ├── usecases/        # Бизнес-логика
│   ├── repositories/    # Слой данных
│   ├── handlers/        # HTTP обработчики
│   ├── config/          # Конфигурация
│   └── middleware/      # HTTP middleware
├── pkg/
│   ├── database/        # Подключения к БД
│   ├── logger/          # Логирование
│   └── utils/           # Утилиты
├── migrations/          # Миграции БД
└── docs/               # Документация
```

## Быстрый старт

### Предварительные требования

- Go 1.21+
- Docker и Docker Compose
- Make (опционально)

### Установка

1. Клонируйте репозиторий:
```bash
git clone https://github.com/Olzzhas/baimir-go.git
cd baimir-go
```

2. Скопируйте файл конфигурации:
```bash
cp .env.example .env
```

3. Запустите инфраструктуру:
```bash
docker-compose up -d
```

4. Установите зависимости:
```bash
go mod tidy
```

5. Запустите миграции:
```bash
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/baimir?sslmode=disable" up
```

6. Запустите сервер:
```bash
go run cmd/server/main.go
```

## API Документация

После запуска сервера документация Swagger будет доступна по адресу:
http://localhost:8080/swagger/index.html

## Разработка

### Запуск тестов

```bash
go test ./...
```

### Создание новой миграции

```bash
migrate create -ext sql -dir migrations -seq migration_name
```

## Основные сущности

- **User** - Пользователи (заказчики, инженеры, администраторы)
- **Machine** - Станки и оборудование
- **Request** - Заявки на ремонт
- **Offer** - Предложения от инженеров
- **Message** - Сообщения в чате
- **RepairHistory** - История ремонтов

## Лицензия

MIT License
