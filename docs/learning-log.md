# 学習ログ

`/learn` で質問に答えた記録。説明できたこと、詰まったこと、次に復習することを残す。

<!-- 新しい記録は下に足していく。形式：
## YYYY-MM-DD Step N：テーマ
- 説明できた：
- あいまいだった／間違えていた：
- 次に確認すること：
-->

## 2026-12-10 Step 1：context の伝え方（design）
- 説明できた：context がないと、クライアントが切断してもDBクエリは最後まで実行される ／ 切断はHTTPサーバーが検知する ／ `Done()` を見て止める ／ 親の context がキャンセルされると、`WithValue` で作った子もキャンセルされる
- あいまいだった／間違えていた：知らせる側は `cancel()` を呼び、`Done()` は受け取る側が見るもの、という役割の分担 ／ 中止を頼むのはドライバ（pgx）で、実際に止めるのは PostgreSQL 本体 ／ resolver の `ctx` は別のオブジェクトだが、リクエストの context から派生した子
- 次に確認すること：実装後に `/learn review` で確認する ／ 次の設計テーマは Graceful Shutdown（`http.Server.Shutdown` と処理中のリクエストの扱い）

## 2026-12-10 Step 1：context の伝え方（review）
- 説明できた：共有の `h.DB` を書き換えると、別のリクエストの ctx に上書きされる（Bの切断でAが止まり、Aの切断ではAが止まらない） ／ `UpdateTodo` で First と Save の間に切断されたら Save は実行されない ／ 1文は暗黙のトランザクションなので、途中でキャンセルされたらロールバックされる
- あいまいだった／間違えていた：共有変数を並行して読み書きするのはデータ競合で、`-race` で検出できる ／ 切断後に返す 503 は誰にも届かない
- 次に確認すること：1文ずつは安全でも、First と Save の「組み合わせ」は不可分ではない（間に別のリクエストが削除したら？→トランザクション） ／ キャンセルによるエラーと本当のDB障害を、同じ 503 で返してよいか

## 2026-12-13 Step 1：Graceful Shutdown（design）
- 説明できた：今のコードは SIGTERM ですぐ終了し、処理中のリクエストは接続エラーになる ／ 理想は「新しいリクエストは受け付けず、処理中は終わるまで待つ」 ／ 終わらないリクエストのためにタイムアウトを設ける ／ アプリのタイムアウトは K8s の grace period より短くする（SIGKILL が先に来ないように） ／ サーバーは goroutine で動かし、main はシグナルを待つ
- あいまいだった／間違えていた：grace period の名前（`terminationGracePeriodSeconds`、デフォルト30秒）は答えられなかった
- 次に確認すること：実装後に `/learn review` で確認する ／ `ErrServerClosed` をエラー扱いしない理由 ／ 終了するときに DB 接続をどの順番で閉じるか ／ SIGTERM のあと、Service から外れるまでのあいだに届くリクエストはどうなるか（Step 2 の readiness とつながる）

## 2026-12-15 Step 1：Graceful Shutdown（review）
- 説明できた：キャンセル済みの ctx から Shutdown 用の context を作ると、作った瞬間にキャンセル済みになり、Shutdown は待たずに戻る（リクエストが途中で切られる） ／ タイムアウト後に DB を閉じると、残ったリクエストはエラーになる ／ SIGTERM の直後に Shutdown すると、Service から外れる前に届いたリクエストが接続エラーになる ／ それを防ぐには数秒待ってから Shutdown を呼ぶ
- あいまいだった／間違えていた：`stop()` を呼ぶと ctx のキャンセル状態も戻ると思っていた（戻るのはシグナルを受け取る設定だけ。一度キャンセルされた context は戻らない） ／ 最初は `ctx` から作っても25秒待つと答えた ／ `<-ctx.Done()` で go func に何かを伝えていると思っていた（待っているのは main だけで、go func を止めるのは `Shutdown`）
- 次に確認すること：Step 2 で preStop の sleep と readiness を使い、「待ち時間 + Shutdown のタイムアウト < terminationGracePeriodSeconds」になるように設定する ／ `/readyz` を作ったら、シャットダウン中は 503 を返すべきか考える

## 2026-12-15 Step 1：/healthz と /readyz（design）
- 説明できた：liveness が失敗したら再起動、readiness が失敗したら Service から外す（再起動はしない） ／ liveness で DB を見ると、DB が止まっただけで全部の Pod が再起動し続ける ／ Ping にはタイムアウト付きの context を使い、時間切れなら 503 ／ シャットダウン前に待つあいだは /readyz を 503 にして外してもらう
- あいまいだった／間違えていた：probe という仕組み自体を知らなかった（K8s が定期的にエンドポイントを呼んで確かめる） ／ 「Ping が返ってこない」を、K8s が何度も聞きに行く話と取り違えた
- 次に確認すること：実装後に `/learn review` ／ Ping のタイムアウトを probe の `timeoutSeconds`（デフォルト1秒）より短くする理由 ／ 終了中の Pod は K8s が自動で転送先から外すのに、なぜ 503 も返すのか

## 2026-12-15 Step 1：/healthz と /readyz（review）
- 説明できた：シャットダウン中の印を普通の bool にすると、main が書いてリクエストの goroutine が読むのでデータ競合になる ／ probe が1秒で接続を切ると、リクエストの context がキャンセルされて Ping も止まる
- あいまいだった／間違えていた：シャットダウン中に /healthz を 503 にしたら何が起きるか。liveness と readiness の失敗時の動き（再起動か、転送先から外すか）を取り違えた。正しくは、liveness が失敗するとコンテナが強制終了され、片付けの途中で処理中のリクエストが切られる ／ Ping のタイムアウトを probe より短くする理由（呼び出す側が切ってくれることに頼らない）はヒントが必要だった
- 次に確認すること：liveness と readiness の失敗時の動きを、もう一度自分の言葉で説明する ／ sqlmock の ExpectationsWereMet は「期待したことが起きたか」しか確かめない（AIのテストの書き間違いで見つかった。テストが本当に失敗するかは、わざと壊して確かめる）

## 2026-12-15 Step 1：秘密情報を環境変数に移す（design）
- 説明できた：秘密鍵が公開されると、誰でも中身を自由に決めたトークンを作れて、サーバーは本物と見分けられない ／ JWT_SECRET がないときは起動時に止める（デフォルト値だと、設定を忘れても公開された鍵のまま動いてしまう：fail fast） ／ ローカルでは .env に書き、Git には入れず、.env.example を入れる ／ アプリは os.Getenv だけにして、.env は compose に任せる（K8s では Secret から環境変数で渡るので）
- あいまいだった／間違えていた：最初は「誰でも認証できてしまう」と大まかだった（具体的には、トークンを自分で作れる）
- 次に確認すること：実装後に `/learn review` ／ 今の /login はパスワードを確かめずに誰にでもトークンを渡している（範囲外だが、聞かれたら説明できるように） ／ Step 2 で Secret は暗号化されているのか

## 2026-12-18 Step 1：秘密情報を環境変数に移す（review）
- 説明できた：コードから消しても過去のコミットに残るので、漏れた鍵は値を変える（ローテーション） ／ 鍵を変えると古いトークンは使えなくなるが、攻撃者が作ったトークンも無効になるので望ましい ／ Pod ごとに JWT_SECRET が違うと、振り分け先によって認証が通ったり通らなかったりする ／ POSTGRES_PASSWORD は最初に DB を作るとき（データディレクトリが空のとき）だけ使われる
- あいまいだった／間違えていた：鍵を変えたときの影響を最初は「困らない」とだけ答えた（攻撃者のトークンも無効になる、という利点まで言えるとよい） ／ ボリュームの話は「マウントされているから」で止まり、初期化のときだけ使われる点は追加の質問で出てきた
- 次に確認すること：Step 2 で、全部の Pod が同じ Secret を参照するように Deployment を書く ／ Secret は暗号化されているのか

## 2026-12-18 Step 1：DB に接続できなかったときの起動処理（design）
- 説明できた：今のコードは gorm.Open が失敗すると panic して、K8s が再起動を繰り返し CrashLoopBackOff になる ／ アプリ内でリトライするなら、サーバーを先に起動して DB につながるまで /readyz を 503 にする（/healthz は DB を見ないので成功する） ／ リトライは NotifyContext の ctx の Done() で止め、間隔は指数バックオフ
- あいまいだった／間違えていた：バックオフの増え方（10秒から倍になり、上限5分。10分正常に動けばリセット）は知らなかった ／ 「DB が起動したら再起動される」と考えていた（kubelet は DB を見ず、待ち時間が終わったら試すだけなので、復帰が最大5分遅れる） ／ サーバーを起動する前にリトライすると liveness の失敗で再起動されることは、ヒントで気づいた
- 次に確認すること：実装後に `/learn review` ／ 待つときは time.Sleep ではなく select で ctx.Done() とタイマーを待つ理由 ／ DB につながる前にハンドラが呼ばれたらどうなるか ／ startupProbe との使い分け

## 2026-12-18 Step 1：DB に接続できなかったときの起動処理（review）
- 説明できた：DisableAutomaticPing がないと gorm.Open の中の Ping が失敗して終了し、リトライまでたどり着かない ／ try が失敗したあとの ctx.Err() のチェックは誤解を招くログを防ぐためで、止める役目は select の ctx.Done() ／ Readyz が shuttingDown を先に見るので、MarkDBReady が後から呼ばれてもシャットダウン中は 503 ／ DB 準備前に直接 /todos を呼ぶと、接続エラーでもテーブルがなくても 503（h.DB は nil ではないので panic しない） ／ <-dbDone は ctx のキャンセルで抜けるので止まらない
- あいまいだった／間違えていた：準備前のリクエストは、最初「つながっていない場合」だけを考えていた（マイグレーション前でテーブルがない場合は、追加の質問で答えられた）
- 次に確認すること：Step 2 の kind で、DB を後から起動して READY 0/1 → 1/1 になるのを見る ／ startupProbe との使い分け ／ 実際の PostgreSQL でつながるまでの流れと、SIGTERM でリトライが止まる動きは、まだ動かして確かめていない

## 2026-12-18 Step 2：compose から K8s リソースへの置き換え（design）
- 説明できた：Deployment は「このイメージを◯個動かし続ける」、Service は他の Pod から接続する名前とポート、Secret は .env にあった秘密の値の置き場所 ／ POSTGRES_USER・POSTGRES_DB は ConfigMap、POSTGRES_PASSWORD・JWT_SECRET は Secret（漏れたら困るかで分ける） ／ DATABASE_URL はパスワードだけ Secret に置き、K8s 側で1本にまとめてアプリには今までどおり渡す ／ 環境変数はコンテナの起動時に一度だけ入り、os.Getenv のたびに問い合わせはしない
- あいまいだった／間違えていた：最初は4つのリソースの役割が分からなかった（Service と ConfigMap を取り違えた） ／ 「見えたらまずい」の相手はアプリのユーザーではなく、クラスタを操作できる人 ／ アプリで組み立てる案を「Go と K8s の往復が無駄」と考えた（実際は往復しない） ／ Secret を変えても動いている Pod の環境変数は変わらず、作り直しが必要
- 次に確認すること：実装後に `/learn review` ／ `$(VAR)` で参照する変数は先に定義する必要があること ／ パスワードに記号が入ると接続文字列が壊れる場合があること ／ kind で作ったイメージを、レジストリを使わずにクラスタへ渡す方法（kind load）と imagePullPolicy ／ DB のデータを残すための PersistentVolumeClaim（compose の volumes に当たる） ／ Secret は暗号化されているのか

## 2026-12-20 Step 2：kind で動かして、Pod の削除とローリングアップデートを見る（実際に動かして確認）
- 説明できた：Pod を消すと ReplicaSet が DESIRED（2）と CURRENT（1）の差に気づいて新しい Pod を作る ／ ReplicaSet は template を元にできている ／ rollout restart では Deployment が新旧の ReplicaSet の DESIRED を上げ下げする ／ 全部が止まらないように1つずつ入れ替える ／ 古い ReplicaSet を残すのは、すぐ前の状態に戻すため
- あいまいだった／間違えていた：Pod がどの順番で消えていくのか（Terminating → SIGTERM → アプリの片付け → Completed）は、出力を一行ずつ読んで確認した ／ ReplicaSet を作ったのは kubectl ではなく Deployment ／ Terminating の Pod は CURRENT に数えないので、古い Pod が消えるのを待たずに新しい Pod が作られる ／ 新しい Pod が Ready（/readyz が 200）になってから古い方を減らすので、Step 1 の「マイグレーションが終わるまで 503」が効いている
- つまずいたこと（環境）：WSL では winget が使えない ／ Docker Desktop の WSL integration ／ 既定のディストリビューションが docker-desktop-data で、wsl -u root が失敗した ／ get pods -w は表を書き換えず行を足すので、止まって見えた ／ Secret の確認で、値の末尾に改行がないので cat -A の出力がプロンプトにくっついた（AIの案内の誤り）
- 次に確認すること：DB を止めて readiness が落ち、endpointslices から外れるのを見る（まだやっていない） ／ `--config` なしで kind create cluster したら localhost:8080 はどうなるか ／ Service がどう Pod を見つけるか（label selector） ／ Secret は暗号化されているのか（base64 -d で読めた） ／ db を Deployment ではなく StatefulSet にする理由

## 2026-12-20 Step 2：DB を止めて readiness の動きを見る（実際に動かして確認）
- 説明できた：DB を止めても RESTARTS は増えず 0/1 になる（/healthz は DB を見ない） ／ DB を戻すと自分で 200 に戻る
- あいまいだった／間違えていた：「503 が返る」と予想したが、実際は 503 → 000 → 200。503 を返すのはアプリで、転送先から外れる（probe 5秒 × 2回）までのあいだだけ。外れたあとはどの Pod にも届かず、誰も応答しない（000）
- 次に確認すること：全部の Pod が同じ DB に頼っていると、DB が止まると全部が同時に外れてサービス全体が接続できなくなる。readiness で共有の依存先を見るのがよいのか ／ README に「何が起きて、なぜそうなるか」を書く ／ Service がどう Pod を見つけるか（label selector） ／ Secret は暗号化されているのか

## 2026-12-21 Step 2：Service と Pod のつながり、Secret、readiness で見るもの（review）
- 説明できた：Service は selector に一致するラベルの Pod に転送する。Pod のラベルだけ変えると、Pod は Running 1/1 でも転送先が0個になり 000 になる ／ Secret は base64 なだけで暗号化ではない。種類が分かれているので、RBAC で ConfigMap は読めて Secret は読めない、という権限を作れる ／ readiness で共有の DB を見ると、DB が止まったとき全部の Pod が同時に外れて 000 になる。外れなければアプリがエラーを返せるので、呼び出し側は扱いやすい
- あいまいだった／間違えていた：Service が Pod を選ぶ手がかりを最初は port と答えた（port は「何番に」、selector は「どの Pod に」） ／ Pod は動くが届かない、とまでは最初は言えなかった ／ Secret を分ける意味は RBAC という言葉まで出なかった（etcd の Encryption at Rest、外部の Secret 管理は AI が補足）
- 次に確認すること：readiness で共有の依存先を見るかどうかのトレードオフ（起動時やローリングアップデートでは DB を見る利点がある。折衷案：一度 Ready になったら DB が止まっても外れない）を自分の言葉で説明する ／ つながらないときは endpointslices を見てラベルの食い違いを疑う ／ db を StatefulSet にする理由 ／ `--config` なしで kind create cluster したら localhost:8080 はどうなるか

## 2026-12-22 Step 2：アプリと K8s はどうつながっているか（質問して確認）
- 分かったこと：アプリは YAML を読まない。YAML を読むのは kubectl で、API サーバーに送って etcd に保存したあとは、コントローラーと kubelet がその内容どおりに Pod を作る。アプリに届くのは環境変数・HTTP（probe）・SIGTERM だけ ／ main.go の Todo API のサーバーと K8s の API サーバー（kube-apiserver）は別物。K8s の API サーバーは kind が kube-system に Static Pod として用意していて、kubelet がノードの /etc/kubernetes/manifests を読んで起動する ／ main.go と app.yaml は import でつながっているのではなく、ポート 8080、/healthz・/readyz、DATABASE_URL・JWT_SECRET などの同じ値を両方に書いて揃えている（約束）。片方だけ変えると、エラーで教えてくれないまま壊れる ／ コードはイメージになって K8s に渡る。Dockerfile はイメージの作り方で、K8s は Dockerfile を読まない ／ イメージの名前は Dockerfile ではなく `docker build -t todo-api:dev .` の -t で付ける。`.` は材料のフォルダで、ここの Dockerfile が読まれる。名前が付くのは最後のステージ（server だけが入ったイメージ） ／ docker build・kind load・app.yaml の image の3か所が同じ名前でつながっている
- あいまいだった／間違えていた：main.go のサーバーと K8s の API サーバーを同じものだと思っていた ／ Dockerfile が橋渡しだと考えた（橋はイメージで、Dockerfile はそのレシピ。動かし方の約束は Dockerfile を通らない） ／ イメージの名前が Dockerfile に書いていない理由
- 次に確認すること：kind のクラスタで `kubectl get pods -n kube-system` と `docker exec todo-control-plane ls /etc/kubernetes/manifests` を実行して、K8s 自体の部品を見る ／ Step 3 では、自分のプログラムが K8s の API サーバーに話しかける側になる（client-go / controller-runtime）

## 2026-12-22 Step 3：Controller はどうやって TodoApp に気づき、何をするか（design）
- 説明できた：kubectl は TodoApp を API サーバーに送るだけで、Deployment を作るのは自分の Controller ／ 定期的に全部取りに行く作り（ポーリング）だと、変化に気づくのが遅れ、API サーバーの負荷も大きくなる ／ 変化があったときに API サーバーから知らせてもらう ／ Controller が止まっていても、再起動したら最初に全部取ってくるので取りこぼさない ／ Reconcile は「なければ作る、違えば spec に直す、同じなら何もしない」。何度呼ばれても結果が同じ（冪等性）
- あいまいだった／間違えていた：最初は「Controller が定期的に見に行く」と答えた（正しくは、Controller の方から API サーバーにつないで接続を開いたままにし、変化を API サーバーが流してくる watch。API サーバーは Controller の住所を知らない。controller-runtime では Informer が List → Watch とキャッシュを受け持つ） ／ 「作る」だけの Reconcile だと2回目に同じ名前で失敗する、という点はヒントが必要だった
- 次に確認すること：TodoApp の spec に何を書き、status に何を返すか ／ OwnerReference とガベージコレクション ／ Deployment が手で消されたことに Controller はどう気づくか（TodoApp ではなく Deployment の変化を見る） ／ kubebuilder のプロジェクトを別リポジトリに作る

## 2026-12-23 Step 3：TodoApp の spec と status の設計（design）
- 説明できた：使う人が変えたい値（replicas、image）は spec に出し、アプリのコードと揃える値（ポート 8080、/healthz・/readyz の probe）は Controller に固定する（使う人が変えられると、エラーが出ないまま壊れる） ／ 同じ DB を使うと TodoApp どうしでデータが混ざるので、DB の接続先は TodoApp ごとに分ける ／ パスワードは値ではなく Secret の名前を spec に書く。値を書くと TodoApp を読める人全員に見え、RBAC で分けられない ／ spec は使う人、status は Controller が書く。Controller が spec を書き換えると、watch でまた Reconcile が呼ばれ続け、使う人の apply とも上書きし合う
- あいまいだった／間違えていた：status を spec に置いたときの問題を、最初は「ずれたまま放置されそう」と大まかに答えた（追加の質問で、自分を呼び続けることと上書き合いまで言えた） ／ `+kubebuilder:subresource:status` で status を `/status` からしか書けなくでき、spec が変わったときだけ metadata.generation が増える点は AI が補足
- 次に確認すること：DB を TodoApp ごとにどう用意するか（Controller が PostgreSQL も作るのか、すでにある DB を指すのか） ／ OwnerReference とガベージコレクション ／ Deployment が手で消されたことに Controller はどう気づくか ／ Git に入りがちな YAML にパスワードを書かない（spec に値を書くもう一つの問題）

## 2026-12-25 Step 3：TodoApp の型（todoapp_types.go）（review）
- 説明できた：`+kubebuilder:validation:Minimum=0` などのマーカーは `make manifests` で CRD のスキーマに書き写され、API サーバーが etcd に保存する前にはねる（Reconcile まで届かない） ／ 存在しない Secret 名を書いても apply は通り、Pod が起動できずにエラーになる（スキーマが見るのは値の形だけで、ほかのオブジェクトがあるかは見ない） ／ それを使う人に知らせるには、Controller が status の conditions に書く（type・status・reason・message）
- あいまいだった／間違えていた：Replicas を `*int32` にする理由。「0 が省略されて 1 になる」とは出たが、仕組みは分かっていなかった。`omitempty` は Go が構造体を JSON にするとき、default は API サーバーが受け取ったときに働く。kubectl の YAML は Go の構造体を通らないので 0 のまま残る。困るのは Controller の Update やテストの Create など Go のコードが送るとき（解説のあと、nil なら 1、`ptr.To(int32(0))` なら 0 と答えられた）。AI の最初の質問も「使う人が YAML に書いたとき」としていて不正確だった
- 次に確認すること：Reconcile で Deployment と Service を作る設計（OwnerReference、Deployment が手で消されたことにどう気づくか） ／ Secret が見つからないときに conditions を書く実装 ／ Secret の値を変えても動いている Pod は変わらない問題を Controller でどう扱うか ／ ネットワークが安定したら WSL で `make test` を実行し、CRD を本物の API サーバーで確かめる

## 2026-12-29 Step 3：Reconcile で Deployment を作る・直す設計と OwnerReference（design）
- 説明できた：TodoApp だけを watch していると、Deployment を消されても Reconcile が呼ばれず、そのままになる ／ ひな形を別に保存する必要はなく（TodoApp の spec と Controller のコードから組み立てられる）、足りないのは消えたことを知らせる仕組み ／ `kubectl scale` で 5 にされても、TodoApp の 2 と見比べて 2 に戻す
- あいまいだった／間違えていた：最初は「ひな形を保存しておけばよい」と考えた ／ Deployment に持ち主の TodoApp を書いておくこと（OwnerReference）はヒントのあとで答えられた ／ TodoApp を消すと下のものも全部消え、消すコードは要らないことも、ヒントのあとで答えられた（ガベージコレクターという名前は AI が補足） ／ Reconcile がいつ呼ばれるかは確認が必要だった（For と Owns の対象の変化、Controller の起動時、エラーのあとのリトライ。渡されるのは「何が起きたか」ではなく「どの TodoApp か」だけ）
- 次に確認すること：Reconcile が呼ばれるきっかけを、表を見ずに言えるか ／ OwnerReference の2つの役目（持ち主を見つける、ガベージコレクション）を自分の言葉で説明する ／ 直したあとにもう一度 Reconcile が呼ばれても、なぜ無限に続かないか ／ Reconcile の実装後に `/learn review`

## 2026-12-29 Step 3：Reconcile の実装（todoapp_controller.go / resources.go）（review）
- 説明できた：`Owns(&corev1.Service{})` を消しても Service は作られるが、手で消されたときに作り直されない ／ 2 に戻したあとにもう一度 Reconcile が呼ばれても、同じなので何もせず、無限に続かない
- あいまいだった／間違えていた：Service は Deployment をもとに作られると考えた（どちらも TodoApp から作られる兄弟） ／ Service は Pod を名前で探すと考えた（正しくは Pod の `labels`。`matchLabels` は Deployment が探す側） ／ ラベルが食い違うと Service の探す方に合うと考えた（正しくは転送先が0個になり、つながらない） ／ 名前だけで「自分のもの」と決めると他人のものを書き換えようとすることは、ヒントのあとで答えられた ／ AI の質問とコメントも不正確だった（Deployment の selector は変えられないので、PostgreSQL の例では API サーバーが更新を断る。書き換わるおそれがあるのは Service の方）
- 次に確認すること：ラベルを「貼る側」と「探す側」に分けて説明する（Step 2 でも一度間違えた） ／ kind で動かし、TodoApp を作ると Todo API が立ち上がることと、Deployment を消すと作り直されることを見る ／ `kubectl get endpointslices` で転送先を見る ／ status に readyReplicas を返す設計

## 2026-12-29 Step 3：kind で Controller を動かす（実際に動かして確認）
- 確認したこと：先に AI が動かし、そのあと手順に沿って自分でも確認した。TodoApp を1つ作ると Deployment・ReplicaSet・Pod 2つ・Service ができ、`/readyz` が 200 になる ／ Deployment を消すと別の UID で作り直される ／ `kubectl scale` で 5 にしても 2 に戻る ／ TodoApp の replicas を 3 にすると Pod が3つになる ／ TodoApp を消すと Deployment・ReplicaSet・Pod・Service が消え、Step 2 の app と db は残る
- 気づいたこと：作成直後に `services "todoapp-sample" already exists` のエラーが1回出た。Controller は手元のキャッシュを読むので、作ったばかりの Service がまだ載っていなかったと考えられる。リトライで直り、続かなかった ／ `kubectl get todoapp` の READY が空なのは、status をまだ書いていないため
- 次に確認すること：Pod のラベルを書き換えると、Pod の数と転送先がどう変わるか、TodoApp を消してもその Pod だけ残るのはなぜかを、自分の言葉で説明する（理由の答え合わせはまだ） ／ status に readyReplicas を返す設計 ／ Controller はクラスタの外で管理者の権限で動かしたので、足した RBAC の権限だけで動くかはまだ確かめていない

## 2026-12-29 Step 3：status に readyReplicas と conditions を返す設計（design）
- 説明できた：Pod のラベルを書き換えると ReplicaSet からは1個に見えるので1つ作り、全体で3個になる ／ readyReplicas は自分で Pod を数えず、Deployment の status から写す ／ Owns は Deployment のどこが変わっても（spec でも status でも）知らせる ／ READY が 0 のままだと、Ready でないことは分かるが原因は分からない
- あいまいだった／間違えていた：Pod が Ready になったあと、何がきっかけで Reconcile が呼ばれるかは最初は分からなかった。数えた結果が入る場所を spec と答えた（正しくは status。spec は「こうなってほしい」、status は「今こうなっている」） ／ 札を変えた Pod が TodoApp を消しても残る理由（管理から外れるときに OwnerReference も外される）と、conditions に理由とメッセージを書くことは AI が補足
- 次に確認すること：「Pod が Ready → Deployment の status → Owns → Reconcile → TodoApp の status」の流れを、何も見ずに説明する ／ Secret が見つからないことを具体的に書くには権限が要る。親切さと権限のどちらを取るか ／ status の実装後に `/learn review`

## 2026-12-29 Step 3：status の実装（updateStatus / setStatus）（review）
- 説明できた：Pod の変化は Deployment の status → TodoApp の status の順に写る ／ `before` を取っておかないと前と同じかを比べられず、毎回書くと API サーバーに負担がかかる（ヒントのあと） ／ `apply` がエラーを返すと、そこで return するので status は更新されない（ヒントのあと）
- あいまいだった／間違えていた：Pod が Ready でなくなってから READY の表示が変わるまでに、API サーバーと自作の Controller が何をするかは、最初は分からなかった（部品どうしは直接話さず、全員が API サーバーのデータを読み書きする） ／ Pod が Ready でないだけなら数は足りているので、作り直しの指示は出ない ／ Deployment の status と TodoApp の status の違い（書く人と、誰のための報告か） ／ 失敗したときに conditions に理由を書くことは AI が解説 ／ AI のコメントも不正確だった（中身が同じ Update は変化として扱われないので、毎回書いても無限には続かない。困るのは無駄な通信）
- 次に確認すること：Pod → Deployment → TodoApp と status が上がっていく流れを、何も見ずに説明する ／ 失敗の理由を conditions に書く直し ／ kind で READY が 0 から 2 に変わるのを見る ／ Secret の名前を間違えたときの `kubectl describe todoapp` を見る
