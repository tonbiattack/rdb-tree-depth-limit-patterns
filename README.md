# rdb-tree-depth-limit-patterns

RDBで木構造の深さ制限を扱う3パターンを、実DB（MySQL）で検証するサンプルプロジェクトです。

このリポジトリは執筆用のサンプルです。公開用では `` を外した次のリポジトリ名で公開する想定です。

- [公開用リポジトリ（予定）](https://github.com/tonbiattack/rdb-tree-depth-limit-patterns)

この記事で扱った次の内容を再現できます。

- パターン1: アプリケーション側で深さをチェックする
- パターン2: root_id + CHECK で2階層固定にする
- パターン3: depth + CHECK + trigger で整合性を補強する

## 前提

- Docker / Docker Compose
- Go 1.23 以上

## 使い方

1. DBを起動します。

	docker compose up -d

2. テストを実行します。

	go test ./...

## 接続情報

- ホスト: 127.0.0.1
- ポート: 13306
- ユーザー: app
- パスワード: app
- DB名: app_test

必要であれば TEST_DSN 環境変数で上書きできます。

例:

TEST_DSN="app:app@tcp(127.0.0.1:13306)/app_test?parseTime=true&multiStatements=true" go test ./...

## テストの見どころ

- pattern1: トランザクション + SELECT ... FOR UPDATE で孫作成を防ぐ
- pattern2: CHECK (parent_id = root_id) による2階層固定
- pattern3: CHECK だけでは不足するので trigger で parent.depth + 1 を強制

## 関連資料

- [スキーマ（pattern1）](./sql/pattern1.sql)
- [スキーマ（pattern2）](./sql/pattern2.sql)
- [スキーマ（pattern3）](./sql/pattern3.sql)
- [実装（pattern1 repository）](./internal/pattern1/repository.go)
- [テスト（pattern1）](./internal/pattern1/repository_test.go)
- [テスト（pattern2）](./internal/pattern2/constraint_test.go)
- [テスト（pattern3）](./internal/pattern3/constraint_test.go)
- [テストDBヘルパー](./internal/testdb/testdb.go)
