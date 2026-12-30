# StackStats

**StackStats** is an application for collecting and analyzing Stack Overflow questions using the [Stack Exchange API](https://api.stackexchange.com/)

![StackStats dashboard](docs/images/dashboard.png)

## Features

- Collection of Stack Overflow questions posted since 2019
- Analysis of question counts by technology tag
- Calculation of the percentage of questions with an accepted answer by technology tag
- Calculation of the average number of answers per question by technology tag
- Calculation of the average number of views per question by technology tag

## Technologies

- **Server:** Go, gRPC, Go net/http
- **User interface:** TypeScript, React, Vite, Nginx, Recharts
- **Database:** MongoDB
- **Containerization and deployment:** Docker, Docker Compose
- **Data source:** Stack Exchange API 2.3

## Running
### Requirements

- Docker Engine
- Docker Compose v2

### Preparation

Clone the repository:

```bash
git clone https://github.com/veemarh/StackStats.git
cd StackStats
```

If you have a Stack Exchange API key, create a .env file in the project root:

```bash
STACK_API_KEY=<key>
```

The API key is optional, but it increases the daily request quota for the Stack Exchange API. Without a key, the available quota is substantially limited

### Starting StackStats

Build the images and start the containers:

```bash
docker compose up --build -d
```

After startup, the web interface is available at:

http://localhost:8088

The Data service HTTP API is available at:

http://localhost:8081

### Verifying StackStats

Check that the Data service is running:

```bash
curl http://localhost:8081/api/health
```

View the Collector service logs:

```bash
docker compose logs -f collector
```

## Tests

Unit and integration tests are implemented for the Data and Collector services.
Tests are run in Docker.

Run the tests:

```bash
docker compose -f docker-compose.test.yml up --build --abort-on-container-exit --exit-code-from tests
```

Coverage information is saved to `backend/coverage/coverage.out`.

Stop and remove the test containers:

```bash
docker compose -f docker-compose.test.yml down
```
