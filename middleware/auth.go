package middleware

import (
	"strings"

	"github.com/golang-jwt/jwt/v5"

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
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
			// 署名を確かめるための秘密鍵を返す
			return secret, nil
		},
			// 署名アルゴリズムは HS256 だけを受け付ける。
			// トークンのヘッダーの alg は送る側が自由に書けるので、確かめないと "none"（署名なし）などを
			// 指定した偽のトークンを通してしまうおそれがある。v5 ではオプションで指定できる。
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			// exp（有効期限）がないトークンは受け付けない。v5 のデフォルトでは、exp がなければ期限なしとして通してしまう。
			jwt.WithExpirationRequired(),
		)
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		// トークンの検証に成功した場合は、次のハンドラーに進む
		c.Next()
	}
}
