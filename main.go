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

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 設定は環境変数から読む。値がどこから来たか（compose が .env から渡すのか、K8s の Secret か）は気にしない。
	// 必須の値がなければ、ここで止める（fail fast）。
	// デフォルト値を用意すると、設定し忘れても気づかずに動いてしまうので、あえて用意しない。
	dsn := mustGetenv("DATABASE_URL")
	jwtSecret := []byte(mustGetenv("JWT_SECRET"))

	// DB オブジェクトだけを作り、ここでは接続しない（DisableAutomaticPing）。
	// K8s には起動の順番がないので、アプリが DB より先に起動することがある。
	// ここで接続して失敗したら終了する、という作りにすると CrashLoopBackOff になり、
	// DB が戻ってからも、再起動の待ち時間（最大5分）が終わるまで復帰できない。
	// 接続はサーバーを起動したあとに、バックグラウンドでリトライする（下の waitForDB）。
	// DSN の書き方が間違っているときは、待っても直らないので、ここでエラーになって止まる（fail fast）。
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		log.Fatalf("DB の設定が正しくありません: %v", err)
	}

	// TodoHandlerのインスタンスを作成。DB接続を渡す。
	h := &resthandler.TodoHandler{DB: db}

	// Ginのルーターを作成。
	// Ginがc *gin.Contextを自動作成して、handlerのメソッドに渡してくれる。->handlerのメソッドが実行される。
	r := gin.Default()

	// ログイン（トークンの発行）と、トークンの確認（AuthMiddleware）には同じ鍵を渡す。
	auth := &resthandler.AuthHandler{JWTSecret: jwtSecret}
	r.POST("/login", auth.Login)

	// K8s の probe 用。K8s はトークンを持たずに呼ぶので、認証の外に置く。
	health := &resthandler.HealthHandler{DB: db}
	r.GET("/healthz", health.Healthz)
	r.GET("/readyz", health.Readyz)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtSecret))
	{
		protected.GET("/todos", h.GetTodos)
		protected.GET("/todos/:id", h.GetTodoByID)
		protected.POST("/todos", h.CreateTodo)
		protected.PUT("/todos/:id", h.UpdateTodo)
		protected.DELETE("/todos/:id", h.DeleteTodo)
	}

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

	// サーバーを起動してから、DB への接続を試す。
	// 先にサーバーが動いているので、待っているあいだも /healthz は 200 を返し、liveness probe で再起動されない。
	// /readyz は準備ができるまで 503 なので、Service からリクエストは届かない。
	dbDone := make(chan struct{})
	go func() {
		defer close(dbDone)
		waitForDB(ctx, db, health)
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

	// DB への接続を試す goroutine も、ctx のキャンセルで止まる。止まったのを確かめてから DB を閉じる。
	<-dbDone

	// リクエストがすべて終わってから、DB の接続を閉じる。
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.Close()
	}
	log.Println("シャットダウンしました")
}

// waitForDB は、DB に接続できてマイグレーションが終わるまでリトライし、終わったら /readyz を 200 にする。
// ctx がキャンセルされたら（SIGTERM）、途中でもやめる。
func waitForDB(ctx context.Context, db *gorm.DB, health *resthandler.HealthHandler) {
	err := retryUntilSuccess(ctx, backoff{initial: time.Second, max: 30 * time.Second}, func(ctx context.Context) error {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		// DB が応答しないときに1回の試行で止まり続けないよう、タイムアウトを付ける。
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(pingCtx); err != nil {
			return err
		}
		// マイグレーション（テーブルを自動作成）。テーブルができる前に Ready にすると、
		// 届いたリクエストがエラーになるので、これが終わってから Ready にする。
		return db.WithContext(ctx).AutoMigrate(&models.Todo{})
	})
	if err != nil {
		log.Println("DB への接続を待つのをやめました（シャットダウンが始まったため）")
		return
	}
	log.Println("DB に接続しました")
	health.MarkDBReady()
}

// mustGetenv は環境変数を読み、設定されていなければエラーを出して終了する。
// 値そのものはログに出さない（秘密の値がログに残らないように）。
func mustGetenv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("環境変数 %s が設定されていません（.env.example を参照）", key)
	}
	return v
}
