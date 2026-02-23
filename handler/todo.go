package handler

import (
	"strconv"

	"gorm.io/gorm"

	"github.com/catechlounge/todo-api-iori-sutani/models"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	DB *gorm.DB
}

// Get /todos用のハンドラー
func (h *TodoHandler) GetTodos(c *gin.Context) {
	var todos []models.Todo
	search := c.Query("search")
	//クエリパラメータが存在する場合の処理。
	if search != "" {
		h.DB.Where("title LIKE ?", "%"+search+"%").Find(&todos)
	} else {
		h.DB.Find(&todos)
	}
	// クエリパラメータが存在しないならすべてのTodoを返す。
	c.JSON(200, gin.H{
		"todos": todos,
	})
}

// Post /todos用のハンドラー
func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var newTodo models.Todo
	if err := c.BindJSON(&newTodo); err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": err.Error()})
		return
	}
	h.DB.Create(&newTodo)
	c.Status(204)
}

// Put /todos/:id用のハンドラー
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	var updatedTodo models.Todo
	if err := c.BindJSON(&updatedTodo); err != nil {
		c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": err.Error()})
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))
	var todo models.Todo
	if err := h.DB.First(&todo, id).Error; err != nil {
		c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
		return
	}
	updatedTodo.Model.ID = uint(id)
	h.DB.Save(&updatedTodo)
	c.Status(204)
}

// Delete /todos/:id用のハンドラー
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var todo models.Todo
	if err := h.DB.First(&todo, id).Error; err != nil {
		c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
		return
	}
	h.DB.Delete(&todo)
	c.Status(204)
}
