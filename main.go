package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	resthandler "github.com/iori-sutani/todo-api/handler"
	"github.com/iori-sutani/todo-api/middleware"
	"github.com/iori-sutani/todo-api/models"

	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
	"github.com/iori-sutani/todo-api/graph"
	"github.com/iori-sutani/todo-api/graph/generated"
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

	// K8s の probe 用。K8s はトークンを持たずに呼ぶので、認証の外に置く。
	health := &resthandler.HealthHandler{DB: db}
	r.GET("/healthz", health.Healthz)
	r.GET("/readyz", health.Readyz)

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

	// SIGINT（Ctrl+C）か SIGTERM（K8s が Pod を止めるとき）を受けたら、ctx がキャンセルされる。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// r.Run はブロックしてしまい、Shutdown を呼ぶ手段がないので、http.Server を自分で作る。
	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// サーバーは goroutine で動かし、main はシグナルを待つ。
	go func() {
		// Shutdown を呼ぶと ListenAndServe は http.ErrServerClosed を返す。これは正常な終了なので、エラーとして扱わない。
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("サーバーの起動に失敗しました: %v", err)
		}
	}()

	<-ctx.Done()
	// シグナルの受け取りを元に戻す。シャットダウン中にもう一度 Ctrl+C を押すと、すぐに終了できる。
	stop()
	log.Println("シャットダウンを開始します")

	// まず /readyz を 503 にして、Service の転送先から外してもらう。
	// 外れるのが反映されるまでのあいだは新しいリクエストも届くので、すぐには Shutdown せずに待つ。
	health.MarkShuttingDown()
	time.Sleep(5 * time.Second)

	// 待ち時間（5秒）と合わせて、K8s の terminationGracePeriodSeconds（デフォルト30秒）より短くする。
	// SIGKILL より先に終わらせるため。
	// ctx はもうキャンセル済みなので、新しい context から作る。
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// 新しい接続を受け付けなくし、処理中のリクエストが終わるのを待つ。期限が来たら待つのをやめてエラーを返す。
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("時間内に終わらなかったリクエストがあります: %v", err)
	}

	// リクエストがすべて終わってから、DB の接続を閉じる。
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.Close()
	}
	log.Println("シャットダウンしました")
}
