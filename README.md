# ПР-6 · Вариант 3 · Go starter

Нужен Go 1.26.4 или новее. Выполняйте команды из корня репозитория.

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

[Кейсы отчёта и поправки по заданию](docs/cases-from-report.md)

## Pull requests

- [Unit и тарифы](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/pull/1)
- [API и сценарии A1–A4](https://github.com/PriestFaria/itmo-yandex-testing-2026-team-3/pull/2)

## API расчёта доставки

`GET /orders/{orderID}/delivery-quote` ищет заказ по ID и передаёт его адрес в Geo.

Успешный расчёт возвращает HTTP 200 и JSON:

```json
{"order_id":"1","zone":"LOCAL","weight_g":7000,"delivery_cost":400}
```

При бесплатной доставке `delivery_cost` равен 0. При отказе API возвращает HTTP 200 с `reason_code` и `reason`:

```json
{"order_id":"3","zone":"REGIONAL","weight_g":35000,"reason_code":"OVERWEIGHT","reason":"превышение веса"}
```

HTTP 404 означает, что заказ не найден. HTTP 502 означает сбой Geo или неизвестную зону. При ошибке хранилища возвращается HTTP 500.

Тесты A1–A4 вызывают HTTP-обработчик с настоящим расчётом тарифа, синтетическими заказами и подменой Geo. TDD-коммиты: Red `2cb0cc1`, Green `bca570f`, Refactor `d2a2bcf`.

## Запуск сервиса

После реализации точки входа: `go run ./cmd/delivery`. В стартовой версии команда завершается с сообщением `not implemented`. Рабочий запуск с настройками и примером запроса добавляется вместе с System-вкладом.
