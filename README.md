# economEye

商品 (JAN コード) の価格推移を追う Web アプリ。Yahoo ショッピングの最安値を毎日記録する。

## 構成

- `api/` Go (chi, gorm) の API。Cloud Run。`./main` が HTTP サーバー、`./main update` が価格更新
- `web/` SvelteKit。Cloudflare Workers。`/api/*` を Cloud Run へ中継する
- `sql/` Atlas のマイグレーション (PostgreSQL、Neon)
- `docs/design.md` スキーマと API の仕様

公開先: https://economeye.kikudesuyo.dev

## 運用

- main への push で `deploy-api.yml` が、マイグレーション、イメージのビルド、Cloud Run (サービスと価格更新ジョブ) のデプロイを行う (GitHub Actions + WIF)
- `update-prices.yml` が毎日 00:00 JST に価格更新ジョブを実行する
- 環境変数は DATABASE_URL、JWT_SECRET、YAHOO_CLIENT_ID の 3 つで、Secret Manager に置く

## 開発

```bash
cd api && go test ./...          # DB が要るテストは TEST_DATABASE_URL を指定したときだけ動く
cd web && pnpm install && pnpm run dev
```
