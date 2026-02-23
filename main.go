package main

import (
	"github.com/catechlounge/todo-api-iori-sutani/handler"
	"github.com/catechlounge/todo-api-iori-sutani/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=todo_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("データベース接続に失敗しました")
	}
	h := &handler.TodoHandler{DB: db}

	r := gin.Default()

	r.GET("/todos", h.GetTodos)
	r.POST("/todos", h.CreateTodo)
	r.PUT("/todos/:id", h.UpdateTodo)
	r.DELETE("/todos/:id", h.DeleteTodo)

	// マイグレーション（テーブルを自動作成）
	db.AutoMigrate(&models.Todo{})

	r.Run(":8080")
}
