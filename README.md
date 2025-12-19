# Тестовое задние

# Запуск

**1. Создать config.env**

дефолтный конфиг: 
```
APP_HOST=0.0.0.0
APP_PORT=8080

DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=postgres
DB_SSLMODE=disable
```
 **2. Запустить docker compose**
```powershell
docker compose up --build
```

После запуска сервис будет слушать порт, указанный в `config.env` (по умолчанию `8080`).


# API
Все маршруты находятся под префиксом `/api/v1`.

- **Хелз чек**: `GET /api/v1/health`
  - Ответ: `200 OK` — `{ "status": "ok" }`

- **Создание кошелька** (изначально не было в тз, но логично было создать): `POST /api/v1/wallets/create_wallet`
  - Описание: создаёт кошелёк с нулевым балансом.
  - Ответ: `201 Created` — JSON кошелька: `{ "wallet_id": "<uuid>", "balance": 0 }`
  - Пример (PowerShell с curl.exe):


- **Получение кошелька по ID**: `GET /api/v1/wallets/:id`
  - Параметры: `:id` — uuid кошелька.
  - Ответ: `200 OK` — JSON кошелька или `404` если не найден.
  - Пример:

- **Совершить транзакцию (deposit/withdraw)**: `POST /api/v1/wallets`
  - Тело JSON (пример):

```json
{
  "walletId": "<uuid>",
  "operationType": "DEPOSIT", // или "WITHDRAW"
  "amount": 10.5
}
```

  - Ответы:
    - `200 OK` — обновлённый объект кошелька.
    - `400 Bad Request` — неверный формат запроса / недостаточно средств / прочие ошибки.
    - `404 Not Found` — кошелёк не найден.



**Тесты**
- Запустить все тесты:

```powershell
go test ./...
```

В репозитории есть unit-тесты для логики изменения баланса (`internal/db/wallet`). Тесты используют `pgxmock`.


