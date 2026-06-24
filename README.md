# Swiggy Engine

A small Go-based order dispatch service with PostgreSQL persistence and a worker queue for dispatching orders.

## Features

- REST API to create and track orders
- PostgreSQL database backend
- Worker pool consumer for asynchronous order processing
- Docker Compose setup for local development

## Project Structure

- `cmd/engine/main.go` - application entrypoint
- `internal/dispatch` - repository, HTTP handlers, models, and worker logic
- `docker-compose.yml` - local PostgreSQL service definition
- `scripts/init.sql` - database schema initialization

## Prerequisites

- Go 1.25+
- Docker and Docker Compose

## Setup

1. Start PostgreSQL with Docker Compose:

```bash
docker compose up -d
```

2. Confirm the database and `orders` table are available:

```bash
docker exec -it swiggy-postgres-db psql -U admin -d swiggy_delivery -c "\dt"
```

3. Run the application:

```bash
go mod tidy
> go run cmd/engine/main.go
```

The service listens on port `8080`.

## API Endpoints

### Create Order

- URL: `POST /api/v1/orders`
- Content-Type: `application/json`
- Body:

```json
{
  "restaurant": "McDonalds",
  "item": "Big Mac"
}
```

- Example:

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"restaurant":"McDonalds","item":"Big Mac"}'
```

### Track Orders

- URL: `GET /api/v1/orders/track`

- Example:

```bash
curl http://localhost:8080/api/v1/orders/track
```

## Database

The PostgreSQL container uses the following credentials:

- User: `admin`
- Password: `secret`
- Database: `swiggy_delivery`
- Port: `5432`

The schema is initialized from `scripts/init.sql` when the database container is created.

## Notes

- If the database volume already exists, the init script will not rerun unless the volume is removed.
- If you want to reset the database:

```bash
docker compose down -v
docker compose up -d
```

## License

This project has no license specified.
