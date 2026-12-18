package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/iori-sutani/todo-api/middleware"
)

var secret = []byte("test-secret")

// serveWithToken は、AuthMiddleware の後ろに 200 を返すだけのハンドラーを置いて、トークンを付けたリクエストを送る。
func serveWithToken(t *testing.T, token string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", middleware.AuthMiddleware(secret), func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r.ServeHTTP(w, req)
	return w.Code
}

// sign は、claims に method と key で署名したトークンを作る。
func sign(t *testing.T, method jwt.SigningMethod, claims jwt.MapClaims, key any) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("トークンの作成に失敗しました: %v", err)
	}
	return s
}

func TestAuthMiddleware(t *testing.T) {
	future := time.Now().Add(time.Hour).Unix()

	tests := []struct {
		name  string
		token string
		want  int
	}{
		{
			name:  "正しい鍵で署名され、期限内",
			token: sign(t, jwt.SigningMethodHS256, jwt.MapClaims{"exp": future}, secret),
			want:  http.StatusOK,
		},
		{
			name:  "トークンがない",
			token: "",
			want:  http.StatusUnauthorized,
		},
		{
			name:  "別の鍵で署名されている（偽造）",
			token: sign(t, jwt.SigningMethodHS256, jwt.MapClaims{"exp": future}, []byte("wrong-secret")),
			want:  http.StatusUnauthorized,
		},
		{
			name:  "期限切れ",
			token: sign(t, jwt.SigningMethodHS256, jwt.MapClaims{"exp": time.Now().Add(-time.Hour).Unix()}, secret),
			want:  http.StatusUnauthorized,
		},
		{
			name:  "exp がない",
			token: sign(t, jwt.SigningMethodHS256, jwt.MapClaims{"username": "x"}, secret),
			want:  http.StatusUnauthorized,
		},
		{
			name:  "HS256 以外のアルゴリズム（同じ鍵の HS512）",
			token: sign(t, jwt.SigningMethodHS512, jwt.MapClaims{"exp": future}, secret),
			want:  http.StatusUnauthorized,
		},
		{
			name:  "alg が none（署名なし）",
			token: sign(t, jwt.SigningMethodNone, jwt.MapClaims{"exp": future}, jwt.UnsafeAllowNoneSignatureType),
			want:  http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := serveWithToken(t, tt.token); got != tt.want {
				t.Errorf("ステータスコード: got %d, want %d", got, tt.want)
			}
		})
	}
}
