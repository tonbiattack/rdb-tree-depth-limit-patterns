# rdb-tree-depth-limit-patterns

RDBで木構造の深さを制限したいときの設計パターンを、MySQLとGoのテストコードで検証するサンプルです。

隣接リストモデルを前提に、次の3パターンを比較できます。

- パターン1: アプリケーション側で深さをチェックする
- パターン2: `root_id` と `CHECK` 制約で2階層に固定する
- パターン3: `depth` と `CHECK` 制約に加えて trigger で整合性を補強する

SQLスキーマと自動テストを通して、各パターンの違いを確認できます。

## このリポジトリで分かること

- 隣接リストモデルだけでは深さ制限を表現しにくい理由
- アプリケーション制御とDB制約の責務の分け方
- 2階層固定をDBで表現する方法
- `depth` カラムだけでは不十分で、trigger が必要になる理由

## 構成

```text
.
├── docker-compose.yml
├── sql/
│   ├── pattern1.sql
│   ├── pattern1_seed.sql
│   ├── pattern2.sql
│   ├── pattern2_seed.sql
│   ├── pattern3.sql
│   └── pattern3_seed.sql
├── internal/
│   ├── pattern1/
│   │   ├── repository.go
│   │   └── repository_test.go
│   ├── pattern2/
│   │   └── constraint_test.go
│   ├── pattern3/
│   │   └── constraint_test.go
│   └── testdb/
│       └── testdb.go
└── README.md
```

## 前提

- Docker
- Go 1.23 以上

## セットアップ

1. DBを起動します。

```bash
docker compose up -d
```

初回起動時は `sql/` 配下のDDLとシードSQLが自動で流れるため、起動直後からサンプルデータを確認できます。

2. テストを実行します。

```bash
go test ./...
```

3. 必要であれば手動でスキーマやシードを流し直します。

```bash
mysql -h 127.0.0.1 -P 13306 -uapp -papp app_test < sql/pattern1.sql
mysql -h 127.0.0.1 -P 13306 -uapp -papp app_test < sql/pattern1_seed.sql
```

パターン2とパターン3も同様に、対応する `patternN.sql` と `patternN_seed.sql` を順に流してください。

初期化SQLはMySQLコンテナのデータディレクトリが空のときだけ実行されます。データを消して最初から入れ直したい場合は、次を実行してください。

```bash
docker compose down -v
docker compose up -d
```

## 接続情報

- ホスト: `127.0.0.1`
- ポート: `13306`
- ユーザー: `app`
- パスワード: `app`
- DB名: `app_test`

必要であれば `TEST_DSN` 環境変数で上書きできます。

```bash
TEST_DSN="app:app@tcp(127.0.0.1:13306)/app_test?parseTime=true&multiStatements=true" go test ./...
```

## パターンごとの見どころ

### パターン1: アプリケーションでチェックする

`internal/pattern1/repository.go` では、親行を `SELECT ... FOR UPDATE` でロックし、親がすでに子であれば作成を拒否します。

このパターンのポイントは次のとおりです。

- 実装コストが低い
- 仕様変更に追従しやすい
- DBを直接更新する経路には効かない

対応するファイルは次のとおりです。

- SQL: `sql/pattern1.sql`
- 実装: `internal/pattern1/repository.go`
- テスト: `internal/pattern1/repository_test.go`

### パターン2: `root_id` と `CHECK` で2階層に固定する

`root_id` を追加し、ルートまたはルート直下の子だけを許可する形に制約を固定します。

このパターンのポイントは次のとおりです。

- ルート単位で検索しやすい
- 2階層固定なら制約で表現しやすい
- 3階層以上に拡張したい要件には向かない

対応するファイルは次のとおりです。

- SQL: `sql/pattern2.sql`
- テスト: `internal/pattern2/constraint_test.go`

### パターン3: `depth` と trigger で整合性を保つ

`depth <= 1` の `CHECK` 制約だけでは、`parent_id` と `depth` の整合性までは保証できません。そこで trigger で `parent.depth + 1` を強制しています。

このパターンのポイントは次のとおりです。

- 深さ上限をDBで抑止しやすい
- `depth` の整合性を別途保証する必要がある
- 制約変更や運用の複雑さは増えやすい

対応するファイルは次のとおりです。

- SQL: `sql/pattern3.sql`
- テスト: `internal/pattern3/constraint_test.go`

## サンプルデータ

各パターンに対応するシードSQLを用意しています。

- `sql/pattern1_seed.sql`: アプリケーション側チェック方式の確認用データ
- `sql/pattern2_seed.sql`: `root_id` と `CHECK` 制約の形を満たすデータ
- `sql/pattern3_seed.sql`: `depth` と trigger の整合性を満たすデータ

どのシードも、ルートが3件あり、それぞれに子が2件ずつある構成です。孫は含めていません。

## コードと資料の読み方

まず全体像をつかみたい場合は、次の順で読むと分かりやすいです。

1. `sql/pattern1.sql` から `sql/pattern3.sql` を見て、各パターンのスキーマ差分を確認する
2. `internal/pattern1/repository.go` を見て、アプリケーション側でどう防ぐかを確認する
3. `internal/pattern2/constraint_test.go` と `internal/pattern3/constraint_test.go` を見て、制約がどこまで効くかを確認する
4. `internal/testdb/testdb.go` を見て、各テストがどのようにDBを初期化しているかを確認する

## 関連ファイル

- `sql/`: 各パターンのDDLと制約定義
- `sql/*_seed.sql`: 手動確認用のサンプルデータ
- `internal/pattern1/`: アプリケーション側チェックの実装とテスト
- `internal/pattern2/`: `root_id` と `CHECK` 制約の検証テスト
- `internal/pattern3/`: `depth` と trigger の検証テスト
- `internal/testdb/`: テスト用DBセットアップ
