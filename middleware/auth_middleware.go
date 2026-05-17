package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"eventmanager-backend/config"
	"eventmanager-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Protect() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString := strings.Split(authHeader, " ")[1]
			secret := os.Getenv("JWT_SECRET")

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method")
				}
				return []byte(secret), nil
			})

			if err == nil && token.Valid {
				claims := token.Claims.(jwt.MapClaims)
				userIDStr := claims["id"].(string)

				objID, err := primitive.ObjectIDFromHex(userIDStr)
				if err != nil {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized, invalid user ID"})
					return
				}

				var user models.User
				err = config.GetCollection("users").FindOne(context.TODO(), bson.M{"_id": objID}).Decode(&user)
				if err != nil {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized, user not found"})
					return
				}

				c.Set("user", user)
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized, no valid token"})
	}
}
