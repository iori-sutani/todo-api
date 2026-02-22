package main

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Todo struct {
	Id        int       `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

var todos = []Todo{
	{Id: 0, Title: "wash dishes", CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
	{Id: 1, Title: "reading book", CreatedAt: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)},
}

func main() {
	r := gin.Default()
	r.GET("/todos", func(c *gin.Context) {
		// gin.Hはmap[string]anyと一緒。レスポンスのJSONを作成するのに使う。
		search := c.Query("search")
		//クエリパラメータが存在する場合の処理。
		if search != "" {
			var filteredTodos []Todo
			for _, todo := range todos {
				// strings.Containsは第一引数の文字列に第二引数の文字列が含まれているのかを判定する。
				if strings.Contains(todo.Title, search) {
					filteredTodos = append(filteredTodos, todo)
				}
			}
			c.JSON(200, gin.H{
				"todos": filteredTodos,
			})
			return
		}
		// クエリパラメータが存在しないならすべてのTodoを返す。
		c.JSON(200, gin.H{
			"todos": todos,
		})
	})

	r.POST("/todos", func(c *gin.Context) {
		var newTodo Todo
		if err := c.BindJSON(&newTodo); err != nil {
			c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": err.Error()})
			return
		}
		newTodo.Id = len(todos)
		newTodo.CreatedAt = time.Now()
		newTodo.UpdatedAt = time.Now()
		todos = append(todos, newTodo)
		c.Status(204)
	})

	r.PUT("/todos/:id", func(c *gin.Context) {
		var updatedTodo Todo
		if err := c.BindJSON(&updatedTodo); err != nil {
			c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": err.Error()})
			return
		}
		id, _ := strconv.Atoi(c.Param("id"))
		for i, todo := range todos {
			if todo.Id == id {
				updatedTodo.Id = id
				updatedTodo.CreatedAt = todo.CreatedAt
				updatedTodo.UpdatedAt = time.Now()
				todos[i] = updatedTodo
				c.Status(204)
				return
			}
		}
		c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
	})

	r.DELETE("/todos/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		for i, todo := range todos {
			if todo.Id == id {
				todos = append(todos[:i], todos[i+1:]...)
				c.Status(204)
				return
			}
		}
		c.JSON(404, gin.H{"指定されたTodoが見つかりませんでした": "IDが存在しません"})
	})

	r.Run() // 0.0.0.0:8080 でサーバーを立てます。
}
