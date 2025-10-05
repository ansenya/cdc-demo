# CDC + Semantic Search Demo

Этот проект показывает, как можно собрать цепочку: CDC (Change Data Capture), Kafka, Elasticsearch, Docker и
семантический поиск на эмбеддингах [deepvk/USER-2](https://huggingface.co/deepvk/USER2-base) .

# Как это устроено

- CDC пайплайн:
    - PostgreSQL → Debezium → Kafka → Worker → NLP → Elasticsearch
    - Worker слушает изменения в базе, считает эмбеддинги (через отдельный NLP сервис) и индексирует документы в
      Elasticsearch.

- Поиск:
    - API → NLP → Elasticsearch
    - К API приходит поисковый запрос, он превращается в вектор с помощью NLP. Потом ищем по этому вектору и по BM25,
      чтобы ответ был релевантнее.

Пример:

| Обычный поиск по словам                            | Поиск с эмбеддингами                                |
|----------------------------------------------------|-----------------------------------------------------|
| ![keyword](./images/depression-keyword-search.png) | ![keyword](./images/depression-semantic-search.png) |
| ![keyword](./images/kafka-keyword-search.png)      | ![keyword](./images/kafka-semantic-search.png)      |

На картинках видно: с эмбеддингами поисковик реально лучше понимает смысл запроса, находит то, что нужно (или похожее),
даже если в
тексте не было точных совпадений.

# Зачем это всё

CDC позволяет получать обновления из базы сразу, как только что-то поменялось.  
Семантический поиск возвращает результаты не только по совпадению слов, но и по смыслу запроса.

# Архитектура

- Сохранение, обновление и удаление данных:  
  Postgres → Debezium connector → Kafka → Worker → NLP (deepvk/USER-2) → Elasticsearch.

- Поиск:  
  Веб → API → NLP (если нужен embedding-поиск) → Elasticsearch (и BM25, и по векторам).

# Как запустить

```
docker-compose up -d --build
```

Фронт откроется на `localhost:8081`.  
Бэк на `localhost:8082`.

# Структура проекта

- `api/` — Go API (поиск и CRUD)
- `worker/` — слушает события из Kafka, считает эмбеддинги, складывает всё в Elasticsearch
- `nlp/` — сервис для подсчёта эмбеддингов (Python, `deepvk/USER-2`)
- `connect/` — Debezium + Kafka Connect (конфигурация)
- `db/` — SQL-инициализация и сиды
- `web/` — простой фронтенд для проверки

# Технологии

- CDC Debezium, Kafka
- PostgreSQL 17
- Elasticsearch 9
- Embeddings: deepvk/USER-2
- Backend: Go
- NLP: Python (FastAPI)
- Docker Compose

# Что в итоге

Здесь собран полный CDC-поток — от базы до поискового индекса.
Показано, как работает векторный поиск и BM25 в тандеме.
Микросервисная архитектура на Go и Python, всё разворачивается в Docker.

Главная задача — пример бэкенда и инфраструктуры для современного поиска (а ещё заготовка для рекомендаций 🙃).  
Фронт простенький, сделан чтобы было наглядно.

___
P.S. если фронт сломается и перестанет отправлять запросы на API, то нужно перезазрузить страницу.