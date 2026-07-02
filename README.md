# Todo API

REST API для управления пользователями и задачами.

Проект разработан на Go с использованием маршрутизатора Chi и документирован с помощью Swaggo (Swagger).

---

## Возможности

### Пользователи

- Получить список пользователей
- Получить пользователя по ID
- Создать пользователя
- Обновить пользователя
- Удалить пользователя

### Задачи

- Получить список задач
- Получить задачу по ID
- Создать задачу
- Обновить задачу
- Удалить задачу

---

## Используемые технологии

- Go 1.22
- Chi Router
- Swaggo
- Swagger UI

---

## Установка

Клонировать репозиторий:

```bash
git clone https://gitverse.ru/netology/ai-assist-it.git
cd ai-assist-it
```

Установить зависимости:

```bash
go mod tidy
```

---

## Генерация Swagger

Установить Swag (если ещё не установлен):

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

Сгенерировать документацию:

```bash
swag init
```

Будут созданы файлы:

```
docs/
├── docs.go
├── swagger.json
└── swagger.yaml
```

---

## Запуск проекта

```bash
go run .
```

Сервер будет доступен по адресу

```
http://localhost:8080
```

---

## Swagger UI

Документация API:

```
http://localhost:8080/swagger/index.html
```

---

## Основные маршруты

### Users

| Метод | URL |
|-------|-----|
| GET | /api/v1/users |
| GET | /api/v1/users/{id} |
| POST | /api/v1/users |
| PUT | /api/v1/users/{id} |
| DELETE | /api/v1/users/{id} |

### Todos

| Метод | URL |
|-------|-----|
| GET | /api/v1/todos |
| GET | /api/v1/todos/{id} |
| POST | /api/v1/todos |
| PUT | /api/v1/todos/{id} |
| DELETE | /api/v1/todos/{id} |

---

## Примеры запросов

### Создать пользователя

```bash
curl -X POST http://localhost:8080/api/v1/users \
-H "Content-Type: application/json" \
-d '{
  "email":"ivan@example.com",
  "name":"Иван Иванов"
}'
```

---

### Получить список пользователей

```bash
curl http://localhost:8080/api/v1/users
```

---

### Создать задачу

```bash
curl -X POST http://localhost:8080/api/v1/todos \
-H "Content-Type: application/json" \
-d '{
  "user_id":1,
  "title":"Изучить Swagger",
  "description":"Добавить документацию",
  "done":false
}'
```

---

### Получить список задач

```bash
curl http://localhost:8080/api/v1/todos
```

---

## Структура проекта

```
.
├── docs
├── internal
│   ├── handlers
│   └── models
├── main.go
├── go.mod
├── go.sum
└── README.md
```

---

## Проверка проекта

Сборка:

```bash
go build
```

Генерация Swagger:

```bash
swag init
```

Запуск:

```bash
go run .
```

---

## Автор

Дмитрий

Учебный проект Netology.
