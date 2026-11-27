# Лабораторная работа №11 — Docker для связки Python + Go + Rust

**Студент:** Ву Тьен Минь
**Группа:** 221331
**Вариант:** 6 — каталог: товары

---

## Описание

Три сервиса в контейнерах в одной сети: Go-сервис и Python-шлюз из ЛР 10 и небольшой HTTP-сервис на Rust.
Запуск одной командой через docker-compose.

## Стек технологий

- **Docker**, docker-compose
- **Go** (Gin), **Python** (FastAPI), **Rust** (стандартная библиотека)

## Сервисы

| Сервис | Порт | Образ |
|---|---|---|
| `go-service` | 8091 | `docker/go.Dockerfile` (golang:1.25-alpine → alpine) |
| `py-service` | 8092 | `docker/python.Dockerfile` (python:3.12-slim) |
| `rust-service` (`/ping`, `/health`, `/info`) | 8093 | `docker/rust.Dockerfile` (rust:1-slim → debian-slim) |

## Выполненные задания

По таблице вариантов назначены задания **6, 8, 10**.

| Что сделано | Статус |
|---|---|
| Dockerfile для Go, Python и Rust (multi-stage для Go и Rust) | ✅ |
| docker-compose для трёх сервисов | ✅ |
| Пользовательская сеть `lr11net`, healthcheck у всех сервисов, настройки через `.env` (шаблон `.env.example`) | ✅ |
| Непривилегированный пользователь в Go-образе, `.dockerignore`, кэш слоя зависимостей Python | ✅ |

## Установка и запуск

```bash
git clone https://github.com/bururi665/LR11_6.git
cd LR11_6
docker compose up --build
```

После запуска все три контейнера переходят в состояние `healthy`:

```bash
curl http://localhost:8091/ping
curl http://localhost:8092/ping
curl http://localhost:8093/ping
```

Заказ через Python-шлюз (расчёт идёт в Go-сервисе по сети compose):

```bash
curl -X POST http://localhost:8092/orders -H "Content-Type: application/json" \
  -d '{"customer":"Ivan","lines":[{"name":"Item","price":3000,"qty":2}]}'
```

Ответ: `total` 6000, `discount` 300, `to_pay` 5700.

Проверка сети между контейнерами: `check_network.ps1`.

## Структура проекта

```
docker/          # go.Dockerfile, python.Dockerfile, rust.Dockerfile
go-service/      # Go-сервис из ЛР 10
py-service/      # Python-шлюз из ЛР 10
rust-service/    # HTTP-сервис на Rust
docker-compose.yml
```

## Тесты

```bash
cd go-service && go test ./... && cd ..
cd py-service && pip install -r requirements.txt && pytest && cd ..
cd rust-service && cargo test && cd ..
```

**Результат:** Go: 4 теста, Python: 7 тестов, Rust: 1 тест — все прошли
