# Login Authentication Service

A complete JWT-based authentication system built with Go, following Clean Architecture principles. Features user registration, login, token refresh, and role-based access control.

## Features

- **User Authentication**: Secure signup and login with JWT tokens
- **Password Security**: bcrypt hashing with strong validation requirements
- **Token Management**: JWT access tokens with refresh token mechanism using httpOnly cookies
- **Role-Based Access Control**: User and admin roles with protected endpoints
- **Clean Architecture**: Modular design following Uncle Bob's principles
- **Database Integration**: PostgreSQL with migrations
- **Security**: CORS, input validation, and SQL injection protection

## Project Structure

```
login/
├── cmd/server/                 # Application entry point
├── internal/
│   ├── entities/              # Business entities (User, Role)
│   ├── usecases/              # Business logic layer
│   ├── interfaces/            # Repository and service contracts
│   ├── infrastructure/        # Database, JWT, password services
│   │   ├── database/          # PostgreSQL repositories
│   │   └── jwt/              # JWT token service
│   ├── delivery/http/         # HTTP handlers and middleware
│   │   ├── handlers/          # REST API handlers
│   │   └── middleware/        # Auth, CORS, logging middleware
│   └── config/               # Configuration management
├── pkg/
│   ├── errors/               # Custom error types
│   └── validator/            # Input validation
├── migrations/               # Database migration files
├── main.go                  # Application launcher
├── .env.example             # Environment variables template
└── README.md
```

## Prerequisites

- Go 1.23.1 or later
- PostgreSQL 12 or later

## Setup Instructions

### 1. Clone and Setup Environment

```bash
# Clone the repository
git clone <repository-url>
cd login

# Copy environment template
cp .env.example .env

# Edit .env with your configuration
nano .env
```

### 2. Configure Environment Variables

Update `.env` with your settings:

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=login_db

# JWT Secrets (generate secure random strings)
JWT_ACCESS_SECRET=your_super_secret_access_key_here_minimum_32_characters
JWT_REFRESH_SECRET=your_super_secret_refresh_key_here_minimum_32_characters

# Cookie Configuration
COOKIE_DOMAIN=
COOKIE_SECURE=true  # Set to true in production with HTTPS
COOKIE_SAME_SITE=Lax
```

### 3. Database Setup

```bash
# Create database
createdb login_db

# Run migrations
psql -d login_db -f migrations/001_create_users_table.sql
psql -d login_db -f migrations/002_create_refresh_tokens_table.sql
```

### 4. Install Dependencies

```bash
go mod tidy
```

### 5. Run the Application

```bash
# Method 1: Using main.go launcher
go run main.go

# Method 2: Direct server execution
go run cmd/server/main.go

# Method 3: Build and run
go build -o bin/login-server cmd/server/main.go
./bin/login-server
```

The server will start on `http://localhost:8080`

## API Endpoints

### Public Endpoints

- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh access token
- `GET /health` - Health check

### Protected Endpoints (Requires Authentication)

- `POST /api/v1/auth/logout` - User logout
- `GET /api/v1/auth/profile` - Get user profile
- `GET /api/v1/protected/user` - Protected user endpoint

### Admin Endpoints (Requires Admin Role)

- `GET /api/v1/protected/admin/dashboard` - Admin dashboard

## API Usage Examples

### Register a New User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "SecurePass123!"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "SecurePass123!"
  }'
```

### Access Protected Endpoint

```bash
# Using httpOnly cookies (recommended)
curl -X GET http://localhost:8080/api/v1/auth/profile \
  -H "Cookie: access_token=YOUR_ACCESS_TOKEN"

# Or using Authorization header (fallback)
curl -X GET http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### Refresh Token

```bash
# Tokens are automatically sent via httpOnly cookies
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Cookie: refresh_token=YOUR_REFRESH_TOKEN"

# Or if using a browser, simply make the request - cookies are sent automatically
curl -X POST http://localhost:8080/api/v1/auth/refresh
```

## Password Requirements

- Minimum 8 characters, maximum 128 characters
- At least one uppercase letter
- At least one lowercase letter
- At least one number
- At least one special character

## Security Features

- **Password Hashing**: bcrypt with default cost
- **JWT Tokens**: Signed with HMAC-SHA256, stored in httpOnly cookies
- **Token Expiration**: Configurable TTL for access and refresh tokens
- **HttpOnly Cookies**: Prevents XSS attacks from accessing tokens
- **Input Validation**: Comprehensive validation for all inputs
- **SQL Injection Protection**: Parameterized queries
- **CORS Configuration**: Cross-origin resource sharing support
- **Role-Based Access**: Fine-grained permission control

## Development Commands

```bash
# Run the application
go run main.go

# Build the application
go build -o bin/login-server cmd/server/main.go

# Run tests
go test ./...

# Format code
go fmt ./...

# Run with hot reload (requires air)
air

# Clean module dependencies
go mod tidy
```

## Architecture Layers

1. **Entities**: Core business models and data structures
2. **Use Cases**: Business logic and application services
3. **Interfaces**: Repository and service contracts
4. **Infrastructure**: Database, JWT, and external service implementations
5. **Delivery**: HTTP handlers, middleware, and API routing

This clean architecture ensures separation of concerns, testability, and maintainability while keeping business logic independent of external frameworks and databases.