package handler

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// readyz で DB に Ping するときのタイムアウト。
// K8s の probe のタイムアウト（timeoutSeconds、デフォルト1秒）より短くして、probe より先に 503 を返す。
const pingTimeout = 500 * time.Millisecond

// HealthHandler は K8s の probe 用のハンドラーをまとめた構造体。
type HealthHandler struct {
	DB *gorm.DB
	// シャットダウン中かどうか。main の goroutine が書き、リクエストの goroutine が読むので、
	// データ競合にならないように atomic.Bool を使う。
	shuttingDown atomic.Bool
	// 起動してから DB に接続し、マイグレーションが終わったかどうか。
	// 接続を試す goroutine が書き、リクエストの goroutine が読むので、こちらも atomic.Bool。
	dbReady atomic.Bool
}

// MarkDBReady は、DB の準備ができたことを記録する。これより前は /readyz が 503 を返す。
func (h *HealthHandler) MarkDBReady() {
	h.dbReady.Store(true)
}

// MarkShuttingDown は、シャットダウンが始まったことを記録する。これ以降 /readyz は 503 を返す。
func (h *HealthHandler) MarkShuttingDown() {
	h.shuttingDown.Store(true)
}

// GET /healthz（liveness probe 用）
// プロセスが応答できるかだけを見る。DB などの外部のものは調べない。
// 調べてしまうと、DB が止まっただけで全部の Pod が再起動し続ける。
func (h *HealthHandler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// GET /readyz（readiness probe 用）
// 今リクエストを受け付けられるかを見る。失敗すると、K8s はこの Pod を Service の転送先から外す（再起動はしない）。
func (h *HealthHandler) Readyz(c *gin.Context) {
	// シャットダウン中は、DB が元気でも受け付けない。
	if h.shuttingDown.Load() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "shutting down"})
		return
	}

	// 起動直後で、まだ DB に接続できていない（またはマイグレーションが終わっていない）。
	// Ping が通っても、テーブルがまだないかもしれないので受け付けない。
	if !h.dbReady.Load() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "starting"})
		return
	}

	// gorm の DB から、Go 標準の *sql.DB を取り出す。PingContext はこちらにある。
	sqlDB, err := h.DB.DB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db unavailable"})
		return
	}

	// リクエストの context をもとにするので、probe が諦めて切断したら Ping も止まる。
	// さらにタイムアウトを付けて、DB が応答しないときに待ち続けないようにする。
	ctx, cancel := context.WithTimeout(c.Request.Context(), pingTimeout)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
