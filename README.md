# Todo API

## 生成AIの使用について

本実装において、Claude（Anthropic）を使用しました。
APIの実装はQiitaやZenの記事を参考にしながら自身で行い、詰まった箇所についてはヒントをもらいながら進めました。
追加要件のテストの実装はAIに「handler/todo.goの単体テストを実装したい」と入力し、出力されたコードを一行ずつ読みこみ、コメントを残しながら理解を深めました。
またcliツールの実装もAIを用いて「cliツールを用いてapiを実行できるようにしたい」と入力し、出力されたコードを一行ずつ読んで、コメントを残しながら理解を深めました。
qiitaやzennの記事では検索しても情報が見つからなかった部分に関してAIを使って実装しました。

## 追加要件の実装について

追加要件の選定基準として、自分がまだ経験したことのない技術を優先的に取り組みました。具体的にはDockerによるコンテナ化、テストの実装、CLIツールの実装、GraphQLエンドポイントの追加を選びました。知識の幅を広げることを意識した選定です。

## 参考にした記事、動画

udemy: 「現役シリコンバレーエンジニアの15時間のGo講座 〜 シリコンバレーで流行り出したGoを入門から習得し、応用で次世代Fintechアプリを開発する。Bitcoin以外の株やFXにも使えるシステムトレーディング分析方法を教授。」酒井潤

youtube: 「誰でも理解できるGraphQL入門！REST APIとの違いを分かりやすく解説【ハンズオン形式】」プログラミングチュートリアル

qiita:

- [go+gin+xormでDBに接続する](https://qiita.com/kaikusakari/items/d2c54a89ced139d0e163)
- [Ginを使ってCRUDなAPIサーバーを作ってみた](https://qiita.com/katsuomi/items/d1e6625ae9a5b663e11f)
- [【初心者向け】Goのテストにおけるベストプラクティス](https://qiita.com/r-shinhama/items/36c899284b87d03e1f63)
- [Go初心者のためのTODO APIハンズオン 前編](https://qiita.com/aaaasahi_17/items/673bc8bd5b5579aed28a)
- [Go初心者のためのTODO APIハンズオン 後編](https://qiita.com/aaaasahi_17/items/c9eee71eaad323e021e4)
- [Goのポインタについて改めて理解する](https://qiita.com/aaaasahi_17/items/0acfd2352771fd3d8e8f)
- [【Docker】Dockerについて](https://qiita.com/ryouya3948/items/7fb184545cfc2384e2fa)

zenn:

- [単体テストの始め方/作り方](https://zenn.dev/toms74209200/articles/first-step-unit-testing)
- [Go × GraphQLをはじめからていねいに](https://zenn.dev/gemcook/articles/7b278f2318bd3a)
- [Go言語で学ぶ Webアプリケーション開発4：[デプロイ & DB負荷対策]](https://zenn.dev/gemcook/articles/7b278f2318bd3a)

---

## 考察

### 技術の選定理由

- 言語に迷ったためGoを採用しました。その後Goについて調べたところ、以下の特徴があることを知りました。
  - シンプルな構文。
  - 静的型付け->コンパイル時にエラーを検出でき、バグを早期発見しやすい。
  - 高いパフォーマンス->コンパイル言語のため、実行速度が速い。
- またフレームワークはGinを使用しました。人気のフレームワークであることとシンプルに書ける点から採用しました。
- またsqlを勉強するのは期限的に厳しいと判断し、gormを採用しました。ただ、sqlに比べて実行速度が遅いことや、複雑なクエリに関しては記述難易度が高くなることから、スケーリングや将来的なことを考えるとベストかといわれると疑問を感じました。

### 工夫点

- main.goにはdbとの接続などのみ担当し、CRUD操作に関してはhandlerの中のメソッドで実装しました。それによって単一責任の原則に則り、ファイルの可読性向上に努めました。
- `TodoHandler` 構造体にDBを持たせることで、`main.go` で生成したDB接続をハンドラーに渡せるようにしました（依存性の注入）。これによりハンドラーがDBに依存する形を明示的にし、テストや差し替えがしやすい構造にしました。

### 実装を通じて気づいたこと

- Goを今回初めて勉強しましたが、少し勉強したらすぐに読めてしまうことに気づきました。そこで調べたところ、Goには「コードはドキュメントである」という思想があることを知りました。読みやすさにこだわっているところが、多くの企業で採用されている理由であると思いました。
- 追加要件のテストを実装したところ、コード上のステータスコードの間違いを見つけることができました。テストはコードの品質向上につながるということを学びました。
- 今回Goを勉強して実装に入りましたがポインタの概念を初めて知りました。
  ポインタを使って実装をすることがメモリの節約につながっているということに気づきました。
- gormを採用したことでcreatedAtやUpdatedAtが自動化されコードの可読性につながることに気づきました。

### Todoの数が増えた場合の負荷対策について

追加要件でのTodoが大量に登録されてもレスポンスが遅延しないような負荷対策について、検索してみましたが有効な手段が分かりませんでした。複数の候補を記述します。

- インデックス最適化->DBに目次をつけるようなもの。
- キャッシュを活用する->キャッシュにデータがあればキャッシュから返し、なければDBから取得してキャッシュに保存
  - 大量にデータが登録されている場合には逆にメモリ使用量が爆増する恐れがある。
  - キャッシュの整合性、例えばupdateした直後にgetすると誤った情報が表示される恐れがある。
- ページネーション->一回のAPIリクエストで取得するデータ量を制限する。
  - もし大量にスキップしてデータをとろうとしたら処理が重くなると思った。

---

## 動作確認手順

### 前提条件

- Docker / Docker Compose

### 起動手順（Docker）

1. リポジトリをクローン

```bash
git clone https://github.com/iori-sutani/todo-api.git
cd todo-api
```

2. `.env` を作り、`change-me` の値を書き換える（`.env` は Git に入れません）

```bash
cp .env.example .env
```

`JWT_SECRET` には、`openssl rand -base64 32` などで作った長いランダムな文字列を入れてください。値が足りないと、compose もアプリもエラーを出して起動しません。

> 以前の手順（パスワードが `postgres` 固定）で DB を作ったことがある場合、DB のパスワードはボリュームに保存済みで、`.env` を変えても変わりません。`POSTGRES_PASSWORD=postgres` のままにするか、`docker compose down -v` でボリュームを消して作り直してください（データも消えます）。

3. DB・アプリをまとめて起動

```bash
docker compose up --build
```

`http://localhost:8080` でサーバーが起動します。

---

### 起動手順（ローカル）

Go 1.25 以上が必要です。

1. リポジトリをクローン

```bash
git clone https://github.com/iori-sutani/todo-api.git
cd todo-api
```

2. `.env` を作る（上の Docker の手順2と同じ）

3. DBを起動

```bash
docker compose up -d db
```

4. 環境変数を設定してサーバーを起動

アプリは `.env` を読まず、環境変数だけを見ます（K8s では Secret から環境変数で渡すため）。`go run` のときは自分で設定します。値は `.env` に書いたものと同じにしてください。

```bash
# bash
export JWT_SECRET='（.env の JWT_SECRET）'
export DATABASE_URL='host=localhost user=postgres password=（.env の POSTGRES_PASSWORD） dbname=todo_db port=5432 sslmode=disable'
go run main.go
```

```powershell
# PowerShell
$env:JWT_SECRET = '（.env の JWT_SECRET）'
$env:DATABASE_URL = 'host=localhost user=postgres password=（.env の POSTGRES_PASSWORD） dbname=todo_db port=5432 sslmode=disable'
go run main.go
```

`http://localhost:8080` でサーバーが起動します。

### APIエンドポイント

#### REST

| メソッド | エンドポイント | 説明                                                |
| -------- | -------------- | --------------------------------------------------- |
| GET      | /todos         | TODO一覧取得（`?search=キーワード` で部分一致検索） |
| GET      | /todos/:id     | TODOをIDで取得                                      |
| POST     | /todos         | TODO作成                                            |
| PUT      | /todos/:id     | TODO更新                                            |
| DELETE   | /todos/:id     | TODO削除                                            |

#### GraphQL（追加要件）

| メソッド | エンドポイント | 説明                                 |
| -------- | -------------- | ------------------------------------ |
| POST     | /graphql       | GraphQL リクエスト（query/mutation） |
| GET      | /playground    | GraphQL Playground UI（開発用）      |

### CLIによる動作確認(追加要件)

サーバーが起動している状態で、以下のコマンドで操作できます。

**TODO追加**

```bash
go run ./cmd/todo add "ca techloungeに行く"
```

**TODO一覧取得**

```bash
go run ./cmd/todo list
```

**TODO検索**

```bash
go run ./cmd/todo list --search 買い物
```

**TODO1件取得**

```bash
go run ./cmd/todo get 1
```

**TODO更新**

```bash
go run ./cmd/todo update 1 "買い物をする（更新）"
```

**TODO削除**

```bash
go run ./cmd/todo delete 1
```

---

### GraphQL による動作確認（追加要件）

ブラウザで `http://localhost:8080/playground` にアクセスすると GraphQL Playground が開きます。

**TODO作成**

```graphql
mutation {
  createTodo(title: "買い物をする") {
    id
    title
    createdAt
    updatedAt
  }
}
```

**TODO一覧取得**

```graphql
query {
  todos {
    id
    title
    createdAt
    updatedAt
  }
}
```

**TODO検索**

```graphql
query {
  todos(search: "買い物") {
    id
    title
  }
}
```

**TODO1件取得**

```graphql
query {
  todo(id: "1") {
    id
    title
    updatedAt
  }
}
```

**TODO更新**

```graphql
mutation {
  updateTodo(id: "1", title: "買い物をする（更新）") {
    id
    title
    updatedAt
  }
}
```

**TODO削除**

```graphql
mutation {
  deleteTodo(id: "1")
}
```

---

### curl による動作確認

**TODO作成**

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "買い物をする"}'
```

**TODO一覧取得**

```bash
curl http://localhost:8080/todos
```

**TODO検索**

```bash
curl http://localhost:8080/todos?search=買い物
```

**TODO1件取得**

```bash
curl http://localhost:8080/todos/1
```

**TODO更新**

```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "買い物をする（更新）"}'
```

**TODO削除**

```bash
curl -X DELETE http://localhost:8080/todos/1
```
