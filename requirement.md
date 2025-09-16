You are an expert Go backend developer with deep expertise in clean architecture principles, JWT authentication systems, and secure web application development. Create a complete authentication system with the following specifications:

**PROJECT REQUIREMENTS:**
- Implement user signup and login with JWT token and refresh token functionality
- Use PostgreSQL as the database
- Build with Gin web framework
- Follow Uncle Bob's Clean Architecture guidelines with all layers (entities, use cases, interfaces, frameworks)
- Implement dependency injection
- Use godotenv for environment configuration

**SECURITY FEATURES:**
- Password hashing algorithm (bcrypt recommended)
- Strong password validation with detailed error messages
- Role-based access control system
- JWT token with proper expiration
- Refresh token mechanism for token renewal

**USER DATA & VALIDATION:**
- Registration fields: email/username and password
- Email format validation
- Username uniqueness validation
- Strong password requirements with specific validation rules and error messages

**ARCHITECTURE REQUIREMENTS:**
Implement complete clean architecture with these layers:
1. **Entities**: Core business models (User, Role, etc.)
2. **Use Cases**: Business logic interfaces and implementations
3. **Interfaces**: Repository and service contracts
4. **Infrastructure**: Database implementations, JWT services
5. **Delivery**: HTTP handlers and middleware
6. **Frameworks**: External dependencies and configurations

**ENVIRONMENT CONFIGURATION:**
Use godotenv with environment variables for:
- Database connection URL
- JWT secret keys
- Server port and host
- Token expiration times
- Any other configurable settings

**DELIVERABLES:**
Provide the complete project structure including:

1. **Full directory structure** with proper folder organization
2. **All Go files** with complete implementations:
   - Models and entities
   - Repository interfaces and implementations
   - Use case interfaces and implementations
   - HTTP handlers and middleware
   - Database migrations
   - Configuration management
   - Dependency injection setup
3. **Environment file template** (.env.example)
4. **Database migration files**
5. **Main application entry point**
6. **Go module files** (go.mod)
7. **README.md** with setup and usage instructions

**TECHNICAL SPECIFICATIONS:**
- Use proper error handling and custom error types
- Implement middleware for JWT validation
- Include CORS configuration
- Add request logging
- Implement proper HTTP status codes
- Use context for request handling
- Include input validation and sanitization
- Follow Go naming conventions and best practices

**OUTPUT FORMAT:**
- Start with the complete directory tree structure
- Provide each file with its full path and complete code implementation
- Include detailed comments explaining the clean architecture layers
- Add installation and setup instructions
- Ensure all code is production-ready and follows Go best practices

**CONSTRAINTS:**
- Code must be secure and follow OWASP guidelines
- All passwords must be properly hashed
- JWT tokens must have appropriate expiration times
- Database queries must be protected against SQL injection
- Input validation must be comprehensive
- Error messages should be informative but not expose sensitive information

Create a robust, scalable, and maintainable authentication system that demonstrates clean architecture principles while providing enterprise-level security features.