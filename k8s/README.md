# kind で動かす手順

`docker compose` の代わりに、kind（Docker の中に作る K8s クラスタ）で Todo API と PostgreSQL を動かします。

K8s の用語や考え方は [CONCEPTS.md](CONCEPTS.md) にまとめています。

| ファイル | 中身 | compose で当たるもの |
|---|---|---|
| [kind/cluster.yaml](kind/cluster.yaml) | クラスタの設定。ホストの 8080 番をノードにつなぐ | `ports` |
| [configmap.yaml](configmap.yaml) | 見られても困らない設定（ユーザー名、DB 名、接続先） | `environment` |
| （Git に入れない）`todo-secret` | DB のパスワードと JWT の鍵。手順3で kubectl で作る | `.env` |
| [db.yaml](db.yaml) | PostgreSQL の PersistentVolumeClaim / Deployment / Service | `db`、`volumes` |
| [app.yaml](app.yaml) | Todo API の Deployment / Service | `app` |

compose の `depends_on` に当たるものはありません。K8s には起動の順番がないので、アプリは DB につながるまで自分でリトライし、そのあいだ `/readyz` を 503 にします（[main.go](../main.go) の `waitForDB`）。

## 図で見る

図は Mermaid で書いています。GitHub ではそのまま図になります。VS Code のプレビューで見るときは、Mermaid の拡張機能（Markdown Preview Mermaid Support など）を入れます。

### 1. 全体：リクエストがどこを通るか

`curl localhost:8080` から DB に届くまでの道のりです。四角が K8s のリソース、矢印がリクエストの流れです。

```mermaid
flowchart LR
    PC["自分の PC<br/>curl localhost:8080"]

    subgraph NODE["kind のノード（Docker コンテナ 1つ）"]
        direction LR
        SVCAPP["Service: app<br/>NodePort 30080"]
        subgraph DEPAPP["Deployment: app（replicas: 2）"]
            APP1["Pod: app<br/>label app=todo-api"]
            APP2["Pod: app<br/>label app=todo-api"]
        end
        SVCDB["Service: db<br/>db:5432"]
        subgraph DEPDB["Deployment: db（replicas: 1）"]
            DB["Pod: db<br/>postgres:16<br/>label app=db"]
        end
        PVC[("PVC: db-data<br/>1Gi")]
    end

    PC -- "8080 → 30080<br/>（cluster.yaml の extraPortMappings）" --> SVCAPP
    SVCAPP -- "Ready な Pod のどれか" --> APP1
    SVCAPP --> APP2
    APP1 -- "host=db port=5432" --> SVCDB
    APP2 --> SVCDB
    SVCDB --> DB
    DB -- "/var/lib/postgresql/data" --> PVC
```

ポイント：

- **Pod には直接つながない**。Pod の IP は作り直すたびに変わるので、いつも Service（名前が変わらない窓口）を通す
- **Service は「ラベルが一致して、Ready な Pod」にだけ転送する**。どの Pod に送るかは `selector` のラベルで決まる
- ポート番号が3つ出てくるので混ざりやすい：

| 番号 | どこの番号か | 書いてある場所 |
|---|---|---|
| 8080（ホスト） | 自分の PC のポート | [kind/cluster.yaml](kind/cluster.yaml) `hostPort` |
| 30080 | ノードのポート。Service: app が受ける | [kind/cluster.yaml](kind/cluster.yaml) `containerPort`、[app.yaml](app.yaml) `nodePort` |
| 8080（コンテナ） | Pod の中でアプリが待っているポート | [app.yaml](app.yaml) `containerPort` / `targetPort` |

### 2. Deployment・Pod・Service はラベルでつながっている

YAML の中で、リソース同士は名前ではなく**ラベル**で結びついています。

```mermaid
flowchart TB
    DEP["Deployment: app<br/>selector: app=todo-api<br/>replicas: 2"]
    RS["ReplicaSet（Deployment が自動で作る）<br/>「Pod を 2つに保つ」係"]
    TPL["template.metadata.labels<br/>app=todo-api"]
    P1["Pod（app=todo-api）"]
    P2["Pod（app=todo-api）"]
    SVC["Service: app<br/>selector: app=todo-api"]

    DEP --> RS
    DEP -. "このひな形で作る" .-> TPL
    RS -- "作る・数を戻す" --> P1
    RS -- "作る・数を戻す" --> P2
    SVC -. "ラベルで探して転送" .-> P1
    SVC -. "ラベルで探して転送" .-> P2
```

- `kubectl delete pod` で Pod を消すと、ReplicaSet が「2つのはずが1つしかない」と気づいて作り直す（「確認すること」の1つ目）
- Deployment の `selector` と `template` のラベルが一致していないと、apply でエラーになる

### 3. 設定の値はどこから来るか

compose の `.env` 1つを、K8s では「見られてよいもの（ConfigMap）」と「秘密（Secret）」に分けています。

```mermaid
flowchart LR
    ENV[".env（Git に入れない）"]
    CM["ConfigMap: todo-config<br/>POSTGRES_USER / POSTGRES_DB<br/>DB_HOST=db / DB_PORT=5432"]
    SEC["Secret: todo-secret<br/>POSTGRES_PASSWORD<br/>JWT_SECRET"]

    subgraph APPPOD["Pod: app の環境変数"]
        PARTS["DB_HOST, DB_PORT,<br/>POSTGRES_USER, POSTGRES_DB,<br/>POSTGRES_PASSWORD"]
        URL["DATABASE_URL<br/>host=$(DB_HOST) port=$(DB_PORT) ..."]
        JWT["JWT_SECRET"]
    end

    subgraph DBPOD["Pod: db の環境変数"]
        DBENV["POSTGRES_USER, POSTGRES_DB,<br/>POSTGRES_PASSWORD"]
    end

    ENV -- "手順3：kubectl create secret" --> SEC
    CM -- "configMapKeyRef" --> PARTS
    SEC -- "secretKeyRef" --> PARTS
    SEC -- "secretKeyRef" --> JWT
    PARTS -- "$(...) を K8s が置き換えて組み立てる" --> URL
    CM --> DBENV
    SEC --> DBENV
```

- app と db が**同じ Secret の同じキー**を読むので、パスワードが食い違わない
- 環境変数が入るのはコンテナの起動時だけ。Secret を変えたら `kubectl rollout restart` が必要

### 4. イメージはどうやってノードに届くか

kind のノードは自分の PC とは別の Docker コンテナなので、ビルドしたイメージをコピーする手順が要ります。

```mermaid
flowchart LR
    SRC["ソースコード"] -- "docker build -t todo-api:dev" --> IMG["PC の Docker にある<br/>イメージ"]
    IMG -- "kind load docker-image" --> NIMG["ノードの中にある<br/>イメージ"]
    NIMG -- "imagePullPolicy: IfNotPresent<br/>（取りに行かずに使う）" --> POD["Pod: app"]
    HUB["Docker Hub"] -. "postgres:16 はここから取る" .-> DBPOD["Pod: db"]
```

### 5. liveness と readiness の違い

どちらもアプリに HTTP で問い合わせますが、**失敗したときにされることが違います**。

```mermaid
flowchart TB
    subgraph LIVE["livenessProbe → /healthz（DB を見ない）"]
        L1{"3回続けて失敗？"} -- "はい" --> L2["コンテナを再起動<br/>（RESTARTS が増える）"]
    end
    subgraph READY["readinessProbe → /readyz（DB を見る）"]
        R1{"2回続けて失敗？"} -- "はい" --> R2["Service の転送先から外す<br/>（READY 0/1、再起動はしない）"]
        R2 -- "成功に戻ったら" --> R3["転送先に戻す（READY 1/1）"]
    end
```

`/readyz` が 503 になるのは次の3つのとき：

| とき | 理由 |
|---|---|
| 起動してから DB につながるまで | `waitForDB` がリトライ中 |
| DB が止まったとき | Ping が失敗する |
| SIGTERM を受けたあと | シャットダウン中なので新しいリクエストを受けない |

### 6. DB を止めたときの動き（「確認すること」の2つ目）

```mermaid
sequenceDiagram
    actor You as あなた
    participant DBD as Deployment: db
    participant App as Pod: app
    participant K as kubelet（probe を送る係）
    participant Svc as Service: app

    You->>DBD: kubectl scale --replicas=0
    DBD->>DBD: Pod: db を消す
    loop 5秒ごと
        K->>App: GET /readyz
        App-->>K: 503（DB に Ping できない）
    end
    K->>Svc: 2回続けて失敗 → Pod を Not Ready にする → EndpointSlice から外れる
    Note over App: READY 0/1<br/>/healthz は 200 のままなので再起動されない
    You->>DBD: kubectl scale --replicas=1
    K->>App: GET /readyz
    App-->>K: 200
    K->>Svc: Pod を Ready にする → EndpointSlice に戻る
    Note over App: READY 1/1
```

DB が止まっただけでアプリを再起動しても直らないので、liveness（`/healthz`）は DB を見ないようにしています。

### 7. Pod が止まるときの時間の流れ

`kubectl delete pod` や `rollout restart` で Pod が止まるときの流れです。数字は [app.yaml](app.yaml) と [main.go](../main.go) の値です。

```mermaid
gantt
    title SIGTERM から SIGKILL まで（terminationGracePeriodSeconds: 30）
    dateFormat s
    axisFormat %S秒
    section K8s
    SIGTERM を送る・転送先から外し始める :milestone, 0, 0
    猶予（これを過ぎたら SIGKILL）         :active, 0, 30
    section アプリ
    /readyz を 503 にして5秒待つ           :a1, 0, 5
    Shutdown（処理中のリクエストを待つ、最大20秒） :a2, 5, 25
```

- 5秒待つのは、Service の転送先から外れるまでのあいだに届くリクエストを落とさないため
- 5 + 20 = 25秒 < 30秒なので、SIGKILL される前に自分で終われる

## 前提

- Docker Desktop が起動している
- [kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installation) と kubectl が入っている
- リポジトリの直下に `.env` がある（[README](../README.md) の手順2）
- `docker compose` の app を止めている（同じ 8080 番を使うため）

コマンドはリポジトリの直下で、bash で実行します。

### WSL（Ubuntu）で動かす場合

- Docker Desktop の Settings → Resources → WSL integration で、使うディストリビューション（Ubuntu など）を個別にオンにする。`docker version` で `Server:` が出れば使える
- `winget` は Windows のコマンドなので、WSL では使えない。kind と kubectl は Linux 用のバイナリを入れる

```bash
# kind
KIND_VERSION=$(curl -s https://api.github.com/repos/kubernetes-sigs/kind/releases/latest | grep -Po '"tag_name": "\K[^"]+')
curl -Lo ./kind "https://kind.sigs.k8s.io/dl/${KIND_VERSION}/kind-linux-amd64"
sudo install -m 0755 kind /usr/local/bin/kind && rm kind

# kubectl（Windows に入っているものは WSL からは使わない）
curl -LO "https://dl.k8s.io/release/$(curl -Ls https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install -m 0755 kubectl /usr/local/bin/kubectl && rm kubectl
```

- リポジトリは `/mnt/c/Users/<ユーザー名>/...` から開ける
- PowerShell の `wsl` で既定のディストリビューションが `docker-desktop-data` になっていると、`wsl -u root` が `WSL_E_USER_NOT_FOUND` で失敗する。`wsl -d Ubuntu -u root` のように名前を指定するか、`wsl --set-default Ubuntu` で既定を変える

## 手順

1. クラスタを作る

```bash
kind create cluster --config k8s/kind/cluster.yaml
```

2. イメージをビルドして、kind のノードに入れる

kind のノードは自分の PC とは別の Docker コンテナなので、PC でビルドしたイメージはそのままでは見えません。`kind load` でノードにコピーします（レジストリは使いません）。

```bash
docker build -t todo-api:dev .
kind load docker-image todo-api:dev --name todo
```

コードを変えたら、この2つを実行してから `kubectl rollout restart deployment/app` で Pod を作り直します。

3. Secret を作る

`.env` のうち、秘密の値だけを Secret にします。値をファイルに書いて Git に入れないように、`.env` から読んで kubectl に渡します。

```bash
set -a; . <(tr -d '\r' < .env); set +a
kubectl create secret generic todo-secret \
  --from-literal=POSTGRES_PASSWORD="$POSTGRES_PASSWORD" \
  --from-literal=JWT_SECRET="$JWT_SECRET"
```

`tr -d '\r'` は、Windows で作った `.env`（行末が CRLF）を読んだときに、値の末尾に `\r` が付かないようにするため（付くとパスワードが合わなくなる）。

入ったかは、値を出さずにバイト数で確かめる：

```bash
kubectl describe secret todo-secret
kubectl get secret todo-secret -o jsonpath='{.data.POSTGRES_PASSWORD}' | base64 -d | grep -c $'\r'   # 0 なら \r は入っていない
```

Secret の値を変えても、動いている Pod の環境変数は変わりません（環境変数はコンテナの起動時に一度だけ入るため）。変えたら `kubectl rollout restart deployment/app` で作り直します。

4. 残りのリソースを作る

```bash
kubectl apply -f k8s/
```

`-f k8s/` はディレクトリの直下だけを読むので、`k8s/kind/cluster.yaml` は含まれません。

5. 起動を確かめる

```bash
kubectl get pods -w
```

app の Pod は、DB につながってマイグレーションが終わるまで `READY 0/1` のままで、そのあと `1/1` になります。

```bash
curl http://localhost:8080/readyz
```

## 確認すること

**Pod を消すと自動で戻る**

```bash
kubectl delete pod -l app=todo-api --wait=false
kubectl get pods -w
```

**DB を止めると readiness が落ちて、Service から外れる**

```bash
kubectl scale deployment/db --replicas=0
kubectl get pods -w                       # app が 1/1 → 0/1 になる（RESTARTS は増えない）
kubectl get endpointslices -l kubernetes.io/service-name=app   # 転送先が空になる
kubectl scale deployment/db --replicas=1  # 戻すと、app も 1/1 に戻る
```

## 片付け

```bash
kind delete cluster --name todo
```

クラスタごと消すので、DB のデータも消えます。
