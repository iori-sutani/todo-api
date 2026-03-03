package handler_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/catechlounge/todo-api-iori-sutani/handler"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupMockDB は偽の DB（sqlmock）を GORM に接続して返す。
// これが DI の核心：テストは「どんな DB でも受け取れる」ハンドラーに偽の DB を渡す。
func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	// t.Helper()を呼ぶと、この関数がテストのヘルパーであることを示す。エラーが発生したときに、呼び出し元の行番号が表示されるようになる。->デバッグがしやすい。
	t.Helper()

	// sqlDBは偽のDB接続。->実際にはPostgreSQLは起動しない。
	// mockは偽DBを操作するコントローラー。->どんなクエリが来るか、どんな結果を返すかを設定できる。
	// errはsqlmockの作成に失敗した場合のエラー。
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock の作成に失敗しました: %v", err)
	}
	// テスト終了後に偽の DB 接続をクローズする。メモリーリークを防ぐため。
	t.Cleanup(func() { sqlDB.Close() })

	// 通常はDSNを渡してDBに接続するが、テストではsqlmockの接続をGORMに渡す。
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("GORM の接続に失敗しました: %v", err)
	}

	return gormDB, mock
}

// TestGetTodos は GET /todos の正常系テスト。
// PostgreSQL を起動せずに、モックが返すデータをハンドラーが正しく処理するか確認する。
func TestGetTodos(t *testing.T) {
	db, mock := setupMockDB(t)

	// DI のポイント：本物の DB の代わりに偽の DB を注入
	// main.go では gorm.Open(...) の結果を渡しているが、
	// テストでは sqlmock の結果を渡す。ハンドラーのコードは一切変えない。
	h := &handler.TodoHandler{DB: db}

	// モック DB が返すデータを設定（実際の PostgreSQL は不要）

	// 偽のテーブルの列名を定義。
	rows := sqlmock.NewRows([]string{"id", "title", "created_at", "updated_at", "deleted_at"}).
		// 行データを追加。
		AddRow(1, "買い物をする", time.Now(), time.Now(), nil).
		AddRow(2, "洗濯をする", time.Now(), time.Now(), nil)
	// 受け取るSQLのパターンを設定。
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnRows(rows)

	// HTTP リクエストをシミュレート
	// Ginのテストモードを有効にする。->ログを抑制。
	gin.SetMode(gin.TestMode)
	// HTTPレスポンスを記録するためのRecorderを作成。
	w := httptest.NewRecorder()
	// Ginのテストコンテキストを作成。->ハンドラーに渡す。
	c, _ := gin.CreateTestContext(w)
	// HTTPリクエストを作成。->GET /todos
	c.Request, _ = http.NewRequest("GET", "/todos", nil)

	h.GetTodos(c)

	if w.Code != 200 {
		t.Errorf("期待したステータスコード: 200, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestGetTodos_DBエラー は GET /todos でDBエラーが発生したときの異常系テスト。
func TestGetTodos_DBエラー(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// DB がエラーを返すように設定する（WillReturnRows の代わりに WillReturnError）
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnError(errors.New("DB接続エラー"))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/todos", nil)

	h.GetTodos(c)

	// DB エラーのとき handler は 503 を返す
	if w.Code != 503 {
		t.Errorf("期待したステータスコード: 503, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestGetTodos_search は GET /todos?search=キーワード の正常系テスト。
// search クエリパラメータがある場合の分岐（LIKE 検索）を確認する。
func TestGetTodos_search(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	rows := sqlmock.NewRows([]string{"id", "title", "created_at", "updated_at", "deleted_at"}).
		AddRow(1, "買い物をする", time.Now(), time.Now(), nil)
	// search ありのとき WHERE title LIKE が付く
	mock.ExpectQuery(`SELECT \* FROM "todos" WHERE title LIKE`).WillReturnRows(rows)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/todos?search=買い物", nil)

	h.GetTodos(c)

	if w.Code != 200 {
		t.Errorf("期待したステータスコード: 200, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestGetTodos_search_DBエラー は GET /todos?search=キーワード でDBエラーが発生したときの異常系テスト。
func TestGetTodos_search_DBエラー(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// DB がエラーを返すように設定する（WillReturnRows の代わりに WillReturnError）
	mock.ExpectQuery(`SELECT \* FROM "todos" WHERE title LIKE`).WillReturnError(errors.New("DB接続エラー"))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/todos?search=買い物", nil)

	h.GetTodos(c)

	// DB エラーのとき handler は 503 を返す
	if w.Code != 503 {
		t.Errorf("期待したステータスコード: 503, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

func TestGetTodoByID(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	rows := sqlmock.NewRows([]string{"id", "title", "created_at", "updated_at", "deleted_at"}).
		AddRow(1, "買い物をする", time.Now(), time.Now(), nil)
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnRows(rows)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/todos/1", nil)
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.GetTodoByID(c)

	if w.Code != 200 {
		t.Errorf("期待したステータスコード: 200, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

func TestGetTodoByID_存在しないID(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// DB が「レコードが見つからない」エラーを返すように設定する
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnError(gorm.ErrRecordNotFound)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/todos/1", nil)
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.GetTodoByID(c)

	// レコードが見つからないとき handler は 404 を返す
	if w.Code != 404 {
		t.Errorf("期待したステータスコード: 404, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestGetTodoByID_DBエラー は GET /todos/:id でDBエラーが発生したときの異常系テスト。
func TestGetTodoByID_DBエラー(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// DB がエラーを返すように設定する（WillReturnRows の代わりに WillReturnError）
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnError(errors.New("DB接続エラー"))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/todos/1", nil)
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.GetTodoByID(c)

	// DB エラーのとき handler は 503 を返す
	if w.Code != 503 {
		t.Errorf("期待したステータスコード: 503, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestCreateTodo は POST /todos の正常系テスト。
func TestCreateTodo(t *testing.T) {
	db, mock := setupMockDB(t)

	// DI のポイント：偽の DB を注入
	h := &handler.TodoHandler{DB: db}

	// GORM の INSERT はトランザクション（BEGIN/COMMIT）で囲まれる
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "todos"`).
		// created_at, updated_at, deleted_at は gorm.Model のフィールドで、GORM が自動で値を入れるため、sqlmock.AnyArg() でどんな値でも受け取るようにする。
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), "買い物をする").
		// postgresのRETURNING"id"に対応して、発行されたidを返す。
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := strings.NewReader(`{"title":"買い物をする"}`)
	c.Request, _ = http.NewRequest("POST", "/todos", body)
	c.Request.Header.Set("Content-Type", "application/json")

	h.CreateTodo(c)

	// c.Status(204) は body を書かないため w.Code には反映されない。
	// Gin の内部ステータスを c.Writer.Status() で確認する。
	if c.Writer.Status() != 204 {
		t.Errorf("期待したステータスコード: 204, 実際: %d\nレスポンス: %s", c.Writer.Status(), w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestCreateTodo_無効なJSON は POST /todos に不正な JSON を送ったときの異常系テスト。
func TestCreateTodo_無効なJSON(t *testing.T) {
	db, _ := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// 不正な JSON を送る → c.BindJSON が失敗するため DB に到達しない
	// そのため mock への期待値設定は不要

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := strings.NewReader(`invalid json`)
	c.Request, _ = http.NewRequest("POST", "/todos", body)
	// Content-Type を application/json に設定する。これがないと Gin が JSON として処理しないため、c.BindJSON が失敗しない。
	c.Request.Header.Set("Content-Type", "application/json")

	h.CreateTodo(c)

	// BindJSON の失敗時 handler は 400 を返す
	if w.Code != 400 {
		t.Errorf("期待したステータスコード: 400, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
}

// TestCreateTodo_DBエラー は POST /todos で INSERT に失敗したときの異常系テスト。
func TestCreateTodo_DBエラー(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// INSERT が失敗 → GORM はロールバックする
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "todos"`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), "買い物をする").
		WillReturnError(errors.New("DB接続エラー"))
	mock.ExpectRollback()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := strings.NewReader(`{"title":"買い物をする"}`)
	c.Request, _ = http.NewRequest("POST", "/todos", body)
	c.Request.Header.Set("Content-Type", "application/json")

	h.CreateTodo(c)

	if w.Code != 503 {
		t.Errorf("期待したステータスコード: 503, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestUpdateTodo は PUT /todos/:id の正常系テスト。
func TestUpdateTodo(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// UpdateTodo は内部で2つの DB 操作をする：
	// 1. First: 対象レコードを SELECT で確認
	// 2. Save: UPDATE で更新
	rows := sqlmock.NewRows([]string{"id", "title", "created_at", "updated_at", "deleted_at"}).
		AddRow(1, "買い物をする", time.Now(), time.Now(), nil)
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnRows(rows)

	mock.ExpectBegin()
	// Save は全フィールドを UPDATE するため WithArgs は省略して柔軟に受け付ける
	mock.ExpectExec(`UPDATE "todos"`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := strings.NewReader(`{"title":"新しいタイトル"}`)
	c.Request, _ = http.NewRequest("PUT", "/todos/1", body)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.UpdateTodo(c)

	if c.Writer.Status() != 204 {
		t.Errorf("期待したステータスコード: 204, 実際: %d\nレスポンス: %s", c.Writer.Status(), w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestUpdateTodo_無効なJSON は PUT /todos/:id に不正な JSON を送ったときの異常系テスト。
func TestUpdateTodo_無効なJSON(t *testing.T) {
	db, _ := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := strings.NewReader(`invalid json`)
	c.Request, _ = http.NewRequest("PUT", "/todos/1", body)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.UpdateTodo(c)

	// handler/todo.go:57 では c.JSON(404,...) と書かれているが、
	// Gin の c.BindJSON は失敗時に内部で AbortWithError(400,...) を先に呼ぶため
	// 実際に返るステータスコードは 400 になる。
	if w.Code != 400 {
		t.Errorf("期待したステータスコード: 400, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
}

// TestUpdateTodo_存在しないID は PUT /todos/:id に存在しない ID を指定したときの異常系テスト。
func TestUpdateTodo_存在しないID(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnError(gorm.ErrRecordNotFound)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := strings.NewReader(`{"title":"新しいタイトル"}`)
	c.Request, _ = http.NewRequest("PUT", "/todos/999", body)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	h.UpdateTodo(c)

	if w.Code != 404 {
		t.Errorf("期待したステータスコード: 404, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestUpdateTodo_DBエラー は PUT /todos/:id で UPDATE に失敗したときの異常系テスト。
func TestUpdateTodo_DBエラー(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	rows := sqlmock.NewRows([]string{"id", "title", "created_at", "updated_at", "deleted_at"}).
		AddRow(1, "買い物をする", time.Now(), time.Now(), nil)
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnRows(rows)
	mock.ExpectBegin()
	// Save は全フィールドを UPDATE するため WithArgs は省略して柔軟に受け付ける
	mock.ExpectExec(`UPDATE "todos"`).
		WillReturnError(errors.New("DB更新エラー"))
	mock.ExpectRollback()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := strings.NewReader(`{"title":"新しいタイトル"}`)
	c.Request, _ = http.NewRequest("PUT", "/todos/1", body)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.UpdateTodo(c)

	if w.Code != 503 {
		t.Errorf("期待したステータスコード: 503, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestDeleteTodo は DELETE /todos/:id の正常系テスト。
func TestDeleteTodo(t *testing.T) {
	db, mock := setupMockDB(t)

	// DI のポイント：偽の DB を注入
	h := &handler.TodoHandler{DB: db}

	// DeleteTodo は内部で2つの DB 操作をする：
	// 1. First: 対象レコードを SELECT で確認
	// 2. Delete: soft delete の UPDATE を実行
	rows := sqlmock.NewRows([]string{"id", "title", "created_at", "updated_at", "deleted_at"}).
		AddRow(1, "買い物をする", time.Now(), time.Now(), nil)
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnRows(rows)

	mock.ExpectBegin()
	// GORM の soft delete は UPDATE "todos" SET "deleted_at"=$1 WHERE id=$2 の 2引数
	mock.ExpectExec(`UPDATE "todos" SET "deleted_at"`).
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("DELETE", "/todos/1", nil)
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.DeleteTodo(c)

	if c.Writer.Status() != 204 {
		t.Errorf("期待したステータスコード: 204, 実際: %d\nレスポンス: %s", c.Writer.Status(), w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestDeleteTodo_存在しないID は DELETE /todos/:id に存在しない ID を指定したときの異常系テスト。
func TestDeleteTodo_存在しないID(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	// First が「レコードが見つからない」エラーを返すように設定する
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnError(gorm.ErrRecordNotFound)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("DELETE", "/todos/999", nil)
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	h.DeleteTodo(c)

	// レコードが見つからないとき handler は 404 を返す
	if w.Code != 404 {
		t.Errorf("期待したステータスコード: 404, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}

// TestDeleteTodo_DBエラー は DELETE /todos/:id で UPDATE に失敗したときの異常系テスト。
func TestDeleteTodo_DBエラー(t *testing.T) {
	db, mock := setupMockDB(t)
	h := &handler.TodoHandler{DB: db}

	rows := sqlmock.NewRows([]string{"id", "title", "created_at", "updated_at", "deleted_at"}).
		AddRow(1, "買い物をする", time.Now(), time.Now(), nil)
	mock.ExpectQuery(`SELECT \* FROM "todos"`).WillReturnRows(rows)
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "todos" SET "deleted_at"`).
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnError(errors.New("DB更新エラー"))
	mock.ExpectRollback()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("DELETE", "/todos/1", nil)
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.DeleteTodo(c)

	if w.Code != 503 {
		t.Errorf("期待したステータスコード: 503, 実際: %d\nレスポンス: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock の期待が満たされませんでした: %v", err)
	}
}
