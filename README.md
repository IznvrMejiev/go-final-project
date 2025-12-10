# Планировщик задач — итоговый проект

Веб-сервер планировщика задач на Go с поддержкой SQLite, фронтендом и аутентификацией по паролю.

## Функции

-  Добавление/редактирование/удаление/отметка выполненных задач
-  Поддержка повторяющихся задач (правила: d — каждые N дней, w — по дням недели, m — по дням месяца, y — по дате в году)
-  Простая аутентификация по паролю (cookie-based token)
-  REST API с JSON
-  Веб-интерфейс во фронтенде

## Быстрый старт локально

### Требования
- Go 1.20+
- (Опционально) Docker

### Запуск

1. Клонируйте репозиторий и перейдите в директорию:
```bash
cd go-final-project
```

2. Запустите сервер (без аутентификации):
```bash
go run .
```

3. Откройте браузер и перейдите на `http://localhost:7540`.

### С включённой аутентификацией

```bash
# Windows (PowerShell):
$env:TODO_PASSWORD = "mypass"
go run .

# Linux/macOS:
export TODO_PASSWORD=mypass
go run .
```

При запуске с паролем неаутентифицированные пользователи будут перенаправлены на `/login.html`.

## API

### Без аутентификации (если TODO_PASSWORD не задан)

- `GET /` — главная страница
- `GET /api/nextdate?now=YYYYMMDD&date=YYYYMMDD&repeat=<rule>` — вычисление следующей даты по правилу

### С аутентификацией (если TODO_PASSWORD задан)

- `POST /api/signin` — вход  
  Запрос: `{ "password": "..." }`  
  Ответ: `{ "token": "..." }` (также устанавливает cookie `token` на 8 часов)

- `POST /api/task` — создание задачи  
  Запрос: `{ "title": "...", "date": "YYYYMMDD", "comment": "...", "repeat": "..." }`  
  Ответ: `{ "id": "123" }`

- `GET /api/task?id=123` — получение задачи  
  Ответ: `{ "id": 123, "title": "...", "date": "...", "comment": "...", "repeat": "..." }`

- `PUT /api/task` — обновление задачи  
  Запрос: `{ "id": 123, "title": "...", "date": "YYYYMMDD", "comment": "...", "repeat": "..." }`  
  Ответ: `{}`

- `DELETE /api/task?id=123` — удаление задачи  
  Ответ: `{}`

- `POST /api/task/done?id=123` — отметить задачу выполненной  
  (для одноразовых задач — удаляет; для периодических — вычисляет следующую дату)  
  Ответ: `{}`

- `GET /api/tasks` — список всех задач  
  Ответ: `{ "tasks": [...] }`

## Тесты

Запуск всех тестов:
```bash
go test ./tests
```

Если включена аутентификация (`TODO_PASSWORD`), перед запуском тестов нужно получить токен и вставить его в `tests/settings.go`:

1. Вычислите токен (PowerShell):
```powershell
$password = "mypass"; $salt = "todo-static-salt-please-change"
[System.BitConverter]::ToString((New-Object System.Security.Cryptography.SHA256Managed).ComputeHash([System.Text.Encoding]::UTF8.GetBytes($password + $salt))).Replace("-", "").ToLower()
```

2. Или получите от сервера:
```bash
curl -X POST -H "Content-Type: application/json" -d '{"password":"mypass"}' http://localhost:7540/api/signin
```

3. Скопируйте значение `token` из ответа и вставьте в `tests/settings.go`:
```go
var Token = `YOUR_TOKEN_HERE`
```

4. Запустите тесты:
```bash
go test ./tests
```

## Docker

### Сборка образа

```bash
docker build -t todo-server .
```

### Запуск контейнера

#### Вариант 1: с локальной БД на хосте (рекомендуется)

**Windows (PowerShell):**
```powershell
docker run -p 7540:7540 `
  -v C:\path\to\scheduler.db:/data/scheduler.db `
  -e TODO_DBFILE=/data/scheduler.db `
  -e TODO_PORT=7540 `
  -e TODO_PASSWORD=mypass `
  todo-server
```

**Linux/macOS:**
```bash
docker run -p 7540:7540 \
  -v /path/to/scheduler.db:/data/scheduler.db \
  -e TODO_DBFILE=/data/scheduler.db \
  -e TODO_PORT=7540 \
  -e TODO_PASSWORD=mypass \
  todo-server
```

#### Вариант 2: без паролей (открытый доступ)

```bash
docker run -p 7540:7540 \
  -v /path/to/scheduler.db:/data/scheduler.db \
  -e TODO_DBFILE=/data/scheduler.db \
  todo-server
```

Затем откройте `http://localhost:7540` в браузере.

## Заметки

- Токен генерируется как hex(SHA256(password + "todo-static-salt-please-change"))
- Это демонстрационная реализация; для продакшена используйте полноценную JWT-библиотеку с подписью и секретом
- БД SQLite хранится локально (по умолчанию `scheduler.db` в директории запуска)
- Все API-запросы защищены middleware аутентификации при установленном `TODO_PASSWORD`