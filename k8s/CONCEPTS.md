# Kubernetes の基本概念

このリポジトリで使ったものを中心に、K8s の考え方をまとめます。手順は [README.md](README.md) にあります。

## 0. 一番大事な考え方：「あるべき姿」を書いて、K8s が合わせる

docker compose は「このコンテナを起動して」という**命令**です。起動したあとにコンテナが落ちても、compose はそれを直しに来ません（`restart:` を書いた場合を除く）。

K8s では「app の Pod が 2つ動いている状態にしておいて」という**あるべき姿（desired state）**を YAML に書きます。K8s はずっと今の状態（current state）を見ていて、ずれていたら合わせます。

```mermaid
flowchart LR
    YAML["YAML（あるべき姿）<br/>Deployment<br/>replicas: 2"] -- "kubectl apply" --> DEP

    subgraph API["API サーバー（etcd に保存されたデータ）"]
        DEP["Deployment<br/>replicas: 2"]
        RS["ReplicaSet<br/>replicas: 2"]
        POD["今の状態<br/>Pod が 1つ"]
    end

    DEP -- "見る" --> DC["Deployment<br/>コントローラー"]
    DC -- "なければ作る" --> RS
    RS -- "見る" --> RC["ReplicaSet<br/>コントローラー"]
    POD -- "見る" --> RC
    RC -- "ずれている → 1つ作る" --> POD
```

- **Deployment と ReplicaSet はデータ**（あるべき姿）、**コントローラーはそれを見て動くプログラム**
- コントローラーは Pod のデータを API サーバーに作るところまで。実際にコンテナを起動するのは、ノードの kubelet（1章）

この「見る → 比べる → 合わせる」をずっと繰り返す仕組みを **Reconcile ループ** と呼びます。Pod を消しても戻ってくるのはこの仕組みのおかげです。Step 3 で作る Custom Controller は、このループを自分で書くものです。

| | docker compose | Kubernetes |
|---|---|---|
| 書くもの | 起動のしかた | あるべき姿 |
| 落ちたとき | そのまま（`restart:` があれば再起動） | コントローラーが数を戻す |
| 起動の順番 | `depends_on` で決められる | 決められない。アプリ側で待つ |
| 動かす場所 | 1台の PC | 複数のノード（kind では 1つ） |

## 1. クラスタとノード

```mermaid
flowchart TB
    subgraph CLUSTER["クラスタ"]
        subgraph CP["コントロールプレーン（頭脳）"]
            APISV["kube-apiserver<br/>全部の窓口"]
            ETCD[("etcd<br/>あるべき姿を保存")]
            SCHED["kube-scheduler<br/>Pod をどのノードに置くか決める"]
            CM["kube-controller-manager<br/>Deployment などのコントローラー"]
        end
        subgraph W["ノード（手足）"]
            KUBELET["kubelet<br/>Pod を起動する・probe を送る"]
            PROXY["kube-proxy<br/>Service の転送ルールを作る"]
            PODS["Pod たち"]
        end
    end
    KUBECTL["kubectl（あなた）"] --> APISV
    APISV <--> ETCD
    SCHED --> APISV
    CM --> APISV
    KUBELET --> APISV
    KUBELET --> PODS
```

- **クラスタ**：K8s 全体。コントロールプレーンとノードの集まり
- **ノード**：Pod が実際に動くマシン。本番では VM や物理サーバー、**kind では Docker のコンテナ 1つ**
- **kubectl**：API サーバーに話しかけるコマンド。どのコンポーネントも、直接ではなく API サーバーを通してやりとりする
- kind の `control-plane` ノードは、コントロールプレーンとノードの役を 1つで兼ねている

## 2. kind：PC の中に作る練習用クラスタ

kind は **K**ubernetes **in** **D**ocker の略で、自分の PC の Docker の上に K8s クラスタを作るツールです。本物の K8s ではノードは VM や物理サーバーですが、kind では **Docker のコンテナをノードの代わりに**使います。

```mermaid
flowchart TB
    subgraph PC["自分の PC"]
        IMG["PC の Docker にあるイメージ<br/>todo-api:dev"]
        subgraph DOCKER["Docker Desktop"]
            subgraph NODE["コンテナ: todo-control-plane（= kind のノード）"]
                CPX["コントロールプレーン<br/>API サーバー・etcd など"]
                KL["kubelet"]
                NIMG["ノードの中のイメージ置き場"]
                PODS["Pod たち<br/>app × 2、db × 1"]
            end
        end
        CURL["curl localhost:8080"]
    end

    IMG -- "kind load docker-image" --> NIMG
    CURL -- "extraPortMappings<br/>8080 → 30080" --> PODS
```

`docker ps` を実行すると `todo-control-plane` というコンテナが見えます。これがクラスタ本体で、`kind delete cluster` でこのコンテナを消すと、中の Pod も DB のデータも一緒に消えます。

**ノードが PC とは別のコンテナ**なので、次の2つの手当てが要ります。

| 困ること | 対処 | 場所 |
|---|---|---|
| PC でビルドしたイメージが、ノードの中からは見えない | `kind load docker-image` でノードにコピーする | [README](README.md) の手順2 |
| PC の `localhost` から、ノードの中のポートに届かない | `extraPortMappings` で PC の 8080 番をノードの 30080 番につなぐ | [kind/cluster.yaml](kind/cluster.yaml) |

**kind がやること・やらないこと**

| kind がやる | kubectl がやる |
|---|---|
| クラスタを作る・消す（`kind create cluster` / `kind delete cluster`） | クラスタの中のリソースを作る・見る・変える（`apply`、`get`、`logs` など） |
| イメージをノードに入れる（`kind load`） | |

`kind create cluster` は、kubectl の接続先（`~/.kube/config`）も自動でこのクラスタに切り替えます。今どのクラスタを向いているかは `kubectl config current-context` で確かめられます（`kind-todo` と出る）。

**なぜ kind を使うのか**

- 無料で、PC 1台で動く（クラウドの EKS や GKE はお金がかかる）
- 数十秒で作れて、壊しても消して作り直せる
- 中身は本物の K8s なので、YAML や kubectl の使い方は本番でもそのまま使える。K8s 自体の開発でもテストに使われている

似たツールには、minikube（同じく PC にクラスタを作る）と Docker Desktop 組み込みの Kubernetes（設定画面でオンにするだけ）があります。

## 3. Pod：動かす単位

- K8s が動かす一番小さい単位。中に 1つ以上のコンテナが入る（このリポジトリでは 1つずつ）
- Pod ごとに IP が付くが、**作り直すと IP も変わる**。だから直接つながずに Service を使う
- Pod は「使い捨て」。壊れたら直すのではなく、新しく作り直す。データを残したいときは Volume（後述）に置く
- 自分で Pod の YAML を直接書くことはほとんどなく、Deployment に作らせる

## 4. Deployment と ReplicaSet：Pod を何個動かすか

```mermaid
flowchart LR
    D["Deployment<br/>どのイメージで何個<br/>更新のしかた"] --> RS["ReplicaSet<br/>Pod を N 個に保つ"] --> P["Pod × N"]
```

- **ReplicaSet**：「この template の Pod を N 個」を守る係。足りなければ作り、多すぎれば消す
- **Deployment**：ReplicaSet を管理する。イメージなどを変えると、新しい ReplicaSet を作って少しずつ入れ替える（ローリングアップデート）
- `strategy`：
  - `RollingUpdate`（デフォルト）：新しい Pod を作ってから古い Pod を消す。止まらずに更新できる
  - `Recreate`：古い Pod を全部消してから新しい Pod を作る。db はデータを同時に開かないようにこちらを使っている
- `kubectl rollout restart deployment/app`：template を少し書き換えたことにして、Pod を全部作り直させる

## 5. ラベルとセレクター：リソース同士のつなぎ方

K8s のリソースは、**名前ではなくラベル（key=value の札）**で相手を探します。

```yaml
# Deployment の template で、Pod に札を付ける
labels:
  app: todo-api
# Service は、その札が付いた Pod を探す
selector:
  app: todo-api
```

- Pod に付いている札が `selector` と一致すれば、Service の転送先や Deployment の管理対象になる
- コマンドでも使える：`kubectl get pods -l app=todo-api`
- 一致しないと「Service はあるのにどこにも届かない」状態になる。つながらないときはまずラベルを疑う

## 6. Service：変わらない窓口

Pod の IP は変わるので、名前とポートが変わらない窓口として Service を置きます。

```mermaid
flowchart LR
    C["呼ぶ側<br/>db:5432"] --> S["Service: db"]
    S -- "selector に一致して<br/>Ready な Pod" --> P1["Pod（IP は変わる）"]
```

- クラスタの中では、**Service の名前がそのままホスト名**になる（DNS）。app が `host=db` でつながれるのはこのため
- 転送先の一覧は **EndpointSlice** に入る。readiness が落ちた Pod はここから外れる
- 種類（`type`）：

| type | 届く範囲 | このリポジトリ |
|---|---|---|
| ClusterIP（デフォルト） | クラスタの中だけ | db |
| NodePort | ノードのポート（30000〜32767）から外にも | app（30080） |
| LoadBalancer | クラウドのロードバランサーから | 使っていない |

- `port`：Service が受けるポート、`targetPort`：Pod のコンテナのポート、`nodePort`：ノードのポート

## 7. ConfigMap と Secret：設定をイメージの外に出す

- 同じイメージを、設定だけ変えて別の環境で動かせるようにする
- **ConfigMap**：見られてもよい設定
- **Secret**：パスワードや鍵。ただし**中身は base64 にしただけで、暗号化ではない**。`kubectl get secret -o yaml` で読める人には読める。だから Git に入れない
- Pod から使う方法は2つ：環境変数（このリポジトリ）か、ファイルとしてマウント
- 環境変数は**コンテナを起動するときに一度だけ**入る。値を変えたら Pod の作り直しが必要

## 8. Volume・PVC・PV：データを残す

コンテナの中に書いたファイルは、Pod が消えると一緒に消えます。残したいデータは Volume に置きます。

```mermaid
flowchart LR
    POD["Pod: db<br/>volumeMounts"] --> PVC["PersistentVolumeClaim<br/>「1Gi ほしい」という申し込み"]
    PVC -- "結びつく" --> PV["PersistentVolume<br/>実際の置き場所"]
    SC["StorageClass<br/>（kind では local-path）"] -- "申し込みに合わせて自動で作る" --> PV
```

- **PVC**：アプリ側が書く「こういう置き場所がほしい」という申し込み
- **PV**：実際のディスク。StorageClass があれば、PVC に合わせて自動で作られる
- アプリは「どこのディスクか」を知らなくてよい。クラウドでも kind でも同じ YAML で動く
- `ReadWriteOnce`：1つのノードからだけ読み書きできる

## 9. Probe：K8s がアプリの調子を知る方法

kubelet が定期的にアプリに問い合わせます。

| probe | 失敗したら | このリポジトリ |
|---|---|---|
| livenessProbe | コンテナを**再起動**する | `/healthz`（プロセスが生きているか。DB は見ない） |
| readinessProbe | Service の転送先から**外す**（再起動はしない） | `/readyz`（リクエストを受けられるか。DB を見る） |
| startupProbe | 起動が終わるまで他の probe を止める | 使っていない |

使い分けのコツ：**「再起動すれば直るか？」**で考える。DB が止まったときは app を再起動しても直らないので、liveness ではなく readiness で外すだけにする。

## 10. Pod が止まるときの流れ

```mermaid
sequenceDiagram
    participant K as K8s
    participant App as コンテナ
    K->>App: SIGTERM
    Note over K: 同時に、Service の転送先から外し始める
    Note over App: 後片付け（処理中のリクエストを終わらせる）
    App-->>K: 自分で終了
    Note over K: terminationGracePeriodSeconds（30秒）を過ぎても<br/>終わらなければ SIGKILL
```

- 転送先から外すのと SIGTERM は**同時に始まる**ので、外れるまでのあいだにもリクエストが届く。アプリが SIGTERM のあと少し待つのはこのため

## 11. よく使う kubectl

| やりたいこと | コマンド |
|---|---|
| 一覧を見る | `kubectl get pods` / `get deploy,svc,pvc` |
| 変化を見続ける | `kubectl get pods -w` |
| 詳しく見る（イベントも出る） | `kubectl describe pod <名前>` |
| ログを見る | `kubectl logs deploy/app` / `-f` で流し続ける |
| 前のコンテナのログ（再起動したとき） | `kubectl logs <Pod> --previous` |
| YAML を反映する | `kubectl apply -f k8s/` |
| 中に入る | `kubectl exec -it deploy/db -- psql -U postgres todo_db` |
| 数を変える | `kubectl scale deployment/app --replicas=3` |
| 作り直す | `kubectl rollout restart deployment/app` |
| 何が起きたか見る | `kubectl get events --sort-by=.lastTimestamp` |

うまく動かないときは、`get pods` で STATUS を見る → `describe` の一番下の Events を見る → `logs` を見る、の順で調べると原因が見つかりやすいです。

| STATUS | よくある原因 |
|---|---|
| `ImagePullBackOff` / `ErrImagePull` | イメージが見つからない。`kind load` を忘れた、タグが `:latest` |
| `CrashLoopBackOff` | コンテナが起動してすぐ落ちる。`logs --previous` を見る |
| `CreateContainerConfigError` | 参照している ConfigMap / Secret やそのキーがない |
| `Pending` | 置けるノードがない、PVC が結びつかない。`describe` で理由が出る |
| `Running` だが `READY 0/1` | readiness が失敗している |

## 12. まだ使っていないけれど、よく出てくるもの

- **Namespace**：クラスタの中の区切り。何も指定しないと `default` に入る
- **StatefulSet**：Pod に固定の名前と専用のディスクを持たせる。本番の DB はこちらを使うことが多い
- **Ingress / Gateway**：HTTP のホスト名やパスで振り分ける入り口
- **Job / CronJob**：終わる処理（マイグレーション、定期実行）を動かす
- **CRD（Custom Resource Definition）**：自分で新しい種類のリソースを足す仕組み。Step 3 の Custom Controller は、CRD とそれを Reconcile するコントローラーをセットで作る
