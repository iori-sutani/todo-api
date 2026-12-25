# ロードマップ：Todo API → Kubernetes → Custom Controller

## 目的

サイバーエージェント「インフラエンジニア向け Kubernetes Custom Controller / Scheduler インターンシップ2027」に向けた準備。

- エントリー締切：**2027/1/17（日）23:59**（書類選考のみ。早く出すと合否連絡が早まる可能性あり）
- 開催：2027/3/6（土）〜3/7（日）
- 当日のController課題：Go + controller-runtime で Redis as a Service 向けの Custom Controller を作る
- 当日のPCは基本Mac（Windowsは応相談）→ Windowsで参加するなら事前に問い合わせる

## 進め方

- 実装はAIが書く。自分は設計を説明し、書かれたコードを読んで理解する（[課題提出時](assignment.md)の「AIの出力を一行ずつ理解する」方針と同じ）
- 流れ：`/learn design` で設計を言葉にする → AIが実装して解説する → `/learn review` で理解を確認する
- 各ステップの前後で `/learn` を使い、設計を説明できるか、理解できているかをAIに質問してもらう
- 分かったことや詰まったことは [learning-log.md](learning-log.md) に残す
- 目安：1と2が終わった時点で応募する。3は応募後も続ける

---

## Step 1：Todo API の改修（45分×2〜3回）

- [x] handler と GraphQL resolver で context を伝える（`db.WithContext(c.Request.Context())`）
- [x] Graceful Shutdown（SIGTERM / SIGINT を受けたら `http.Server.Shutdown`）
- [x] `/healthz`（プロセスが生きているか）と `/readyz`（DBに Ping して、だめなら 503）を追加
- [x] JWT の秘密鍵と DB のパスワードを環境変数に移す（今は `"your_secret_key"` がハードコードされている）
- [x] （ついでに）`dgrijalva/jwt-go` から `golang-jwt/jwt/v5` へ移行
- [x] （検討）DB に接続できなかったときの起動処理：リトライするか、CrashLoop に任せるか

**説明できるようになりたいこと**：context のキャンセルが DB クエリまでどう伝わるか ／ Shutdown 中に処理中のリクエストはどうなるか ／ liveness と readiness の違い

## Step 2：kind で K8s に載せる

- [x] kind でクラスタを作る
- [x] Todo API と PostgreSQL を Deployment / Service で動かす（`k8s/` ディレクトリ）
- [x] 設定は ConfigMap、秘密情報は Secret で渡す
- [x] liveness / readiness probe に Step 1 で作ったエンドポイントを使う
- [x] 確認：Pod を消すと自動で戻る ／ DB を止めると readiness が落ちて Service から外れる
- [x] README に手順と「何が起きて、なぜそうなるか」を書く

**説明できるようになりたいこと**：Deployment / ReplicaSet / Pod の関係 ／ Service がどう Pod を見つけるか（label selector） ／ Secret は暗号化されているのか

## Step 3：Custom Controller 入門（別リポジトリ）

- [x] kubebuilder でプロジェクトを作る（別リポジトリにする。README から相互にリンク）
- [x] `TodoApp` CRD を作る。spec に replicas や DB の接続先を書く
- [ ] Reconcile で Deployment / Service を作る・更新する（OwnerReference を付ける）
- [ ] `status` に readyReplicas などを返す
- [ ] 確認：CR を作ると Todo API が立ち上がる ／ Deployment を手で消すと作り直される

**説明できるようになりたいこと**：Reconciliation Loop（宣言的API、何度実行しても結果が同じになる冪等性） ／ Reconcile が呼ばれるきっかけ ／ OwnerReference とガベージコレクション ／ status と spec の分け方

## ストーリー（ポートフォリオで伝えたいこと）

1でアプリを K8s で動かせる形に直した → 2で手動で K8s に載せた → 3でその手作業を Controller で自動化した
