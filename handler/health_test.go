package handler_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/iori-sutani/todo-api/handler"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupPingMockDB は、Ping も確かめられる偽の DB を返す。
// sqlmock は、MonitorPingsOption(true) を付けないと Ping を常に成功させる。
func setupPingMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock の作成に失敗しました: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })

	// gorm は接続するときに自動で Ping する。テストで数えたい Ping とまざらないように止める。
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatalf("GORM の接続に失敗しました: %v", err)
	}
	return gormDB, mock
}

// serveHealth は、1つのエンドポイントにリクエストを送ってレスポンスを返す。
func serveHealth(h *handler.HealthHandler, path string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/healthz", h.Healthz)
	r.GET("/readyz", h.Readyz)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	r.ServeHTTP(w, req)
	return w
}

// /healthz は DB を見ないので、DB がなくても 200 を返す。
func TestHealthz_DBに関係なく200(t *testing.T) {
	// DB を渡さない。もし Healthz が DB に触れたら、空の DB を使おうとして panic し、テストが失敗する。
	// （sqlmock の ExpectationsWereMet は「期待したことが起きたか」しか確かめないので、
	//   「Ping していないこと」の確認には使えない。）
	h := &handler.HealthHandler{}

	w := serveHealth(h, "/healthz")

	if w.Code != http.StatusOK {
		t.Errorf("ステータスコード: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestReadyz(t *testing.T) {
	db, mock := setupPingMockDB(t)
	h := &handler.HealthHandler{DB: db}
	h.MarkDBReady()
	mock.ExpectPing()

	w := serveHealth(h, "/readyz")

	if w.Code != http.StatusOK {
		t.Errorf("ステータスコード: got %d, want %d", w.Code, http.StatusOK)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Ping が呼ばれていません: %v", err)
	}
}

func TestReadyz_Pingエラー(t *testing.T) {
	db, mock := setupPingMockDB(t)
	h := &handler.HealthHandler{DB: db}
	h.MarkDBReady()
	mock.ExpectPing().WillReturnError(errors.New("connection refused"))

	w := serveHealth(h, "/readyz")

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("ステータスコード: got %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}

// DB が応答しないときは、待ち続けずにタイムアウトで 503 を返す。
func TestReadyz_Pingタイムアウト(t *testing.T) {
	db, mock := setupPingMockDB(t)
	h := &handler.HealthHandler{DB: db}
	h.MarkDBReady()
	// タイムアウト（500ミリ秒）より長く、応答を遅らせる。
	mock.ExpectPing().WillDelayFor(3 * time.Second)

	start := time.Now()
	w := serveHealth(h, "/readyz")
	elapsed := time.Since(start)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("ステータスコード: got %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
	if elapsed >= 2*time.Second {
		t.Errorf("タイムアウトせずに待ち続けました: %v", elapsed)
	}
}

// シャットダウン中は、DB を見る前に 503 を返す。
func TestReadyz_シャットダウン中(t *testing.T) {
	// DB を渡さない。シャットダウン中の確認より先に DB に触れると panic するので、順番も確かめられる。
	h := &handler.HealthHandler{}
	h.MarkShuttingDown()

	w := serveHealth(h, "/readyz")

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("ステータスコード: got %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}

// 起動直後で DB の準備ができる前は、DB を見ずに 503 を返す。
func TestReadyz_DB準備前(t *testing.T) {
	// DB を渡さない。準備前の確認より先に DB に触れると panic するので、順番も確かめられる。
	h := &handler.HealthHandler{}

	w := serveHealth(h, "/readyz")

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("ステータスコード: got %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}
