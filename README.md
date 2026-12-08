# ПР-6. Сервис расчёта стоимости доставки

Вариант 3. Нужен Go 1.26.4 или новее. Внешних зависимостей Go нет.

    git clone https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3.git
    cd itmo-yandex-testing-2026-team-3

## Проверки

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go run ./cmd/check -suite all
```

На push и PR GitHub Actions выполняет `go test -count=1 ./...`. Обычные `*_test.go` автоматически обнаруживаются в пакетах и подпакетах. Пакеты без тестов показывают `[no test files]` и не блокируют промежуточный PR.

Для проверки одного непустого набора запустите `go run ./cmd/check -suite unit` или подставьте `api`, `contract`, `system`. Команда `go run ./cmd/check -suite all` проверяет сборку, vet и все четыре набора. При пустом или целиком пропущенном наборе утилита завершается с кодом 2. При падении теста она передаёт его код ошибки. При запуске через `go run` оболочка Go возвращает ненулевой код и печатает код утилиты в строке `exit status N`. Та же строгая проверка выполняется в ручном запуске Actions `workflow_dispatch`.

| Набор | Что проверяет |
|---|---|
| Unit | Тарифы, округление и допустимость отправления. |
| API | Публичную операцию и HTTP-ответы с подменой портов. |
| Contract | Формат взаимодействия с Geo и схему публичного ответа. |
| System | Собранный сервис с файловым хранилищем и детерминированным Geo. |

[Исходные сценарии из отчёта](docs/cases-from-report.md). Для действующего контракта Geo см. раздел ниже.

## Запуск сервиса

```sh
go run ./cmd/delivery
```

Сервис слушает `127.0.0.1:8080`, при старте читает заказы из `fixtures/orders.json` и зоны из `fixtures/geo.json`; перезапуск перечитывает файлы. Стартовые заказы покрывают сценарии S1–S4: платная доставка, бесплатная доставка и два отказа (перевес, PICKUP_ONLY).

Настройки флагами:

- `-listen` — адрес HTTP-входа, по умолчанию `127.0.0.1:8080`;
- `-orders` — файл заказов, по умолчанию `fixtures/orders.json`;
- `-geo-fixture` — файл детерминированного Geo, по умолчанию `fixtures/geo.json`;
- `-geo-url` — HTTP-endpoint Geo; непустое значение включает HTTP-адаптер вместо заглушки.

Пример запроса:

```sh
go run ./cmd/delivery -listen 127.0.0.1:8080 -orders fixtures/orders.json -geo-fixture fixtures/geo.json
curl http://127.0.0.1:8080/orders/1/delivery-quote
```

Ответ: `{"order_id":"1","zone":"LOCAL","weight_g":7000,"delivery_cost":400}`. Бизнес-отказ возвращает HTTP 200 без поля `delivery_cost`, например для заказа 3: `{"order_id":"3","zone":"REGIONAL","weight_g":35000,"reason_code":"OVERWEIGHT","reason":"превышение веса"}`.

## Контракт Geo

С флагом `-geo-url` сервис отправляет на указанный URL запрос `POST` с заголовком
`Content-Type: application/json` и телом `{"address":"X"}`. Geo отвечает HTTP 200
с полем `delivery_zone` (`LOCAL`, `REGIONAL` или `REMOTE`).
Публичный расчёт доставки остаётся `GET /orders/{orderID}/delivery-quote`.

## Pull requests и TDD

| Вклад | PR | Коммиты |
|---|---|---|
| Unit, Тимур | [#1](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/pull/1) | U2: [Red](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/63cee50), [Green](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/56e79b6), [Refactor](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/d4d6956) |
| API, Денис | [#3](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/pull/3) | A1–A4: [Red](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/2cb0cc1), [Green](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/bca570f), [Refactor](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/91fde5c) |
| Contract, Глеб | [#4](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/pull/4) | [Geo-адаптер и C1–C4](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/b46961a) |
| System, Артём | [#5](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/pull/5) | S1–S4: [Red](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/94b78ee), [Green](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/c5a83f2) |

Проверенный коммит реализации:
[62913f5cb9b45bb2c42e267d2ce160c79c890c8a](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/commit/62913f5cb9b45bb2c42e267d2ce160c79c890c8a).
Хеш версии с финальной документацией выводит команда `git rev-parse HEAD`
из сдаваемой копии.
