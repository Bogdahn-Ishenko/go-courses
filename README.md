# go-courses

Сервис для синхронизации, хранения и полнотекстового поиска фильмов на базе PostgreSQL и Redis.

## Запуск

Старт приложения из корня
```bash
go run ./cmd/app
```


> Swagger UI после запуска доступен по адресу: `http://localhost:8080/swagger/index.html`


### HTTP

Главная страница: `http://localhost:8080`

Страница с результатом запроса `http://localhost:8080/results?q=<запрос>`


> Шаблоны страниц описаны в директории `handler/http/templates/`

### gRPC

gRPC: `localhost:9090`




### Kubernetes


Сборка k8s
```bash
docker build -t catalog-service:latest .
kubectl apply -f k8s/
```


Проброс порта и проверка запроса при двух готовых репликах (`kubectl get pods`):
```bash
kubectl port-forward svc/catalog-service 8080:8080
curl http://localhost:8080/last-movie
# {"id":44974,"title":"Турбо","year":2013,"director":"David Soren"}
```


Изменение числа реплик:
```bash
kubectl scale deployment catalog-service --replicas=3
```

### Docker Compose

Запуск контейнера приложения:
```bash
docker compose up --build
```

Запуск с переопределением `MOVIE_BASE_URL`:
```bash
MOVIE_BASE_URL=https://homeworksite.site docker compose up --build
```

Остановка:
```bash
docker compose down
```

## Применение миграций

Файл миграции встраивается в приложение при компиляции через директиву `//go:embed migrations/*.sql` в `cmd/app/db.go` и автоматически выполняется при каждом старте сервиса в функции `InitDB` с помощью `goose.Up(db, "migrations")` до начала синхронизации.

---

**Схема базы данных**
| Колонка | Тип данных | Ограничения | Описание |
| :--- | :--- | :--- | :--- |
| `id` | `INT` | `PRIMARY KEY` | Уникальный идентификатор фильма |
| `title` | `TEXT` | `NOT NULL` | Название фильма (индексируется в Redis) |
| `year` | `INT` | `NOT NULL` | Год выхода фильма |
| `director` | `TEXT` | `NOT NULL` | Режиссёр фильма (индексируется в Redis) |
| `genre` | `TEXT` | `NULL` | Жанр фильма |
| `duration_minutes` | `INT` | `NULL` | Длительность фильма в минутах |
| `wikidata_id` | `TEXT` | `NULL` | Идентификатор фильма в Wikidata (например, `Q29658`) |
| `poster_image_url` | `TEXT` | `NULL` | Прямая ссылка на изображение постера |
| `ratings` | `DOUBLE PRECISION` | `NULL` | Учебный рейтинг фильма (от `6.0` до `9.5`) |


> Схема базы данных описана в директории `cmd/app/migrations/`

## Переменные окружения


| Переменная | Назначение | Значение по умолчанию |
| :--- | :--- | :--- |
| `MOVIE_BASE_URL` | Базовый URL внешнего API фильмов | `https://homeworksite.site` |
| `HTTP_ADDR` | Адрес и порт HTTP-сервера | `:8080` |
| `GRPC_ADDR` | Адрес и порт gRPC-сервера | `:9090` |
| `DATABASE_URL` | DSN для подключения к PostgreSQL | `postgres://user:password@localhost:5432/movies_db?sslmode=disable` |
| `REDIS_ADDR` | Адрес сервера Redis (`host:port`, без пароля) | `localhost:6379` |

## Структура индекса и кэша в Redis

### Обратный индекс
* **Ключ:** `idx:word:<слово>` (структура данных `SET`, хранится без TTL).
* **Индексируемые поля:** `title` и `director`.
* **Формирование:** текст разбивается по непрерывным последовательностям букв и цифр, все слова приводятся к нижнему регистру. В множество `SET` записываются уникальные `id` фильмов, содержащих это слово.

### Кэш поисковых ответов
* **Ключ:** `cache:search:<нормализованный_запрос>` (структура данных `STRING`, содержит сериализованный JSON-ответ).
* **Время жизни (TTL):** `3600` секунд с момента записи (при повторном чтении TTL не продлевается). Ошибки `400`/`500` не кэшируются. Повторные запросы отдаются напрямую из Redis без обращения к PostgreSQL.

## Логика многословного поиска

Для запросов из нескольких слов выбрана логика **AND** (пересечение множеств в Redis командой `SINTER`). 
>Фильм попадает в результат только если в его названии или имени режиссёра встречаются все слова из поискового запроса.

## Тестирование

Запуск всех юнит и интеграционных тестов
```bash
go test ./...
```
>Используется Testcontainers с модулями PostgreSQL и Redis

Замер покрытия приложения тестами
 ```bash
go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

## Примеры запросов

Поиск по одному слову:
```bash
curl "http://localhost:8080/search?q=Solaris"
curl "http://localhost:8080/search?q=SOLARIS"
```

Поиск по нескольким словам:
```bash
curl "http://localhost:8080/search?q=Andrei%20Tarkovsky"
```

Пример ответа (`200 OK`):
```json
[
  {
    "id": 1,
    "title": "Solaris",
    "year": 1972,
    "director": "Andrei Tarkovsky"
  }
]
```

> Если совпадений нет, возвращается `200 OK` с пустым массивом `[]`. При пустом, отсутствующем или состоящем только из пробелов параметре `q` возвращается `400 Bad Request`.

