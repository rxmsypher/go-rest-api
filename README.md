# go-rest-service

Учебный REST API на Go для портфолио: CRUD пользователей в PostgreSQL.
Проект можно использовать для учёбы, расширять и улучшать.

## Как запустить

1. Создайте базу PostgreSQL с именем `go_rest_service`.
2. Примените таблицу `users` из файла `users_migration.sql`.
3. В каталоге `cmd/go-rest-service` скопируйте `.env.example` в `.env` и укажите своего пользователя и пароль:

```
DATABASE_URL=postgres://user:password@localhost:5432/go_rest_service?sslmode=disable
```

Файл `.env` читается при старте. В git его коммитить не нужно.

4. Перейдите в `cmd/go-rest-service` и запустите:

```
go run .
```

Сервер слушает `http://localhost:8080`.

Запросы удобно слать из Postman или curl. Маршруты заданы в `cmd/go-rest-service/main.go`.
Пример curl запроса:
GET — получить всех пользователей --- curl.exe -i http://localhost:8080/users

## Эндпоинты

| Метод | Путь | Что делает |
| --- | --- | --- |
| GET | `/users` | список пользователей |
| GET | `/users/{id}` | один пользователь |
| POST | `/users` | создать |
| PATCH | `/users/{id}` | обновить имя, возраст или статус |
| DELETE | `/users/{id}` | удалить |

Поле `status` принимает только `active` или `inactive`. Возраст — от 18.

Пример создания:

```json
{"name": "Ann", "age": 30, "status": "active"}
```

## Тесты

Из корня модуля:

```
go test ./...
```
## Спасибо за внимание!