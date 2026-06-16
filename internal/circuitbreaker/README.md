# Circuit Breaker Pattern

Реализация паттерна Circuit Breaker для защиты от каскадных отказов при вызове внешних сервисов.

## Зачем это нужно?

Когда мы вызываем внешние сервисы (например, для доставки webhook'ов), могут возникать проблемы:
- Сервис временно недоступен
- Таймауты
- Сетевые ошибки

Без Circuit Breaker мы будем продолжать слать запросы в неработающий сервис, тратя ресурсы и увеличивая нагрузку.

## Как работает?

Три состояния:

### 1. Closed (Закрыт)
- Все запросы проходят нормально
- Считаем количество ошибок подряд
- Если ошибок >= `MaxFailures` (по умолчанию 5) → переходим в Open

### 2. Open (Открыт)
- Все запросы сразу отклоняются с ошибкой `ErrCircuitOpen`
- Ждем `Timeout` (по умолчанию 60 секунд)
- После таймаута → переходим в HalfOpen

### 3. HalfOpen (Полуоткрыт)
- Пропускаем ограниченное количество запросов (`HalfOpenMaxCalls`, по умолчанию 3)
- Если все успешны → переходим в Closed (сервис восстановился)
- Если есть ошибки → возвращаемся в Open

## Использование

```go
cb := circuitbreaker.New(circuitbreaker.Config{
    MaxFailures:      5,              // Макс ошибок до открытия
    Timeout:          60 * time.Second, // Время ожидания перед HalfOpen
    HalfOpenMaxCalls: 3,              // Тестовых запросов в HalfOpen
})

err := cb.Execute(func() error {
    // Вызов внешнего сервиса
    return callExternalService()
})

if err == circuitbreaker.ErrCircuitOpen {
    // Circuit breaker открыт, запрос не выполнен
    log.Printf("circuit breaker is open, skipping call")
}
```

## Метрики

В Prometheus экспортируются:
- `circuit_breaker_state{service="..."}` - текущее состояние (0=closed, 1=open, 2=half-open)

## Где используется?

- **WebhookService** - защита от каскадных ошибок при доставке webhook'ов
- В будущем: интеграция с платежными системами, внешними API

## Ссылки

- [Martin Fowler - Circuit Breaker](https://martinfowler.com/bliki/CircuitBreaker.html)
- [Microsoft - Circuit Breaker Pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/circuit-breaker)
