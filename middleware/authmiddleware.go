package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"task-mangement/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientToken := c.Request.Header.Get("Authorization")
		bearerToken := strings.Split(clientToken, " ")
		if len(bearerToken) == 2 {
			clientToken = bearerToken[1]
		}
		if clientToken == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Token is missing")})
			c.Abort()
			return
		}

		claims, err := utils.ValidateToken(clientToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		userID, err := primitive.ObjectIDFromHex(claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
			c.Abort()
			return
		}

		isAdmin := claims.UserType == "ADMIN"

		c.Set("userID", userID)
		c.Set("email", claims.Email)
		c.Set("isAdmin", isAdmin)
		c.Set("userName", claims.UserName)
		c.Set("userType", claims.UserType)
		c.Next()
	}
}
