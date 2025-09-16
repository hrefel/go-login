# API Documentation - Login Authentication Service

Base URL: `http://localhost:8080`

## Table of Contents
- [Authentication](#authentication)
- [Public Endpoints](#public-endpoints)
- [Protected Endpoints](#protected-endpoints)
- [Admin Endpoints](#admin-endpoints)
- [Error Responses](#error-responses)

---

## Authentication

This API uses JWT tokens stored in httpOnly cookies. After successful login/registration, tokens are automatically set as cookies and included in subsequent requests.

**Cookie Names:**
- `access_token` - JWT access token (expires in 15 minutes)
- `refresh_token` - Refresh token (expires in 7 days)

---

## Public Endpoints

### 1. Health Check

**GET** `/health`

Check if the service is running.

#### Response
```json
{
  "status": "healthy",
  "service": "authentication-service"
}
```

---

### 2. User Registration

**POST** `/api/v1/auth/register`

Register a new user account.

#### Request Body
```json
{
  "username": "john_doe",
  "email": "john.doe@example.com",
  "password": "SecurePass123!"
}
```

#### Success Response (201 Created)
```json
{
  "message": "User registered successfully",
  "data": {
    "user": {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "username": "john_doe",
      "email": "john.doe@example.com",
      "role": "user",
      "created_at": "2025-01-15T10:30:00Z",
      "updated_at": "2025-01-15T10:30:00Z"
    },
    "expires_in": 900
  }
}
```

#### Validation Errors (400 Bad Request)
```jsonf
{
  "error": "Validation error for field 'password': Password must contain at least one uppercase letter",
  "type": "VALIDATION_ERROR"
}
```

#### User Already Exists (409 Conflict)
```json
{
  "error": "User already exists",
  "type": "USER_ALREADY_EXISTS"
}
```

---

### 3. User Login

**POST** `/api/v1/auth/login`

Authenticate user and receive tokens via httpOnly cookies.

#### Request Body
```json
{
  "username": "john_doe",
  "password": "SecurePass123!"
}
```

#### Success Response (200 OK)
```json
{
  "message": "Login successful",
  "data": {
    "user": {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "username": "john_doe",
      "email": "john.doe@example.com",
      "role": "user",
      "created_at": "2025-01-15T10:30:00Z",
      "updated_at": "2025-01-15T10:30:00Z"
    },
    "expires_in": 900
  }
}
```

#### Invalid Credentials (401 Unauthorized)
```json
{
  "error": "Invalid username or password",
  "type": "INVALID_CREDENTIALS"
}
```

---

### 4. Refresh Token

**POST** `/api/v1/auth/refresh`

Refresh access token using the refresh token from cookies.

#### Request Body
No body required - refresh token is read from httpOnly cookie.

#### Success Response (200 OK)
```json
{
  "message": "Token refreshed successfully",
  "data": {
    "user": {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "username": "john_doe",
      "email": "john.doe@example.com",
      "role": "user",
      "created_at": "2025-01-15T10:30:00Z",
      "updated_at": "2025-01-15T10:30:00Z"
    },
    "expires_in": 900
  }
}
```

#### Invalid Refresh Token (401 Unauthorized)
```json
{
  "error": "Invalid or expired token",
  "type": "INVALID_TOKEN"
}
```

---

## Protected Endpoints

*Requires authentication via httpOnly cookies or Authorization header*

### 5. User Logout

**POST** `/api/v1/auth/logout`

Logout user and clear authentication cookies.

#### Request Body
No body required.

#### Success Response (200 OK)
```json
{
  "message": "Logout successful"
}
```

#### Unauthorized (401 Unauthorized)
```json
{
  "error": "User not authenticated",
  "type": "MISSING_TOKEN"
}
```

---

### 6. Get User Profile

**GET** `/api/v1/auth/profile`

Get current user's profile information.

#### Request Body
No body required.

#### Success Response (200 OK)
```json
{
  "message": "Profile retrieved successfully",
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "username": "john_doe",
    "email": "john.doe@example.com",
    "role": "user",
    "created_at": "2025-01-15T10:30:00Z",
    "updated_at": "2025-01-15T10:30:00Z"
  }
}
```

---

### 7. Protected User Endpoint

**GET** `/api/v1/protected/user`

Example protected endpoint for regular users.

#### Success Response (200 OK)
```json
{
  "message": "This is a protected user endpoint"
}
```

---

## Admin Endpoints

*Requires authentication and admin role*

### 8. Admin Dashboard

**GET** `/api/v1/protected/admin/dashboard`

Admin-only endpoint example.

#### Success Response (200 OK)
```json
{
  "message": "This is an admin-only endpoint"
}
```

#### Insufficient Permissions (403 Forbidden)
```json
{
  "error": "Insufficient permissions",
  "type": "INSUFFICIENT_PERMISSIONS"
}
```

---

## Error Responses

### Common HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request (validation errors) |
| 401 | Unauthorized (invalid/missing token) |
| 403 | Forbidden (insufficient permissions) |
| 409 | Conflict (resource already exists) |
| 500 | Internal Server Error |

### Error Response Format
```json
{
  "error": "Error message description",
  "type": "ERROR_TYPE_CONSTANT"
}
```

### Common Error Types
- `VALIDATION_ERROR` - Input validation failed
- `USER_ALREADY_EXISTS` - Username/email already taken
- `EMAIL_ALREADY_EXISTS` - Email address already registered
- `INVALID_CREDENTIALS` - Wrong username/password
- `INVALID_TOKEN` - Invalid or expired token
- `TOKEN_EXPIRED` - Token has expired
- `MISSING_TOKEN` - No authentication token provided
- `USER_NOT_FOUND` - User does not exist
- `INSUFFICIENT_PERMISSIONS` - User lacks required role
- `INTERNAL_SERVER_ERROR` - Server-side error
- `BAD_REQUEST` - Malformed request

---

## Password Requirements

Passwords must meet the following criteria:
- Minimum 8 characters, maximum 128 characters
- At least one uppercase letter (A-Z)
- At least one lowercase letter (a-z)
- At least one number (0-9)
- At least one special character (!@#$%^&*(),.?":{}|<>)

---

## Cookie Details

### Access Token Cookie
- **Name:** `access_token`
- **HttpOnly:** `true`
- **Secure:** Configurable via `COOKIE_SECURE` env var
- **SameSite:** Configurable via `COOKIE_SAME_SITE` env var
- **Expiry:** 15 minutes (configurable)

### Refresh Token Cookie
- **Name:** `refresh_token`
- **HttpOnly:** `true`
- **Secure:** Configurable via `COOKIE_SECURE` env var
- **SameSite:** Configurable via `COOKIE_SAME_SITE` env var
- **Expiry:** 7 days (configurable)

---

## Authentication Flow

1. **Register/Login** → Receive tokens via httpOnly cookies
2. **Access Protected Routes** → Cookies automatically sent with requests
3. **Token Expires** → Use refresh endpoint to get new tokens
4. **Logout** → Cookies are cleared

---

## Development Notes

- Tokens are automatically included in requests when using browsers
- For API testing tools (Postman, curl), you need to manually include cookies
- Fallback to Authorization header is supported: `Authorization: Bearer <token>`
- CORS is enabled for cross-origin requests