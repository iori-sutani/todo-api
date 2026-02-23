# Todo API

## 生成AIの使用について

本実装において、Claude（Anthropic）を使用しました。
コードの実装は自身で行い、詰まった箇所についてはヒントをもらいながら進めました。
コードの生成そのものではなく、学習・理解を補助する目的での使用です。

---

## 考察

### 技術の選定理由

- 言語に迷ったためGoを採用しました。
- またフレームワークはGinを使用しました。人気のフレームワークであることとシンプルに書ける点から採用しました。
- またsqlを勉強するのは期限的に厳しいと判断し、gormを採用しました。ただ、sqlに比べて実行速度が遅いことや、複雑なクエリに関しては記述難易度が高くなることから、スケーリングや将来的なことを考えるとベストかといわれると疑問を感じました。

### 工夫点

- main.goにはdbとの接続などのみ担当し、CRUD操作に関してはhandlerの中のメソッドで実装しました。それによって単一責任の原則に則り、ファイルの可読性向上に努めました。
- `TodoHandler` 構造体にDBを持たせることで、`main.go` で生成したDB接続をハンドラーに渡せるようにしました（依存性の注入）。これによりハンドラーがDBに依存する形を明示的にし、テストや差し替えがしやすい構造にしました。

### 実装を通じて気づいたこと

- 今回Goを勉強して実装に入りましたがポインタの概念を初めて知りました。
  ただポインタを使って実装をすることがメモリの節約につながっているということに気づきました。
- gormを採用したことでcreatedAtやUpdatedAtが自動化されコードの可読性につながることに気づきました。

---

## 動作確認手順

### 前提条件

- Go 1.25 以上
- Docker / Docker Compose

### 起動手順

1. リポジトリをクローン

```bash
git clone https://github.com/catechlounge/todo-api-iori-sutani.git
cd todo-api-iori-sutani
```

2. DBを起動

```bash
docker compose up -d
```

3. サーバーを起動

```bash
go run main.go
```

`http://localhost:8080` でサーバーが起動します。

### APIエンドポイント

| メソッド | エンドポイント | 説明                                                |
| -------- | -------------- | --------------------------------------------------- |
| GET      | /todos         | TODO一覧取得（`?search=キーワード` で部分一致検索） |
| POST     | /todos         | TODO作成                                            |
| PUT      | /todos/:id     | TODO更新                                            |
| DELETE   | /todos/:id     | TODO削除                                            |

### 動作確認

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
