package main

import (
	"context"
	"log"
	"math/rand/v2"
	"time"
)

// backoff はリトライの待ち時間の設定。
type backoff struct {
	initial time.Duration // 1回目に失敗したあとの待ち時間
	max     time.Duration // 待ち時間の上限。倍々にしていっても、これより長くはしない
}

// retryUntilSuccess は、try が成功するか ctx がキャンセルされるまで、try を繰り返す。
// 失敗するたびに待ち時間を倍にする（指数バックオフ）。
// 成功したら nil を、途中で ctx がキャンセルされたら ctx.Err() を返す。
func retryUntilSuccess(ctx context.Context, b backoff, try func(ctx context.Context) error) error {
	wait := b.initial
	for attempt := 1; ; attempt++ {
		err := try(ctx)
		if err == nil {
			return nil
		}
		// try の途中で SIGTERM が来た場合は、失敗のログを出さずにやめる。
		if ctx.Err() != nil {
			return ctx.Err()
		}

		// jitter：待ち時間を「半分〜全部」のあいだでランダムにする。
		// Pod がたくさんあるとき、全部の Pod が同じタイミングで DB に接続しに行かないようにするため。
		sleep := wait/2 + rand.N(wait/2+1)
		log.Printf("DB に接続できません（%d回目）。%v 後にもう一度試します: %v", attempt, sleep.Round(time.Millisecond), err)

		// time.Sleep だと、寝ているあいだに SIGTERM が来ても気づけない。
		// select で「時間が来た」と「ctx がキャンセルされた」の早いほうを待つ。
		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		wait = min(wait*2, b.max)
	}
}
