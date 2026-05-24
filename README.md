# E-Commerce Platform

## Предыстория

Вы работаете в большом маркетплейсе `Igoroutine Shop`. За хорошую работу вас повысили и расширили зону ответственности, теперь в вашу
юрисдикцию входит платформа электронной коммерции.

![img.png](./docs/img/img.png)

Вы собрали функциональные требования и спроектировали два сервиса:

- **Cart** — управление корзиной пользователя
- **Logistics and Order Management System (LOMS)** — логистика и управление заказами


Изначально пользователь добавляет товары в корзину:

![img_1.png](./docs/img/img_1.png)

Важно, что при добавлении товара проверяются его существование и наличие на складе:

![img_2.png](./docs/img/img_2.png)

Далее пользователь переходит к оплате:

![img_3.png](./docs/img/img_3.png)

Заказ можно оплатить или отменить:

![img_4.png](./docs/img/img_4.png)

Оплата:
![img_5.png](./docs/img/img_5.png)

Отмена:
![img_6.png](./docs/img/img_6.png)


# Часть 1

Как грамотный архитектор, вы решили начать с [UML-диаграмм](https://ru.wikipedia.org/wiki/Диаграмма_(UML)) для основных сценариев.

Добавление товара в корзину:

![cart-item-add.png](./docs/img/cart-item-add.png)

Просмотр корзины

![cart-list.png](./docs/img/cart-list.png)

Создание заказа

cart:

![cart-checkout.png](./docs/img/cart-checkout.png)

loms:

![loms-order-create.png](./docs/img/loms-order-create.png)

Оплата заказа:

![loms-order-pay.png](./docs/img/loms-order-pay.png)

Отмена заказа:

![loms-order-cancel.png](./docs/img/loms-order-cancel.png)

На первом шаге вам необходимо разработать сервисы [loms](./loms) и [cart](./cart), реализовав и протестировав вышеперечисленные сценарии.

Для вашего удобства в шаблоне репозитория лежат заготовки с кодом. Вам даны .proto файлы для сервисов cart и loms.

- [cart.proto](./cart/api/v1/cart.proto) — контракт для работы с корзиной
- [product.proto](./loms/api/product/v1/product.proto) — контракт для работы с продуктами (проверка существования продукта, добавление)
- [stocks.proto](./loms/api/stocks/v1/stocks.proto)  — контракт для получения информации об остатках и управления резервами товаров
- [loms.proto](./loms/api/loms/v1/loms.proto)  — контракт для работы с заказами

> proto контракты можно дополнять, не ломая обратную совместимость


## Тестирование

В этом задании вам необходимо сгенерировать моки:

Пример:
```go
//go:generate mockgen -source=cart.go -destination=mocks/cart_mock.go -package=mocks
type (
	ItemService interface {
		AddItem(ctx context.Context, userID int64, sku, count uint32) error
		DeleteItem(ctx context.Context, userID int64, sku uint32) error
	}

	CartService interface {
		ListCart(ctx context.Context, userID int64) (items []entity.OrderItem, totalPrice uint32, err error)
		ClearCart(ctx context.Context, userID int64) error
		CheckoutCart(ctx context.Context, userID int64) (orderID int64, err error)
	}
)
```

После чего написать юнит-тесты.

# Часть 2

In-memory хранилище имеет ряд существенных недостатков. В этой части вам необходимо интегрировать
ваши сервисы с СУБД [PostgreSQL](https://www.postgresql.org/). Для начала стоит спроектировать архитектуру базы данных и научиться
применять её с помощью миграций, в этом задании рекомендуется использовать [goose](https://github.com/pressly/goose).

Далее необходимо поддержать SQL-запросы к базе данных. Для генерации кода на Go рекомендуется использовать [sqlc](https://github.com/sqlc-dev/sqlc).


# Часть 3

В этой части к вам внезапно пришли заказчики и объявили, что нужно срочно интегрироваться с новым мессенджером, чтобы присылать туда уведомления
о статусах заказа. Для этого появился сервис `notifications`, вам предстоит самим разработать для него API.
На текущем этапе ваш сервис должен просто пересылать статус заказа по URL'у из переменной окружения:

```go
CallbackAddr string `env:"CALLBACK_ADDR" envDefault:""` // config

...

callbackAddr := strings.TrimSpace(n.cfg.Clients.CallbackAddr)

type callbackPayload struct {
	UserID  int64  `json:"user_id"`
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
}

if callbackAddr == "" {
	return &emptypb.Empty{}, nil
}
```

Однако в `loms` вы бы не хотели, чтобы создание заказов зависело от скорости ответа внешнего сервиса. Поэтому необходимо решить эту проблему,
присылая уведомления в `notifications` асинхронно. Для решения этой задачи предлагается поддержать архитектурный паттерн `outbox`.

![img_3.png](./docs/img/sequence_1.png)

Параметры для outbox задаются в переменных окружения:

```yaml
OUTBOX_WORKERS: "1"
OUTBOX_BATCH_SIZE: "10"
OUTBOX_FETCH_PERIOD: "200ms"
OUTBOX_IN_PROGRESS_TTL: "10s"
```

# Часть 4

На прошлом этапе `loms` асинхронно создавал уведомления через outbox, а сервис `notifications` доставлял их во внешний callback. Теперь нагрузка выросла, сервисы стали развиваться независимо, и прямой вызов `notifications` больше не подходит как основной способ интеграции.


В этой домашней работе необходимо перевести доставку уведомлений о статусе заказа на брокер сообщений [Kafka](https://kafka.apache.org/).

Основной сценарий:

1. Пользователь создаёт заказ.
2. `loms` сохраняет заказ и outbox-сообщение в PostgreSQL.
3. Outbox worker публикует событие изменения статуса заказа в Kafka topic.
4. `notifications` читает событие из Kafka.
5. `notifications` отправляет callback во внешнюю систему по `CALLBACK_ADDR`.

Создание заказа не должно зависеть от скорости или доступности `notifications` и внешнего callback-сервиса.

## Требования

Необходимо реализовать публикацию событий из `loms` в Kafka.

Событие должно содержать:

```json
{
  "user_id": 900001,
  "order_id": 123,
  "status": "awaiting_payment"
}
```

Необходимо реализовать чтение событий в `notifications` из Kafka.

Для доставки уведомлений ожидается гарантия `at least once`: если callback вернул ошибку или недоступен, consumer не должен считать сообщение успешно обработанным. После восстановления callback-сервиса это же событие должно быть обработано снова.

После успешной доставки callback не должен получать дубликаты одного и того же уведомления в штатном сценарии.


Kafka-параметры задаются через переменные окружения:

```yaml
KAFKA_BROKERS: "kafka-single:9092"
KAFKA_NOTIFICATIONS_TOPIC: "order_status_notifications"
KAFKA_CONSUMER_GROUP: "notifier"
```

Kafka topic может создаваться автоматически при первой публикации.


## Скрипты
Для запуска скриптов необходимо установить [go-task](https://taskfile.dev/docs/installation)

`go install github.com/go-task/task/v3/cmd/task@latest`

Запустить линтер:
```bash 
task lint
```

Запустить тесты:
```bash
task test
``` 

Запустить генерацию кода:
```bash
task generate
```

Запустить backend в docker:
```bash
task backend
```

Запустить frontend в docker:
```bash
task frontend
```