# go-product-parser

Сервис импортирует цены товаров из JSON-файлов в базу данных. Файлы помещаются в каталог `FOLDER_PATH`; сервис проверяет наличие новых файлов, читает их, группирует товары по магазинам, обновляет минимальные цены и пишет историю цен.

## Требования

- Go 1.26.3+
- MySQL / PostgreSQL

## Запуск

Создайте `.env` в корне проекта:

```dotenv
DB_HOST=localhost
DB_PORT=3306
DB_USER=parser
DB_PASSWORD=secret
DB_NAME=parser

USER_TOKEN=secret-token

FOLDER_PATH=./parsed-products

SCHEDULER_MODE=once
SCHEDULER_INTERVAL=5

LIMIT_SAVING_BATCH=100
SAVE_BATCH_MAX_ATTEMPTS=3
```

| Переменная | Назначение |
| --- | --- |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | Подключение к MySQL / PostgreSQL. |
| `USER_TOKEN` | Токен пользователя; ищется по SHA-256 хешу в таблице `users`. |
| `FOLDER_PATH` | Каталог с входными JSON-файлами. |
| `SCHEDULER_MODE` | `once` — однократный запуск, `continuous` — каждые `SCHEDULER_INTERVAL` минут. |
| `SCHEDULER_INTERVAL` | Интервал в минутах для `continuous`, должен быть > 0. |
| `LIMIT_SAVING_BATCH` | Размер пакета товаров одного магазина. |
| `SAVE_BATCH_MAX_ATTEMPTS` | Число попыток сохранить пакет. |

```bash
go run .
go build -o app .
```

## Входные файлы

Имя файла должно соответствовать шаблону `YYYY-MM-DD-HH-MM-SS-mmm-shop-USER_ID.json`, например:

```text
2026-12-17-10-30-00-123-shop-42.json
```

Файлы с некорректным именем, ошибкой чтения или невалидным JSON удаляются.

```json
{
  "shop": "shop",
  "user_id": 7,
  "products": [
    {"product_id": "p1", "price": 100},
    {"product_id": "p2", "price": 250}
  ]
}
```

Значение `shop` должно совпадать с `code` магазина в таблице `shops`. Если товара нет — он создаётся; если новая цена меньше `min_price` — минимум обновляется; история цен записывается для каждого пакета.

## Тесты

```bash
go test ./...
go test ./... -race
```

Тесты используют временные каталоги и `sqlmock`, не требуют реальной БД.

## Структура

- `main.go` — точка входа и обработка сигналов.
- `bootstrap/` — окружение и инициализация.
- `db/` — подключение к MySQL / PostgreSQL.
- `files/` — проверка и чтение каталога, разбор JSON.
- `parsedfile/` — пакетная обработка и сохранение.
- `process/` — защита от параллельных запусков и статус процесса.
- `repositories/` — SQL-запросы.
- `scheduler/` — режимы запуска.
- `models/` — модели данных.
