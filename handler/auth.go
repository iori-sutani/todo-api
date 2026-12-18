package handler

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gin-gonic/gin"
)

// AuthHandler はログインに関するハンドラーをまとめた構造体。
// ログインは Todo とは関係がないので、TodoHandler とは分ける。
type AuthHandler struct {
	// JWT の署名に使う秘密鍵。main が環境変数 JWT_SECRET から読んで渡す。
	JWTSecret []byte
}

func (h *AuthHandler) Login(c *gin.Context) {
	// ログイン処理を実装
	// 例: ユーザー認証を行い、成功した場合はトークンを生成して返す
	// （今はパスワードを確かめずに、誰にでもトークンを渡している）
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": "exampleUser",
		"exp":      time.Now().Add(time.Hour * 72).Unix(),
	})
	// 秘密鍵で署名する。署名があるので、鍵を知らない人はトークンを作ったり書き換えたりできない。
	tokenString, err := token.SignedString(h.JWTSecret)
	if err != nil {
		c.JSON(500, gin.H{"error": "トークンの作成に失敗しました"})
		return
	}
	c.JSON(200, gin.H{"token": tokenString})
}
