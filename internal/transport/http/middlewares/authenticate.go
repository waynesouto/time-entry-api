package middlewares

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"github.com/waynesouto/chronos/internal/shared/httpresponse"
)

func Authenticate(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			httpresponse.Error(ctx, apperror.Unauthorized("Authorization header is required"))
			ctx.Abort()
			return
		}

		tokenString := strings.TrimSpace(authHeader)
		if strings.HasPrefix(strings.ToLower(tokenString), "bearer ") {
			tokenString = strings.TrimSpace(tokenString[7:])
		}

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			httpresponse.Error(ctx, apperror.Unauthorized("Authorization header is required"))
			ctx.Abort()
			return
		}
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			userIDStr, ok := claims["userID"].(string)
			if !ok {
				httpresponse.Error(ctx, apperror.Unauthorized("invalid token claims"))
				ctx.Abort()
				return
			}
			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				httpresponse.Error(ctx, apperror.Unauthorized("invalid token claims"))
				ctx.Abort()
				return
			}

			ctx.Set("userID", userID)
		}

		ctx.Next()
	}
}
