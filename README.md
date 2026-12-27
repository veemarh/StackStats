# StackStats

**StackStats** — приложение для сбора и анализа вопросов Stack Overflow с использованием [Stack Exchange API](https://api.stackexchange.com/)

## Возможности

- Сбор вопросов Stack Overflow начиная с 2019 года
- Анализ количества вопросов по технологическим тегам
- Расчет доли вопросов с принятым ответом по технологическим тегам
- Расчет среднего количества ответов на вопрос в разрезе технологических тегов
- Расчет среднего количества просмотров вопроса в разрезе технологических тегов

## Технологии

- **Сервер:** Go, gRPC, Go net/http
- **Пользовательский интерфейс:** TypeScript, React, Vite, Nginx, Recharts
- **База данных:** MongoDB
- **Контейнеризация и развертывание:** Docker, Docker Compose
- **Data source:** Stack Exchange API 2.3

## Запуск
### Требования

- Docker Engine
- Docker Compose v2

### Подготовка

Клонируйте репозиторий:

```bash
git clone https://github.com/veemarh/StackStats.git
cd StackStats
```

При наличии ключа Stack Exchange API создайте в корневом каталоге проекта файл .env:

```bash
STACK_API_KEY=<ключ>
```

Ключ необязателен, но увеличивает дневную квоту запросов к Stack Exchange API. Без ключа доступная квота существенно ограничена

### Запуск StackStats

Соберите образы и запустите контейнеры:

```bash
docker compose up --build -d
```

После запуска веб-интерфейс доступен по адресу:

http://localhost:8088

HTTP API сервиса Data доступен по адресу:

http://localhost:8081

### Проверка работы StackStats

Проверить доступность сервиса Data можно запросом:

```bash
curl http://localhost:8081/api/health
```

Посмотреть логи сервиса Collector:

```bash
docker compose logs -f collector
```

## Тесты

Реализованы модульные и интеграционные тесты для сервисов Data и Collector.
Тесты запускаются в Docker.

Запустить тесты:

```bash
docker compose -f docker-compose.test.yml up --build --abort-on-container-exit --exit-code-from tests
```

Информация о покрытии сохраняется в `backend/coverage/coverage.out`.

Остановить и удалить контейнеры для тестирования:

```bash
docker compose -f docker-compose.test.yml down
```
