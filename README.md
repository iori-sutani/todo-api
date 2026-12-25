# Todo API

Go（Gin + GORM）と PostgreSQL で作った Todo の REST API です。JWT 認証、Graceful Shutdown、K8s の probe 用エンドポイントを備え、Docker Compose と Kubernetes（kind）で動きます。

課題として作ったアプリを、Kubernetes で動かせる形に直しながら学習に使っています。

1. アプリを K8s で動かせる形に直す（このリポジトリ）
2. 手動で K8s に載せる（[k8s/](k8s/README.md)）
3. その手作業を Custom Controller で自動化する（別リポジトリ [todoapp-controller](https://github.com/iori-sutani/todoapp-controller)、作成中）

## ドキュメント

| ファイル | 内容 |
| --- | --- |
| [k8s/README.md](k8s/README.md) | kind で動かす手順と構成図 |
| [k8s/CONCEPTS.md](k8s/CONCEPTS.md) | K8s の基本概念のまとめ |
| [docs/ROADMAP.md](docs/ROADMAP.md) | 学習のロードマップと進み具合 |
| [docs/learning-log.md](docs/learning-log.md) | 学習ログ |
| [docs/assignment.md](docs/assignment.md) | 課題提出時の記録（生成AIの使用、参考記事、考察） |

課題として提出した時点のコード（GraphQL と CLI ツールを含む）は、タグ [`assignment-submission`](https://github.com/iori-sutani/todo-api/tree/assignment-submission) に残しています。

## 起動手順

Docker と Docker Compose が必要です。K8s で動かす場合は [k8s/README.md](k8s/README.md) を見てください。

1. リポジトリをクローンする

```bash
git clone https://github.com/iori-sutani/todo-api.git
cd todo-api
```

2. `.env` を作り、`change-me` の値を書き換える（`.env` は Git に入れません）

```bash
cp .env.example .env
```

`JWT_SECRET` には、`openssl rand -base64 32` などで作った長いランダムな文字列を入れてください。値が足りないと、compose もアプリもエラーを出して起動しません。

3. DB とアプリをまとめて起動する

```bash
docker compose up --build
```

`http://localhost:8080` でサーバーが起動します。

> 以前の手順（パスワードが `postgres` 固定）で DB を作ったことがある場合、DB のパスワードはボリュームに保存済みで、`.env` を変えても変わりません。`POSTGRES_PASSWORD=postgres` のままにするか、`docker compose down -v` でボリュームを消して作り直してください（データも消えます）。

### アプリだけローカルで動かす場合

Go 1.25 以上が必要です。上の手順2まで済ませてから、DB だけを起動します。

```bash
docker compose up -d db
```

アプリは `.env` を読まず、環境変数だけを見ます（K8s では Secret から環境変数で渡すため）。`.env` に書いたものと同じ値を設定して起動します。

```bash
# bash
export JWT_SECRET='（.env の JWT_SECRET）'
export DATABASE_URL='host=localhost user=postgres password=（.env の POSTGRES_PASSWORD） dbname=todo_db port=5432 sslmode=disable'
go run .
```

```powershell
# PowerShell
$env:JWT_SECRET = '（.env の JWT_SECRET）'
$env:DATABASE_URL = 'host=localhost user=postgres password=（.env の POSTGRES_PASSWORD） dbname=todo_db port=5432 sslmode=disable'
go run .
```

## API

| メソッド | エンドポイント | 認証 | 説明 |
| --- | --- | --- | --- |
| POST | /login | 不要 | トークンを発行（有効期限は72時間） |
| GET | /healthz | 不要 | liveness probe 用 |
| GET | /readyz | 不要 | readiness probe 用。DB に Ping する |
| GET | /todos | 必要 | 一覧を取得（`?search=キーワード` でタイトルを部分一致検索） |
| GET | /todos/:id | 必要 | ID で1件取得 |
| POST | /todos | 必要 | 作成 |
| PUT | /todos/:id | 必要 | 更新 |
| DELETE | /todos/:id | 必要 | 削除 |

認証が必要なエンドポイントには、`Authorization: Bearer <トークン>` ヘッダーを付けます。付けないと 401 が返ります。

> `/login` は今のところユーザーを確かめず、誰にでもトークンを発行します。

### curl による動作確認

コマンドは bash 用です。作成・更新・削除に成功すると、本文なしの 204 が返ります（`-i` を付けるとステータスコードが見えます）。

```bash
# トークンを取得する
TOKEN=$(curl -s -X POST http://localhost:8080/login | sed 's/.*"token":"\([^"]*\)".*/\1/')

# 作成
curl -i -X POST http://localhost:8080/todos \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "買い物をする"}'

# 一覧
curl http://localhost:8080/todos -H "Authorization: Bearer $TOKEN"

# 検索（日本語を URL エンコードして送る）
curl -G http://localhost:8080/todos \
  -H "Authorization: Bearer $TOKEN" \
  --data-urlencode "search=買い物"

# 1件取得
curl http://localhost:8080/todos/1 -H "Authorization: Bearer $TOKEN"

# 更新
curl -i -X PUT http://localhost:8080/todos/1 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "買い物をする（更新）"}'

# 削除
curl -i -X DELETE http://localhost:8080/todos/1 -H "Authorization: Bearer $TOKEN"
```

## テスト

```bash
go test ./...
```
