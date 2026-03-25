package main

import (
	"os"

	resthandler "github.com/catechlounge/todo-api-iori-sutani/handler"
	"github.com/catechlounge/todo-api-iori-sutani/middleware"
	"github.com/catechlounge/todo-api-iori-sutani/models"

	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/catechlounge/todo-api-iori-sutani/graph"
	"github.com/catechlounge/todo-api-iori-sutani/graph/generated"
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
	h := &resthandler.TodoHandler{DB: db}

	// Ginのルーターを作成。
	// Ginがc *gin.Contextを自動作成して、handlerのメソッドに渡してくれる。->handlerのメソッドが実行される。
	r := gin.Default()

	r.POST("/login", h.Login)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/todos", h.GetTodos)
		protected.GET("/todos/:id", h.GetTodoByID)
		protected.POST("/todos", h.CreateTodo)
		protected.PUT("/todos/:id", h.UpdateTodo)
		protected.DELETE("/todos/:id", h.DeleteTodo)
	}

	// GraphQL エンドポイントを追加
	// srvはGo標準のHTTPインターフェースを実装したオブジェクト。リクエストのボディを解析し、queryかmutationを判断->対応するリゾルバを呼び出す。
	srv := gqlhandler.NewDefaultServer(
		// スキーマの定義とリゾルバの実装を結び付ける。configでresolversにResolver構造体を渡す。Resolver構造体はDB接続を持っているので、リゾルバの実装でDB操作ができるようになる。
		generated.NewExecutableSchema(generated.Config{
			Resolvers: &graph.Resolver{DB: db},
		}),
	)

	// srvはginを知らないので、gin.WrapHで変換してginが扱える形にする。
	// postは最も汎用的なメソッド。->ボディにクエリを入れてなんでも処理するgraphqlの設計に最も合っている。
	r.POST("/graphql", gin.WrapH(srv))
	// playground.HandlerはGraphQL用のUIを返す。GraphQLのクエリを入力して実行できる。引数はタイトルとGraphQLエンドポイントのURL。
	// 本番環境ではセキュリティの観点から公開しないことが多い。
	r.GET("/playground", gin.WrapH(playground.Handler("GraphQL Playground", "/graphql")))

	// マイグレーション（テーブルを自動作成）
	db.AutoMigrate(&models.Todo{})

	r.Run(":8080")
}
