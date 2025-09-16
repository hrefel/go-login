package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"login/internal/interfaces"
)

type AuthMiddleware struct {
	authService interfaces.AuthService
	userRepo    interfaces.UserRepository
}

func NewAuthMiddleware(authService interfaces.AuthService, userRepo interfaces.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
		userRepo:    userRepo,
	}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("access_token")
		if err != nil || token == "" {
			// Fallback to Authorization header for backward compatibility
			authHeader := c.GetHeader("Authorization")
			token = m.extractToken(authHeader)
			if token == "" {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Authorization token required",
					"type":  "MISSING_TOKEN",
				})
				c.Abort()
				return
			}
		}

		userID, err := m.authService.ValidateToken(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
				"type":  "INVALID_TOKEN",
			})
			c.Abort()
			return
		}

		user, err := m.userRepo.GetByID(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not found",
				"type":  "USER_NOT_FOUND",
			})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Set("user", user)
		c.Set("user_role", user.Role)
		c.Next()
	}
}

func (m *AuthMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User role not found",
				"type":  "MISSING_ROLE",
			})
			c.Abort()
			return
		}

		roleStr := string(userRole.(string))
		for _, role := range roles {
			if roleStr == role {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error": "Insufficient permissions",
			"type":  "INSUFFICIENT_PERMISSIONS",
		})
		c.Abort()
	}
}

func (m *AuthMiddleware) extractToken(authHeader string) string {
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}

	return parts[1]
}