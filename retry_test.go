package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// テストでは待ち時間を短くして、すぐ終わるようにする。
var testBackoff = backoff{initial: 10 * time.Millisecond, max: 40 * time.Millisecond}

// 何回か失敗したあとに成功したら、そこでやめて nil を返す。
func TestRetryUntilSuccess_失敗のあと成功(t *testing.T) {
	calls := 0
	err := retryUntilSuccess(context.Background(), testBackoff, func(ctx context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("connection refused")
		}
		return nil
	})

	if err != nil {
		t.Errorf("エラー: got %v, want nil", err)
	}
	if calls != 3 {
		t.Errorf("試した回数: got %d, want 3", calls)
	}
}

// 待っているあいだに ctx がキャンセルされたら（SIGTERM）、待ち時間が残っていてもすぐに戻る。
func TestRetryUntilSuccess_待っているあいだにキャンセル(t *testing.T) {
	// 待ち時間を長くしておく。time.Sleep で待っていたら、この時間だけ戻ってこない。
	long := backoff{initial: 10 * time.Second, max: 10 * time.Second}
	ctx, cancel := context.WithCancel(context.Background())

	calls := 0
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	err := retryUntilSuccess(ctx, long, func(ctx context.Context) error {
		calls++
		return errors.New("connection refused")
	})
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("エラー: got %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Errorf("試した回数: got %d, want 1", calls)
	}
	if elapsed >= time.Second {
		t.Errorf("キャンセルされても待ち続けました: %v", elapsed)
	}
}

// 待ち時間は倍々に増えるが、上限（max）を超えない。
func TestRetryUntilSuccess_待ち時間の上限(t *testing.T) {
	var times []time.Time
	err := retryUntilSuccess(context.Background(), testBackoff, func(ctx context.Context) error {
		times = append(times, time.Now())
		if len(times) < 6 {
			return errors.New("connection refused")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("エラー: got %v, want nil", err)
	}

	// 待ち時間は 10ms → 20ms → 40ms → 40ms → 40ms（jitter で半分〜全部になる）。
	// 上限が効いていなければ 80ms、160ms と増えていく。タイマーの遅れを考えて、余裕を持たせて比べる。
	for i := 1; i < len(times); i++ {
		gap := times[i].Sub(times[i-1])
		if gap > testBackoff.max+30*time.Millisecond {
			t.Errorf("%d回目のあとの待ち時間が上限を超えています: %v", i, gap)
		}
	}
}
