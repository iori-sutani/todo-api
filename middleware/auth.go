package middleware

import (
	"fmt"
	"strings"

	"github.com/dgrijalva/jwt-go"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// トークンを検証するロジックをここに実装
		// 例: Authorizationヘッダーからトークンを取得して検証する
		authHeader := c.GetHeader("Authorization")
		// Bearerを除去
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// 署名アルゴリズムの確認(HS256を想定)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			// ここで秘密鍵を返す
			return []byte("your_secret_key"), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		// トークンの検証に成功した場合は、次のハンドラーに進む
		c.Next()
	}
}
