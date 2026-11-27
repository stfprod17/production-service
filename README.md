# Nexora

A modern online store with a product catalog, filters, administrator authentication, and a shopping cart.

## Features

- Browse the product catalog
- Search and filter products by category and price range
- Sort products
- Open a separate product page with a description and image
- Add products to the shopping cart
- Change product quantities and remove products from the cart
- Create, update, and delete products as an administrator
- Upload product images
- Swagger API documentation
- PostgreSQL database with automatic migrations
- Run the entire project using Docker Compose

## Tech Stack

| Component | Technologies |
| --- | --- |
| Backend | Go, net/http, gRPC |
| Database | PostgreSQL |
| Frontend | HTML, CSS, JavaScript |
| API Documentation | Swagger |
| Infrastructure | Docker, Docker Compose |
| Migrations | Goose |

## Project Structure

```text
cmd/app                  application entry point
configs                  application configuration
internal/app             HTTP, gRPC server, and routing
internal/domain          product domain logic
internal/dal             PostgreSQL migrations
pkg                      shared packages and clients
web                      Nexora frontend
docs                     Swagger documentation
Dockerfile               production Docker image
docker-compose.yml       application and PostgreSQL services
```

## Running with Docker

### Requirements

- Docker Desktop
- Git

### Clone the Project

```bash
git clone https://github.com/stfprod17/production-service.git
cd production-service
```

### Start the Application

```bash
docker compose up --build
```

After startup:

- Application: http://localhost:10000
- Swagger UI: http://localhost:10000/swagger/index.html
- PostgreSQL: localhost:5432

### Stop the Application

```bash
docker compose down
```

## Administrator Authentication

Administrator operations require authentication.

Default credentials for local development:

```text
Email: admin@example.com
Password: admin
```

For production, set your own `ADMIN_EMAIL` and `ADMIN_PWD` environment variables.

## API

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/products` | List products |
| GET | `/api/products/:id` | Get a single product |
| POST | `/api/products` | Create a product |
| PUT | `/api/products/:id` | Update a product |
| DELETE | `/api/products/:id` | Delete a product |
| POST | `/api/auth/login` | Administrator login |
| GET | `/api/health` | Health check |

## Service Contracts

The Protobuf contracts are stored in a separate repository:

https://github.com/stfprod17/production-service-contracts

## Local Go Run

```bash
go mod tidy
go run ./cmd/app -config configs/config.local.yaml
```

For local execution, PostgreSQL must be available and the required connection variables must be configured in the environment.

## Project Status

This project is a production-style online store with separate domain logic, PostgreSQL storage, database migrations, HTTP/gRPC APIs, and a frontend interface.