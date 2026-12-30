# economeye-api

Cloud Run 上で動く API と日次の価格更新ジョブ (TypeScript / Hono / Node 22 / Neon)。

## 環境変数

| 名前 | サービス | ジョブ |
| --- | --- | --- |
| `DATABASE_URL` (Secret Manager) | 必須 | 必須 |
| `YAHOO_CLIENT_ID` (Secret Manager) | 必須 | 必須 |
| `JWT_SECRET` (Secret Manager) | 必須 | 不要 |
| `ALLOWED_ORIGINS` (カンマ区切り) | CORS 許可 | 不要 |
| `PORT` (既定 8080) | 任意 | 不要 |

## コマンド

- `npm run dev` ローカル起動
- `npm run migrate` `db/schema.sql` を `DATABASE_URL` に適用 (新規 DB 用、冪等ではない)
- `npm run update-prices` 価格更新を手元で実行
- `TEST_DATABASE_URL=<使い捨て DB> npm test` テスト (専用スキーマを作って最後に消す。Yahoo はモック)
- `docker build -t economeye-api .`

## エンドポイント

`GET /health`, `POST /auth/signup`, `POST /auth/login`, `GET /items`, `POST /items`, `PATCH /items/:id` (`{itemName}`)

`condition` を指定せず登録した商品は、レスポンスで `condition: null` になる。

## 日次の価格更新

Cloud Run Job `economeye-update-prices` (`node dist/update-prices.js`)。HTTP の入口はない。
Yahoo の制限に合わせて 1 件ずつ約 1 秒間隔で処理する。1 件でも失敗すると終了コード 1
(再実行しても、その日の価格が無い商品だけが対象)。
