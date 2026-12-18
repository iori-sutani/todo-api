package middleware

import (
	"fmt"
	"strings"

	"github.com/dgrijalva/jwt-go"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware は、トークンの署名を secret で確かめるミドルウェアを返す。
// secret は Login で署名したものと同じ鍵を渡す。
func AuthMiddleware(secret []byte) gin.HandlerFunc {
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
			return secret, nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		// トークンの検証に成功した場合は、次のハンドラーに進む
		c.Next()
	}
}
