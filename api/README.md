# economEye API

Go (chi, gorm, pgx) の API。構成は dev-platform の go-api BLUEPRINT に従う (handler / service / repository / entity / xerror / library / route / middleware)。
仕様 (エンドポイント、エラーコード、価格更新) は [../docs/design.md](../docs/design.md)。スキーマの正は [../sql/migrations](../sql/migrations) で、gorm の AutoMigrate は使わない。

## 環境変数

| 名前 | 用途 |
| --- | --- |
| DATABASE_URL | PostgreSQL の接続 URL (サーバーと価格更新) |
| JWT_SECRET | セッション JWT の署名鍵 (サーバーだけ。価格更新では不要) |
| YAHOO_CLIENT_ID | Yahoo ショッピング API の appid (商品登録と価格更新) |
| PORT | 待ち受けポート (既定 8080。Cloud Run が設定) |

これ以外の環境変数は読まない。

## コマンド

```sh
go run .          # HTTP サーバー
go run . update   # 価格更新 (今日 (JST) の価格が無い商品を 1.1 秒間隔で更新。失敗が 1 件でもあれば終了コード 1)
go vet ./... && go test ./...
```

Docker では同じイメージで `CMD ["./main"]` がサーバー、Cloud Run Job は `--command ./main --args update`。

## エンドポイント

すべて `/api` 配下。レスポンスは `meta` / `error` / `data_type` / `data` / `data_list` のエンベロープ。

| メソッド パス | 認証 |
| --- | --- |
| GET /api/health | 不要 |
| POST /api/auth/signup | 不要 |
| POST /api/auth/login | 不要 |
| POST /api/auth/logout | 不要 |
| GET /api/auth/me | Cookie |
| GET /api/items | Cookie |
| POST /api/items | Cookie |
| PATCH /api/items/{id} | Cookie |

認証は HttpOnly Cookie `economeye_session` (JWT HS256、30 日)。トークンは本文に出さない。

## テスト

DB が要るテストは `TEST_DATABASE_URL` があるときだけ動き、無ければ skip する。
テストごとに使い捨てのスキーマを作って `sql/migrations` を適用し、最後に消す。

```sh
TEST_DATABASE_URL='postgres://user:pass@localhost:5432/dbname?sslmode=disable' go test ./...
```
