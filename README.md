# Subscription Service

REST API сервис для управления онлайн-подписками пользователей. Реализованы CRUDL-операции и агрегация стоимости подписок за период с фильтрацией.

## Стек технологий

- **Go** 1.26+
- **PostgreSQL** 15
- **Chi** (роутер)
- **Swagger** (документация)
- **Docker & Docker Compose**

## Запуск

    docker compose up --build

Сервис будет доступен по адресу: http://localhost:8080

## API Endpoints

| Метод | URL | Описание |
|-------|-----|----------|
| POST | `/subscriptions` | Создать подписку |
| GET | `/subscriptions` | Получить список (пагинация: limit, offset) |
| GET | `/subscriptions/{id}` | Получить подписку по ID |
| PUT | `/subscriptions/{id}` | Обновить подписку |
| DELETE | `/subscriptions/{id}` | Удалить подписку |
| GET | `/subscriptions/aggregate?start=MM-YYYY&end=MM-YYYY&user_id={uuid}&service={name}` | Суммарная стоимость за период |

## Примеры запросов

**Создание подписки**

    curl -X POST http://localhost:8080/subscriptions \
      -H "Content-Type: application/json" \
      -d '{
        "service_name": "Yandex Plus",
        "price": 400,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "start_date": "07-2025"
      }'

**Агрегация за период с фильтрацией**

    curl "http://localhost:8080/subscriptions/aggregate?start=01-2025&end=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service=Yandex%20Plus"

**Получение всех подписок с пагинацией**

    curl "http://localhost:8080/subscriptions?limit=10&offset=0"

## Документация Swagger

После запуска сервера откройте в браузере:  
http://localhost:8080/swagger/index.html

## Конфигурация

Переменные окружения (можно переопределить в .env или через docker-compose.yml):

| Переменная | Значение по умолчанию |
|------------|----------------------|
| DB_HOST | postgres |
| DB_PORT | 5432 |
| DB_USER | postgres |
| DB_PASSWORD | postgres |
| DB_NAME | subscriptions |
| SERVER_PORT | 8080 |

## Остановка

    docker compose down

Для полной очистки (включая данные БД):

    docker compose down -v
