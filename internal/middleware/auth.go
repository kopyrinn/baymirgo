package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/Olzzhas/baimir-go/pkg/auth"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// AuthMiddleware creates authentication middleware
func AuthMiddleware(jwtManager *auth.JWTManager, logger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		tokenString := ""

		switch {
		case authHeader != "":
			var err error
			tokenString, err = auth.ExtractTokenFromHeader(authHeader)
			if err != nil {
				logger.Warnf("Invalid authorization header: %v", err)
				c.JSON(http.StatusUnauthorized, gin.H{
					"error":   "unauthorized",
					"message": "Invalid authorization header format",
				})
				c.Abort()
				return
			}
		case isWebSocketUpgrade(c):
			tokenString = strings.TrimSpace(c.Query("token"))
			if tokenString == "" {
				tokenString = strings.TrimSpace(c.Query("access_token"))
			}
			if tokenString == "" {
				logger.Warn("Missing websocket token")
				c.JSON(http.StatusUnauthorized, gin.H{
					"error":   "unauthorized",
					"message": "Authorization header or websocket token is required",
				})
				c.Abort()
				return
			}
		default:
			logger.Warn("Missing authorization header")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "Authorization header is required",
			})
			c.Abort()
			return
		}

		// Validate token
		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			logger.Warnf("Invalid token: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Check if it's an access token
		if claims.TokenType != auth.AccessToken {
			logger.Warn("Invalid token type for authentication")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "Invalid token type",
			})
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Set("claims", claims)

		logger.Debugf("User authenticated: ID=%d, Email=%s, Role=%s", 
			claims.UserID, claims.Email, claims.Role)

		c.Next()
	}
}

func isWebSocketUpgrade(c *gin.Context) bool {
	return strings.EqualFold(strings.TrimSpace(c.GetHeader("Upgrade")), "websocket")
}

// RequireRole creates role-based authorization middleware
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "User role not found in context",
			})
			c.Abort()
			return
		}

		userRoleStr, ok := userRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "internal_error",
				"message": "Invalid user role type",
			})
			c.Abort()
			return
		}

		// Check if user has required role
		for _, role := range roles {
			if userRoleStr == role {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "Insufficient permissions",
		})
		c.Abort()
	}
}

// RequireOwnershipOrRole checks if user owns resource or has required role
func RequireOwnershipOrRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "User ID not found in context",
			})
			c.Abort()
			return
		}

		userRole, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "User role not found in context",
			})
			c.Abort()
			return
		}

		userIDInt64, ok := userID.(int64)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "internal_error",
				"message": "Invalid user ID type",
			})
			c.Abort()
			return
		}

		userRoleStr, ok := userRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "internal_error",
				"message": "Invalid user role type",
			})
			c.Abort()
			return
		}

		// Check if user has required role
		for _, role := range roles {
			if userRoleStr == role {
				c.Next()
				return
			}
		}

		// Check ownership - resource ID should be in URL parameter
		resourceUserID := c.Param("user_id")
		if resourceUserID == "" {
			resourceUserID = c.Param("id") // fallback to generic id
		}

		if resourceUserID != "" {
			// Convert to int64 for comparison
			if resourceUserID == strconv.FormatInt(userIDInt64, 10) ||
				resourceUserID == "me" { // special case for current user
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "Access denied: insufficient permissions or not resource owner",
		})
		c.Abort()
	}
}

// OptionalAuth middleware that doesn't require authentication but sets user context if token is present
func OptionalAuth(jwtManager *auth.JWTManager, logger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// No token provided, continue without authentication
			c.Next()
			return
		}

		// Extract and validate token if present
		tokenString, err := auth.ExtractTokenFromHeader(authHeader)
		if err != nil {
			// Invalid header format, continue without authentication
			logger.Debugf("Invalid authorization header in optional auth: %v", err)
			c.Next()
			return
		}

		claims, err := jwtManager.ValidateToken(tokenString)
		if err != nil {
			// Invalid token, continue without authentication
			logger.Debugf("Invalid token in optional auth: %v", err)
			c.Next()
			return
		}

		// Valid token, set user context
		if claims.TokenType == auth.AccessToken {
			c.Set("user_id", claims.UserID)
			c.Set("user_email", claims.Email)
			c.Set("user_role", claims.Role)
			c.Set("claims", claims)
		}

		c.Next()
	}
}

// GetCurrentUserID helper function to get current user ID from context
func GetCurrentUserID(c *gin.Context) (int64, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	userIDInt64, ok := userID.(int64)
	return userIDInt64, ok
}

// GetCurrentUserRole helper function to get current user role from context
func GetCurrentUserRole(c *gin.Context) (string, bool) {
	userRole, exists := c.Get("user_role")
	if !exists {
		return "", false
	}

	userRoleStr, ok := userRole.(string)
	return userRoleStr, ok
}

// IsAdmin checks if current user is admin
func IsAdmin(c *gin.Context) bool {
	role, exists := GetCurrentUserRole(c)
	return exists && role == "admin"
}

// IsEngineer checks if current user is engineer
func IsEngineer(c *gin.Context) bool {
	role, exists := GetCurrentUserRole(c)
	return exists && role == "engineer"
}

// IsCustomer checks if current user is customer
func IsCustomer(c *gin.Context) bool {
	role, exists := GetCurrentUserRole(c)
	return exists && role == "customer"
}
