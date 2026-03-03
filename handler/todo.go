package handler

import (
	"errors"
	"strconv"

	"gorm.io/gorm"

	"github.com/catechlounge/todo-api-iori-sutani/models"

	"github.com/gin-gonic/gin"
)

// TodoHandlerはTodoに関するハンドラーをまとめた構造体
type TodoHandler struct {
	DB *gorm.DB
}

// Get /todos用のハンドラー
// hはレシーバーで、ポインタ型のTodoHandlerを受け取る。->h.DBと書くとTodoHandlerが持っているDB接続を使える。
// h.DBを言う形でDB接続を使いまわせるというメリットがある。
// cはGinがリクエスト/レスポンスの情報をまとめたものでルーターが渡してくれる。->c.~~~と書くことでリクエストの情報を取得したり、レスポンスを返したりできる。
func (h *TodoHandler) GetTodos(c *gin.Context) {
	var todos []models.Todo
	search := c.Query("search")
	//クエリパラメータが存在する場合の処理。
	if search != "" {
		if err := h.DB.Where("title LIKE ?", "%"+search+"%").Find(&todos).Error; err != nil {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
			return
		}
	} else {
		if err := h.DB.Find(&todos).Error; err != nil {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
			return
		}
	}
	// クエリパラメータが存在しないならすべてのTodoを返す。
	c.JSON(200, gin.H{
		"todos": todos,
	})
}

func (h *TodoHandler) GetTodoByID(c *gin.Context) {
	var todo models.Todo
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": "IDは整数である必要があります。"})
		return
	}
	if err := h.DB.First(&todo, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
		} else {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		}
		return
	}
	c.JSON(200, gin.H{
		"todo": todo,
	})
}

// Post /todos用のハンドラー
func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var newTodo models.Todo
	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": err.Error()})
		return
	}
	if err := h.DB.Create(&newTodo).Error; err != nil {
		c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		return
	}
	c.Status(204)
}

// Put /todos/:id用のハンドラー
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	var updatedTodo models.Todo
	if err := c.ShouldBindJSON(&updatedTodo); err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": err.Error()})
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": "IDは整数である必要があります"})
		return
	}
	var todo models.Todo
	if err := h.DB.First(&todo, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
		} else {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		}
		return
	}
	updatedTodo.Model.ID = uint(id)
	if err := h.DB.Save(&updatedTodo).Error; err != nil {
		c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		return
	}
	c.Status(204)
}

// Delete /todos/:id用のハンドラー
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": "IDは整数である必要があります"})
		return
	}
	var todo models.Todo
	if err := h.DB.First(&todo, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
		} else {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		}
		return
	}
	if err := h.DB.Delete(&todo).Error; err != nil {
		c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		return
	}
	c.Status(204)
}
