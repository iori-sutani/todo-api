package main

import (
	"os"

	"github.com/catechlounge/todo-api-iori-sutani/handler"
	"github.com/catechlounge/todo-api-iori-sutani/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// docker compose upのとき
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// go run main.goのとき
		dsn = "host=localhost user=postgres password=postgres dbname=todo_db port=5432 sslmode=disable"
	}
	// dsnを使ってPostgreSQLに接続する。gorm.Openで接続を確立し、DBオブジェクトを取得する。
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("データベース接続に失敗しました")
	}

	// TodoHandlerのインスタンスを作成。DB接続を渡す。
	h := &handler.TodoHandler{DB: db}

	// Ginのルーターを作成。
	// Ginがc *gin.Contextを自動作成して、handlerのメソッドに渡してくれる。->handlerのメソッドが実行される。
	r := gin.Default()

	r.GET("/todos", h.GetTodos)
	r.POST("/todos", h.CreateTodo)
	r.PUT("/todos/:id", h.UpdateTodo)
	r.DELETE("/todos/:id", h.DeleteTodo)

	// マイグレーション（テーブルを自動作成）
	db.AutoMigrate(&models.Todo{})

	r.Run(":8080")
}
