# Password Keeper — Краткая презентация проекта

**Содержание:**
- **Архитектура** — слои и их назначение
- **Технологии** — выбранный стек
- **Ключевые решения** — архитектурные и тестовые подходы
- **Запуск** — команды Docker Compose
- **Демонстрация** — curl-requests для CRUD и ключевых фич
- **Тесты и coverage** — как собрать отчёт
- **Ключевые файлы** — быстрые ссылки для показа кода

--------------------------------------------------

**Архитектура**
- **Сервисы:** два отдельных сервиса: `auth-service` и `vault-service`.
- **Слои внутри сервиса:**
	- `cmd/api` — точка входа
	- `delivery/http` — HTTP handlers (Fiber)
	- `internal/domain` — бизнес-логика (сервисы)
	- `internal/infra` / `internal/infrastructure` — репозитории (GORM)
	- `migrations/` — SQL миграции
- **База данных:** Postgres (прод). Для локальных тестов и CI используется SQLite (in-memory) и sqlmock.

**Выбранный язык и технологии**
- **Язык:** Go (модули `go.mod` в `services/*`).
- **Веб:** `github.com/gofiber/fiber/v2` — быстрый HTTP фреймворк.
- **ORM:** `gorm.io/gorm` с драйвером `postgres` (и `sqlite` для тестов).
- **Аутентификация:** JWT (`github.com/golang-jwt/jwt/v5`).
- **Тестирование:** `testing` + `github.com/DATA-DOG/go-sqlmock` + in-memory SQLite для интеграционных тестов.

**Ключевые решения**
- Разделение на интерфейсы: сервисы зависят от интерфейсов репозиториев → легко мокать при тестах.
- Покрытие тестами: комбинируем unit (моки) и интеграционные (sqlite in-memory) тесты.
- Репозитории сохраняют версии секретов (history) — при изменении секрета создаётся новая версия.

**Ключевые файлы (быстрые ссылки для показа кода)**
- Auth service (сервис): [services/auth-service/internal/domain/auth/service.go](services/auth-service/internal/domain/auth/service.go#L1)
- Auth repo (GORM): [services/auth-service/internal/infra/gorm_user_repository.go](services/auth-service/internal/infra/gorm_user_repository.go#L1)
- Auth handlers: [services/auth-service/delivery/http/handlers.go](services/auth-service/delivery/http/handlers.go#L1)
- Vault service (сервис): [services/vault-service/internal/domain/vault/service.go](services/vault-service/internal/domain/vault/service.go#L1)
- Vault repo: [services/vault-service/internal/infrastructure/gorm_vault_repository.go](services/vault-service/internal/infrastructure/gorm_vault_repository.go#L1)
- Vault handlers: [services/vault-service/delivery/http/handlers.go](services/vault-service/delivery/http/handlers.go#L1)
- Docker compose: [docker-compose.yml](docker-compose.yml#L1)

--------------------------------------------------

**Как запустить (локально)**
1. Построить и запустить контейнеры:

```bash
docker-compose up -d --build
```

2. Проверить логи сервисов:

```bash
docker-compose logs -f auth-service
docker-compose logs -f vault-service
```

3. Если нужно запустить отдельный сервис (например, только `vault-service`):

```bash
docker-compose up -d vault-service
```

--------------------------------------------------

**Демонстрация рабочего функционала (curl)**

- Регистрация (auth):

```bash
curl -X POST http://localhost:8081/register \
	-H "Content-Type: application/json" \
	-d '{"email":"user@example.com","password":"pass"}'
```

- Логин (получение JWT):

```bash
curl -X POST http://localhost:8081/login \
	-H "Content-Type: application/json" \
	-d '{"email":"user@example.com","password":"pass"}'
# -> {"token":"..."}
```

- Создать Vault item:

```bash
curl -X POST http://localhost:8082/items \
	-H "Content-Type: application/json" \
	-H "Authorization: Bearer <TOKEN>" \
	-d '{"name":"gmail","username":"me","service":"email","tags":["personal"],"secret":"s3cr3t"}'
```

- Получить список:

```bash
curl -X GET http://localhost:8082/items \
	-H "Authorization: Bearer <TOKEN>"
```

- Получить item по id:

```bash
curl -X GET http://localhost:8082/items/1 \
	-H "Authorization: Bearer <TOKEN>"
```

- Обновить item (метаданные и/или секрет):

```bash
curl -X PUT http://localhost:8082/items/1 \
	-H "Content-Type: application/json" -H "Authorization: Bearer <TOKEN>" \
	-d '{"name":"gmail-new","secret":"newsecret"}'
```

- Удалить:

```bash
curl -X DELETE http://localhost:8082/items/1 \
	-H "Authorization: Bearer <TOKEN>"
```

--------------------------------------------------

**Тесты и coverage**
- Запустить unit+integration тесты и собрать coverage:

```bash
make generate-test-cover
```

- В проекте есть как unit-тесты (моки, sqlmock), так и in-memory интеграционные тесты (sqlite).

--------------------------------------------------

**Структура для показа (резюме слайда)**
- Слайд 1: Что делает проект (1–2 предложения)
- Слайд 2: Архитектура (схема: services → handlers → services → repositories → db)
- Слайд 3: Технологии и ключевые зависимости
- Слайд 4: Ключевые решения (интерфейсы, версии, тесты)
- Слайд 5: Команды запуска и live demo (curl)
- Слайд 6: Coverage, тесты и CI (если есть)
- Слайд 7: Вопросы и следующая работа

**FAQ / ответы на ожидаемые вопросы**
- Q: Почему GORM?  A: Быстрая интеграция с Postgres, миграции и удобный ORM-паттерн.
- Q: Почему JWT?  A: Лёгкая статeless-аутентификация для микросервисов.
- Q: Как масштабировать?  A: Выносить shared storage, подключать оповещения, ограничивать rate-limits на handlers.
