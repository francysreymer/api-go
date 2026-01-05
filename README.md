# API Go

A RESTful API built with Go (Golang) that provides product management and user authentication features. This project demonstrates clean architecture principles, JWT authentication, and comprehensive API documentation.

## Features

- 🔐 **JWT Authentication** - Secure token-based authentication
- 📦 **Product Management** - Full CRUD operations for products
- 👤 **User Management** - User registration and authentication
- 📚 **Swagger Documentation** - Interactive API documentation
- 🗄️ **SQLite Database** - Lightweight database for development
- 🏗️ **Clean Architecture** - Well-organized project structure

## Project Structure

```
api-go/
├── cmd/
│   └── server/          # Application entry point
├── configs/            # Configuration management
├── docs/               # Swagger documentation files
├── internal/
│   ├── dto/            # Data Transfer Objects
│   └── entity/         # Domain entities and business logic
│       └── infra/      # Infrastructure layer
│           ├── database/    # Database implementations
│           └── webserver/  # HTTP handlers
├── pkg/                # Reusable packages
│   └── entity/         # Shared entity utilities
└── test/               # HTTP test files
```

## Technologies & Packages

### Core Framework & Routing
- **[chi](https://github.com/go-chi/chi)** (`v5.2.3`) - Lightweight, idiomatic HTTP router
- **[chi/middleware](https://github.com/go-chi/chi)** - Middleware for logging, recovery, etc.

### Authentication & Security
- **[go-chi/jwtauth](https://github.com/go-chi/jwtauth)** (`v1.2.0`) - JWT authentication middleware for Chi
- **[golang.org/x/crypto](https://golang.org/x/crypto)** (`v0.46.0`) - Bcrypt for password hashing

### Database & ORM
- **[GORM](https://gorm.io)** (`v1.31.1`) - The fantastic ORM library for Go
- **[GORM SQLite Driver](https://gorm.io/driver/sqlite)** (`v1.6.0`) - SQLite driver for GORM

### Configuration Management
- **[Viper](https://github.com/spf13/viper)** (`v1.21.0`) - Configuration management with support for multiple formats

### API Documentation
- **[swaggo/swag](https://github.com/swaggo/swag)** (`v1.16.6`) - Swagger documentation generator
- **[swaggo/http-swagger](https://github.com/swaggo/http-swagger)** (`v1.3.4`) - HTTP handler for Swagger UI

### Utilities
- **[google/uuid](https://github.com/google/uuid)** (`v1.6.0`) - UUID generation and parsing

## Getting Started

### Prerequisites

- Go 1.24.2 or higher
- Swag CLI (for generating documentation)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/francysreymer/api-go.git
cd api-go
```

2. Install dependencies:
```bash
go mod download
```

3. Install Swag CLI (if not already installed):
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

4. Create a `.env` file in the root directory:
```env
DB_DRIVER=sqlite
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=api_go
WEB_SERVER_PORT=8080
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_EXPIRES_IN=3600
```

5. Generate Swagger documentation:
```bash
swag init -g cmd/server/main.go
```

6. Run the application:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Products (Protected - Requires JWT)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/products` | List all products (with pagination) |
| GET | `/products/{id}` | Get a product by ID |
| POST | `/products` | Create a new product |
| PUT | `/products/{id}` | Update a product |
| DELETE | `/products/{id}` | Delete a product |

**Query Parameters for GET `/products`:**
- `page` (required): Page number
- `limit` (required): Items per page
- `sort` (optional): Sort order (`asc` or `desc`), default: `asc`

### Users (Public)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/users` | Create a new user |
| POST | `/users/generate_token` | Generate JWT token |

### Documentation

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/docs/*` | Swagger UI documentation |

## Authentication

1. **Create a user:**
```bash
POST /users
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "securepassword"
}
```

2. **Get JWT token:**
```bash
POST /users/generate_token
{
  "email": "john@example.com",
  "password": "securepassword"
}
```

3. **Use the token:**
Include the token in the `Authorization` header for protected endpoints:
```
Authorization: Bearer <your-jwt-token>
```

## API Documentation

Interactive Swagger documentation is available at:
- **Swagger UI**: `http://localhost:8080/docs/index.html`
- **Swagger JSON**: `http://localhost:8080/docs/swagger.json`

## Project Architecture

This project follows **Clean Architecture** principles:

- **Domain Layer** (`internal/entity`): Business entities and validation logic
- **Application Layer** (`internal/dto`): Data Transfer Objects for API requests/responses
- **Infrastructure Layer** (`internal/entity/infra`): Database implementations and HTTP handlers
- **Presentation Layer** (`cmd/server`): HTTP server setup and routing

## Development

### Running Tests

Test files are available in the `test/` directory using HTTP files format.

### Regenerating Documentation

After modifying Swagger annotations, regenerate the documentation:
```bash
swag init -g cmd/server/main.go
```

## License

Apache 2.0 License - see LICENSE file for details

## Contact

- **Name**: API Go
- **Email**: api-go@example.com
