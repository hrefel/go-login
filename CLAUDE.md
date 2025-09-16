# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go authentication system project designed to implement JWT-based user authentication with clean architecture principles. The project is currently in its initial stage with a basic Go module setup.

## Development Commands

### Basic Go Commands
- `go run main.go` - Run the application
- `go build` - Build the application binary
- `go mod tidy` - Clean up module dependencies
- `go test ./...` - Run all tests
- `go fmt ./...` - Format all Go code

### Project Setup
- Go version: 1.23.1
- Module name: `login`

## Architecture Design

Based on the requirements document, this project follows Uncle Bob's Clean Architecture with these layers:

1. **Entities** - Core business models (User, Role, etc.)
2. **Use Cases** - Business logic interfaces and implementations  
3. **Interfaces** - Repository and service contracts
4. **Infrastructure** - Database implementations, JWT services
5. **Delivery** - HTTP handlers and middleware
6. **Frameworks** - External dependencies and configurations

## Planned Technology Stack

- **Web Framework**: Gin
- **Database**: PostgreSQL
- **Authentication**: JWT tokens with refresh token mechanism
- **Password Hashing**: bcrypt
- **Configuration**: godotenv
- **Architecture**: Clean Architecture with dependency injection

## Security Requirements

- Password hashing with bcrypt
- Strong password validation
- Role-based access control
- JWT token expiration management
- Refresh token mechanism
- Input validation and sanitization
- SQL injection protection
- CORS configuration

## Environment Configuration

The project will use godotenv for environment variables including:
- Database connection URL
- JWT secret keys
- Server port and host
- Token expiration times