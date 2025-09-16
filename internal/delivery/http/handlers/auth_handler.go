package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"login/internal/config"
	"login/internal/entities"
	"login/internal/interfaces"
	"login/pkg/errors"
)

type AuthHandler struct {
	authService interfaces.AuthService
	config      *config.Config
}

func NewAuthHandler(authService interfaces.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		config:      cfg,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req entities.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	authTokens, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	h.setAuthCookies(c, authTokens.AccessToken, authTokens.RefreshToken)

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"data":    authTokens.Response,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req entities.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	authTokens, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	h.setAuthCookies(c, authTokens.AccessToken, authTokens.RefreshToken)

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"data":    authTokens.Response,
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Refresh token not found",
		})
		return
	}

	req := entities.RefreshTokenRequest{
		RefreshToken: refreshToken,
	}

	authTokens, err := h.authService.RefreshToken(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	h.setAuthCookies(c, authTokens.AccessToken, authTokens.RefreshToken)

	c.JSON(http.StatusOK, gin.H{
		"message": "Token refreshed successfully",
		"data":    authTokens.Response,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	userUUID, ok := userID.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	err := h.authService.Logout(c.Request.Context(), userUUID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	h.clearAuthCookies(c)

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "User data not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile retrieved successfully",
		"data":    user,
	})
}

func (h *AuthHandler) handleError(c *gin.Context, err error) {
	if appErr, ok := err.(*errors.AppError); ok {
		c.JSON(appErr.Code, gin.H{
			"error": appErr.Message,
			"type":  appErr.Type,
		})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"error": "Internal server error",
		"type":  "INTERNAL_SERVER_ERROR",
	})
}

func (h *AuthHandler) setAuthCookies(c *gin.Context, accessToken, refreshToken string) {
	accessTokenTTL := int(h.config.JWT.AccessTokenTTL.Seconds())
	refreshTokenTTL := int(h.config.JWT.RefreshTokenTTL.Seconds())

	sameSite := http.SameSiteLaxMode
	switch h.config.Cookie.SameSite {
	case "Strict":
		sameSite = http.SameSiteStrictMode
	case "None":
		sameSite = http.SameSiteNoneMode
	}

	c.SetSameSite(sameSite)

	c.SetCookie(
		"access_token",
		accessToken,
		accessTokenTTL,
		"/",
		h.config.Cookie.Domain,
		h.config.Cookie.Secure,
		true, // httpOnly
	)

	c.SetCookie(
		"refresh_token", 
		refreshToken,
		refreshTokenTTL,
		"/",
		h.config.Cookie.Domain,
		h.config.Cookie.Secure,
		true, // httpOnly
	)
}

func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	sameSite := http.SameSiteLaxMode
	switch h.config.Cookie.SameSite {
	case "Strict":
		sameSite = http.SameSiteStrictMode
	case "None":
		sameSite = http.SameSiteNoneMode
	}

	c.SetSameSite(sameSite)

	c.SetCookie(
		"access_token",
		"",
		-1,
		"/",
		h.config.Cookie.Domain,
		h.config.Cookie.Secure,
		true,
	)

	c.SetCookie(
		"refresh_token",
		"",
		-1,
		"/",
		h.config.Cookie.Domain,
		h.config.Cookie.Secure,
		true,
	)
}