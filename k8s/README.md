# kind で動かす手順

`docker compose` の代わりに、kind（Docker の中に作る K8s クラスタ）で Todo API と PostgreSQL を動かします。

| ファイル | 中身 | compose で当たるもの |
|---|---|---|
| [kind/cluster.yaml](kind/cluster.yaml) | クラスタの設定。ホストの 8080 番をノードにつなぐ | `ports` |
| [configmap.yaml](configmap.yaml) | 見られても困らない設定（ユーザー名、DB 名、接続先） | `environment` |
| （Git に入れない）`todo-secret` | DB のパスワードと JWT の鍵。手順3で kubectl で作る | `.env` |
| [db.yaml](db.yaml) | PostgreSQL の PersistentVolumeClaim / Deployment / Service | `db`、`volumes` |
| [app.yaml](app.yaml) | Todo API の Deployment / Service | `app` |

compose の `depends_on` に当たるものはありません。K8s には起動の順番がないので、アプリは DB につながるまで自分でリトライし、そのあいだ `/readyz` を 503 にします（[main.go](../main.go) の `waitForDB`）。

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
