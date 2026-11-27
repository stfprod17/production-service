# Nexora

Современный интернет-магазин с каталогом товаров, фильтрами, авторизацией администратора и корзиной.

## Возможности

- просмотр каталога товаров;
- поиск, фильтрация по категории и диапазону цен;
- сортировка товаров;
- отдельная страница товара с описанием и фотографией;
- добавление товаров в корзину;
- изменение количества и удаление товаров из корзины;
- добавление, редактирование и удаление товаров для администратора;
- загрузка фотографий товаров;
- Swagger-документация API;
- PostgreSQL и автоматические миграции;
- запуск всего проекта через Docker Compose.

## Стек

| Часть | Технологии |
| --- | --- |
| Backend | Go, net/http, gRPC |
| Database | PostgreSQL |
| Frontend | HTML, CSS, JavaScript |
| API docs | Swagger |
| Infrastructure | Docker, Docker Compose |
| Migrations | Goose |

## Структура проекта

```text
cmd/app                  точка запуска приложения
configs                  конфигурация приложения
internal/app             HTTP-, gRPC-сервер и маршруты
internal/domain          доменная логика товаров
internal/dal             миграции PostgreSQL
pkg                      общие пакеты и клиенты
web                      frontend Nexora
docs                     Swagger-документация
Dockerfile               production-образ приложения
docker-compose.yml       приложение и PostgreSQL
```

## Запуск через Docker

Требования:

- Docker Desktop;
- Git.

Клонирование проекта:

```bash
git clone https://github.com/stfprod17/production-service.git
cd production-service
```

Запуск:

```bash
docker compose up --build
```

После запуска:

- приложение: http://localhost:10000
- Swagger: http://localhost:10000/swagger/index.html
- PostgreSQL: localhost:5432

Остановка:

```bash
docker compose down
```

## Авторизация администратора

Административные операции требуют входа. Значения по умолчанию для локальной разработки:

```text
Email: admin@example.com
Password: admin
```

Для production обязательно задайте собственные переменные `ADMIN_EMAIL` и `ADMIN_PWD`.

## API

| Метод | Endpoint | Назначение |
| --- | --- | --- |
| GET | `/api/products` | список товаров |
| GET | `/api/products/:id` | один товар |
| POST | `/api/products` | создать товар |
| PUT | `/api/products/:id` | обновить товар |
| DELETE | `/api/products/:id` | удалить товар |
| POST | `/api/auth/login` | вход администратора |
| GET | `/api/health` | проверка состояния сервиса |

## Контракты

Protobuf-контракты находятся в отдельном репозитории:

https://github.com/stfprod17/production-service-contracts

## Локальный запуск Go

```bash
go mod tidy
go run ./cmd/app -config configs/config.local.yaml
```

Для локального запуска PostgreSQL должен быть доступен, а необходимые переменные подключения заданы в окружении.

## Статус проекта

Проект создан как production-style интернет-магазин: с отдельными слоями доменной логики, PostgreSQL-хранилищем, миграциями, HTTP/gRPC API и frontend-интерфейсом.
