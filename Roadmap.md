# Improvements Roadmap

План развития CRUD Golang Template.

## 1. Architecture

### Application initialization

- [ ] Реализовать централизованную сборку зависимостей (repositories, use cases, handlers).
- [x] Добавить graceful shutdown HTTP-сервера.
- [ ] Корректно закрывать подключения к БД при завершении приложения.

### Dependency Injection

- [ ] Использовать интерфейсы на границах слоёв.
- [ ] HTTP handlers должны зависеть от интерфейсов use cases, а не от конкретных структур.
- [ ] Сохранить ручную dependency injection без DI-контейнеров.

## 2. HTTP API

### Routing

- [ ] Вынести регистрацию маршрутов в отдельный router package.
- [ ] Реализовать версионирование API через URL (`/api/v1`).
- [ ] Предусмотреть возможность добавления `/api/v2` без изменения существующих контрактов.
- [ ] Разделить регистрацию маршрутов по ресурсам (posts, users и т.д.).

### Error handling

- [ ] Создать общую функцию формирования HTTP error response.
- [ ] Определить доменные ошибки (например, `ErrPostNotFound`).
- [ ] Преобразовывать ошибки application/domain в HTTP status codes на уровне handlers.

### Middleware

- [ ] Добавить panic recovery.
- [ ] Добавить HTTP request logging.

### HTTP response

- [ ] Унифицировать JSON-ответы.
- [ ] Установить Content-Type для всех JSON-ответов.
- [ ] Обрабатывать ошибки JSON encoding.
- [ ] Добавить единый формат успешных и ошибочных ответов.

## 3. Database

- [ ] Добавить управление пулом соединений (`MaxOpenConns`, `MaxIdleConns`, `ConnMaxLifetime`).
- [ ] Добавить миграции БД.
- [ ] Настроить корректную обработку `sql.ErrNoRows`.
- [ ] Добавить транзакции для операций, требующих атомарности.
- [ ] Проверять ошибки `rows.Err()`.
- [ ] Настроить безопасное подключение к БД для production.
- [ ] Проверить SQL-запросы и корректность использования алиасов.

## 4. Configuration

- [ ] Добавить валидацию обязательных переменных окружения.
- [ ] Разделить конфигурацию на HTTP и Database.
- [ ] Добавить настройки HTTP-сервера (address, read timeout, write timeout, idle timeout).
- [ ] Не допускать запуска приложения с некорректной конфигурацией.
- [ ] Проверить отсутствие секретов в репозитории.

## 5. Testing

- [ ] Добавить unit-тесты для use cases.
- [ ] Добавить unit-тесты для HTTP handlers.
- [ ] Использовать fake repositories для тестирования application layer.
- [ ] Добавить integration tests для PostgreSQL repositories.
- [ ] Добавить тесты HTTP routing.
- [ ] Добавить тесты обработки ошибок.
- [ ] Настроить проверку test coverage.

## 6. Development Experience

- [ ] Добавить Makefile с основными командами проекта.
- [ ] Добавить Dockerfile.
- [ ] Добавить docker-compose.yml для локальной разработки.
- [ ] Добавить автоматический запуск миграций.
- [ ] Добавить golangci-lint.
- [ ] Добавить CI pipeline (tests, lint, build).
- [ ] Обновить README с инструкцией запуска и описанием архитектуры.

## 7. Observability

- [ ] Добавить структурированное логирование.
- [ ] Добавить health check endpoint.
- [ ] Добавить readiness endpoint при необходимости.
- [ ] Добавить метрики приложения при необходимости.

## 8. Security

- [ ] Ограничить размер входящего HTTP request body.
- [ ] Добавить валидацию входных данных.
- [ ] Настроить таймауты HTTP-сервера.
- [ ] Исключить утечку чувствительных данных в логах.
- [ ] Проверить SQL-запросы на безопасность.

---

## Priority

### P0 — Critical

- Исправить получение ID из path parameter.
- Исправить SQL JOIN в GetPost.
- Добавить запуск HTTP-сервера.
- Разделить обработку ошибок БД и отсутствие записи.
- Добавить валидацию конфигурации.

### P1 — Architecture

- Вынести инициализацию приложения в `internal/app`.
- Вынести router.
- Добавить единый HTTP response package.
- Использовать интерфейсы на границах слоёв.
- Реализовать graceful shutdown.

### P2 — Reliability

- Добавить тесты.
- Добавить миграции.
- Настроить connection pool.
- Добавить middleware.
- Настроить CI и lint.

### P3 — Production readiness

- Docker.
- Health checks.
- Structured logging.
- Observability.
- Security improvements.
