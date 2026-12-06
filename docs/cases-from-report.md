# Кейсы из командного отчёта ПР-6

| ID | Название | Предусловия, шаги | Ожидаемый результат |
|---|---|---|---|
| U1 | Применение стоимостей базовых тарифов | GeoService по адресу возвращает LOCAL | Стоимость: 300 |
| U2 | Применение бесплатной доставки | зона LOCAL, сумма заказа >= 5000 | Доставка бесплатная |
| U3 | Округление доплаты за вес | Вес:<br>5<br>5,1<br>6<br>6,1 кг | Доплата:<br>0<br>50<br>50<br>100 соответственно |
| U4 | Работа со статусом PICKUP_ONLY | В заказе есть хотя бы один товар со статусом PICKUP_ONLY | Доставка недоступна, возвращается причина отказа |
| A1 | Успешный расчёт доставки | `GET /orders/1/delivery-quote`. Заказ на 3000, вес 7 кг, Geo возвращает LOCAL, товаров PICKUP_ONLY нет. | HTTP 200. `order_id: "1"`, `zone: "LOCAL"`, `weight_g: 7000`, `delivery_cost: 400`. |
| A2 | Бесплатная доставка | `GET /orders/2/delivery-quote`. Заказ на 8000, вес 10 кг, Geo возвращает REGIONAL, товаров PICKUP_ONLY нет. | HTTP 200. `order_id: "2"`, `zone: "REGIONAL"`, `weight_g: 10000`, `delivery_cost: 0`. |
| A3 | Отказ из-за превышения веса | `GET /orders/3/delivery-quote`. Заказ на 4000, вес 35 кг, Geo возвращает REGIONAL, товаров PICKUP_ONLY нет. | HTTP 200. `order_id: "3"`, `zone: "REGIONAL"`, `weight_g: 35000`, `reason_code: "OVERWEIGHT"`, `reason: "превышение веса"`. Поле `delivery_cost` отсутствует. |
| A4 | Отказ из-за товара PICKUP_ONLY | `GET /orders/4/delivery-quote`. Заказ на 6000, вес 4 кг, Geo возвращает REGIONAL. В заказе есть товар PICKUP_ONLY. | HTTP 200. `order_id: "4"`, `zone: "REGIONAL"`, `weight_g: 4000`, `reason_code: "PICKUP_ONLY"`, `reason: "есть товар PICKUP_ONLY"`. Поле `delivery_cost` отсутствует. |
| C1 | Взаимодействие с Geo Service | отправка в Geo Service запроса с адресом доставки X | Geo Service получает запрос с адресом в согласованном формате |
| C2 | Получение LOCAL зоны доставки | отправка в Geo Service запроса с адресом X, мок возвращает LOCAL | в ответе получаем ответ с delivery_zone:”LOCAL” |
| C3 | Успешный ответ API | отправка запроса:<br>orderID 1<br>сумма 3000<br>вес 7 кг<br>адрес X<br>Items: []{itemID: uuid, status: ItemStatus}, есть Item с ItemStatus = PICKUP_ONLY | ответ:<br>orderID: 1<br>zone: “LOCAL”,<br>weight: 7,<br>deliveryCost: 400 |
| C4 | Ответ с отказом | отправка запроса в согласованном контракте | возвращает ответ в согласованном формате с orderID и причиной отказа reason с “Превышение веса”, наличие pickup_only |
| S1 | Полный сценарий успешного расчета стоимости доставки |  |  |
| S2 | Бесплатная доставка |  |  |
| S3 | Отказ из-за превышения веса |  |  |
| S4 | Отказ из-за наличия PICKUP_ONLY |  |  |

