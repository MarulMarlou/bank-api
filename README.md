# Bank API

Этот репозиторий содержит RESTful API для банковской системы, написанный на Go.

## Функциональность

- Регистрация пользователей и аутентификация (JWT)
- Управление счетами: создание, просмотр, пополнение, снятие средств
- Переводы между счетами
- Генерация виртуальных карт с PGP шифрованием и HMAC
- Логирование транзакций
- Управление кредитами: создание кредита с аннуитетным графиком платежей
- Аналитика: ежемесячные доходы/расходы, кредитная нагрузка, прогноз баланса
- Фоновый планировщик для обработки просроченных кредитных платежей
- Интеграция с ЦБ РФ (SOAP) для получения ключевой ставки
- Email уведомления через SMTP

## Технологический стек

- Go
- PostgreSQL
- Gorilla Mux
- Logrus для логирования
- OpenPGP для шифрования данных карт
- golang-jwt/jwt для аутентификации
- go-mail/mail для отправки email
- beevik/etree для парсинга SOAP XML

## Настройка проекта

### Предварительные требования

- Go 1.20+
- PostgreSQL
- GPG (для генерации PGP ключей)

### База данных

1. Создайте базу данных PostgreSQL:
   ```bash
   createdb bank_api
   ```
2. Выполните SQL миграции:
   ```bash
   migrate -path migrations -database "postgres://postgres:пароль@localhost:5432/bank_api?sslmode=disable" up
   ```

### Переменные окружения

Создайте файл `.env` в корне проекта:

```dotenv
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=ваш_пароль_бд
DB_NAME=bank_api
SERVER_PORT=8080
JWT_SECRET=ваш_jwt_секрет
HMAC_SECRET=ваш_hmac_секрет
PGP_PUB_KEY_PATH=/абсолютный/путь/к/public.key
PGP_PRIV_KEY_PATH=/абсолютный/путь/к/private.key
PGP_PASSPHRASE=ваш_pgp_пароль
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=no-reply@example.com
SMTP_PASS=ваш_smtp_пароль
LOG_LEVEL=info
``` 

### Генерация PGP ключей

```bash
# Генерация ключа
gpg --full-generate-key

# Экспорт публичного ключа
gpg --armor --export you@example.com > public.key
# Экспорт приватного ключа
gpg --armor --export-secret-keys you@example.com > private.key
```  

### Установка зависимостей

```bash
go mod tidy
``` 

### Сборка и запуск

```bash
go build -o bank-api ./cmd/main.go
./bank-api
``` 

Сервер запускается на порту `8080` по умолчанию.

## API эндпоинты

### Публичные

- `POST /register` - Регистрация пользователя
- `POST /login` - Аутентификация и получение JWT токена

### Защищённые (требуют `Authorization: Bearer <токен>`)

- `POST /accounts` - Создание счёта
- `GET /accounts` - Список счетов пользователя
- `POST /accounts/{id}/deposit` - Пополнение счёта
- `POST /accounts/{id}/withdraw` - Снятие со счёта
- `POST /transfer` - Перевод между счетами
- `POST /cards` - Генерация виртуальной карты
- `GET /cards?account_id={id}` - Список карт
- `POST /credits` - Создание кредита
- `GET /credits/{creditId}/schedule` - Получение графика платежей
- `GET /analytics` - Получение месячной аналитики
- `GET /accounts/predict?account_id={id}&days={n}` - Прогноз баланса

## Тестирование

Используйте Postman или `curl` для взаимодействия с эндпоинтами.

### Примеры запросов

1. **Регистрация**:
   ```bash
   curl -X POST http://localhost:8080/register \
     -H "Content-Type: application/json" \
     -d '{"username":"test","email":"test@example.com","password":"secret"}'
   ```

2. **Логин**:
   ```bash
   curl -X POST http://localhost:8080/login \
     -H "Content-Type: application/json" \
     -d '{"email":"test@example.com","password":"secret"}'
   ```

3. **Создание счёта**:
   ```bash
   curl -X POST http://localhost:8080/accounts \
     -H "Authorization: Bearer ВАШ_JWT_ТОКЕН"
   ```

4. **Пополнение счёта**:
   ```bash
   curl -X POST http://localhost:8080/accounts/ID_СЧЁТА/deposit \
     -H "Authorization: Bearer ВАШ_JWT_ТОКЕН" \
     -H "Content-Type: application/json" \
     -d '{"amount":1000}'
   ```

## Структура кода

- `cmd/main.go` - Точка входа в приложение
- `internal/config` - Загрузчик конфигурации
- `internal/models` - Доменные модели
- `internal/repositories` - Слой доступа к данным
- `internal/services` - Бизнес-логика
- `internal/handlers` - HTTP обработчики
- `internal/utils` - Утилиты (криптография, JWT, логгер)
- `scheduler` - Фоновые задачи
- `migrations` - SQL миграции для базы данных

## Архитектура

Проект построен по принципам чистой архитектуры:

1. **Models** - структуры данных и валидация
2. **Repositories** - работа с базой данных
3. **Services** - бизнес-логика
4. **Handlers** - HTTP обработка
5. **Middleware** - JWT аутентификация
6. **Scheduler** - фоновые задачи

## Безопасность

- Пароли хешируются с помощью bcrypt
- Данные карт шифруются PGP + HMAC для целостности
- CVV хешируется bcrypt
- JWT токены для аутентификации
- Проверка прав доступа к ресурсам

## Автор

Проект разработан в рамках курса по изучению Go.
