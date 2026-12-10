package handler

import (
	"errors"
	"strconv"

	"gorm.io/gorm"

	"github.com/iori-sutani/todo-api/models"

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
	// c.Requestは、Ginが受け取った元のHTTPリクエスト（*http.Request）。
	// .Context()で、このリクエスト専用のcontextを取り出す。クライアントが切断するとキャンセルされる。
	ctx := c.Request.Context()
	// WithContextは、ctxを持たせた新しい*gorm.DBを返す。共有のh.DB自体は書き換えない。
	// 以降このdbで投げたクエリは、ctxがキャンセルされると中止される。
	db := h.DB.WithContext(ctx)

	var todos []models.Todo
	search := c.Query("search")
	//クエリパラメータが存在する場合の処理。
	if search != "" {
		if err := db.Where("title LIKE ?", "%"+search+"%").Find(&todos).Error; err != nil {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
			return
		}
	} else {
		if err := db.Find(&todos).Error; err != nil {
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
	ctx := c.Request.Context()
	db := h.DB.WithContext(ctx)

	var todo models.Todo
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": "IDは整数である必要があります。"})
		return
	}
	if err := db.First(&todo, id).Error; err != nil {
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
	ctx := c.Request.Context()
	db := h.DB.WithContext(ctx)

	var newTodo models.Todo
	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": err.Error()})
		return
	}
	if err := db.Create(&newTodo).Error; err != nil {
		c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		return
	}
	c.Status(204)
}

// Put /todos/:id用のハンドラー
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	ctx := c.Request.Context()
	db := h.DB.WithContext(ctx)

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
	if err := db.First(&todo, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
		} else {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		}
		return
	}
	updatedTodo.Model.ID = uint(id)
	if err := db.Save(&updatedTodo).Error; err != nil {
		c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		return
	}
	c.Status(204)
}

// Delete /todos/:id用のハンドラー
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	ctx := c.Request.Context()
	db := h.DB.WithContext(ctx)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"不正なリクエスト": "IDは整数である必要があります"})
		return
	}
	var todo models.Todo
	if err := db.First(&todo, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
		} else {
			c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		}
		return
	}
	if err := db.Delete(&todo).Error; err != nil {
		c.JSON(503, gin.H{"サーバーエラーが発生しました": err.Error()})
		return
	}
	c.Status(204)
}
