# 💳 Wallet Service

Тестовое задание — сервис кошелька с защитой от race condition при высокой нагрузке.

---

## Запуск

```bash
git clone https://github.com/your-username/wallet-service
cd wallet-service
docker-compose up --build
```

Сервис поднимается на `localhost:8080`.

---

## API

```bash
# Пополнить кошелёк
curl -X POST http://localhost:8080/api/v1/wallet \
  -H "Content-Type: application/json" \
  -d '{"valletId": "550e8400-e29b-41d4-a716-446655440000", "operationType": "DEPOSIT", "amount": 100}'

# Снять деньги
curl -X POST http://localhost:8080/api/v1/wallet \
  -H "Content-Type: application/json" \
  -d '{"valletId": "550e8400-e29b-41d4-a716-446655440000", "operationType": "WITHDRAW", "amount": 50}'

# Проверить баланс
curl http://localhost:8080/api/v1/wallets/550e8400-e29b-41d4-a716-446655440000
```

Кошелёк создаётся автоматически при первом пополнении.

---

## Про конкурентность

Главная задача — корректная работа при 1000 RPS на один кошелёк.

Решение: атомарный `UPDATE balance = balance + $1` вместо SELECT + UPDATE. PostgreSQL сам гарантирует консистентность без явных блокировок. Constraint `balance >= 0` не даёт уйти в минус.



```sql
UPDATE wallets SET balance = balance + $1 WHERE id = $2
```

Результат нагрузочного теста (k6, 1000 RPS, 30 секунд):
- **0% ошибок**
- **6307 запросов → баланс 6307.00** — ни одна операция не потеряна

---

## Стек

- **Go + Gin** — HTTP сервер
- **PostgreSQL** — хранилище с constraint на баланс
- **Docker Compose** — postgres + app одной командой
- **k6** — нагрузочное тестирование

---

## Тесты

```bash
go test ./...
```