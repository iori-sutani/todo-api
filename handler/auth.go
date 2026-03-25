package handler

import (
	"time"

	"github.com/dgrijalva/jwt-go"
	// "github.com/catechlounge/todo-api-iori-sutani/middleware"
	"github.com/gin-gonic/gin"
)

func (h *TodoHandler) Login(c *gin.Context) {
	// ログイン処理を実装
	// 例: ユーザー認証を行い、成功した場合はトークンを生成して返す
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": "exampleUser",
		"exp":      time.Now().Add(time.Hour * 72).Unix(),
	})
	// 秘密鍵を作って"your_secret_key"で署名
	tokenString, _ := token.SignedString([]byte("your_secret_key"))
	c.JSON(200, gin.H{"token": tokenString})
}
