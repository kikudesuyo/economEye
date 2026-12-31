# economEye 設計 (Issue 63)

共通の契約。API と画面と移行コードはこの文書に合わせる。変えたいときは親 (統合担当) に相談する。

## 現在の形 (2026-12-30)

画面は中古・他店と購入済みだけ (ヘッダーのメニューで切り替える)。価格は Claude Duet が MCP で記録する。
Yahoo の価格更新は定時実行を止め、ジョブとデータは残している。以下の Yahoo に関する記述は過去の形。
POST /api/items は Yahoo を呼ばず、jan_code は任意。

## 構成

```
api/   Go (chi, gorm, Atlas)。BLUEPRINT (dev-platform/go-api/BLUEPRINT.md) のレイヤー構成
web/   SvelteKit (adapter-cloudflare, Svelte 5, Tailwind)。Cloudflare Workers
sql/   Atlas の migrations と atlas.hcl (スキーマの正は sql/migrations)
docs/  この文書
.github/workflows/  WIF だけ。GitHub Secrets は使わない
```

- API は 1 つのバイナリ。`./main` は HTTP サーバー、`./main update` は価格更新 (Cloud Run Job で実行)。同じイメージを使う
- 環境変数は DATABASE_URL、JWT_SECRET、YAHOO_CLIENT_ID、MCP_TOKEN、MCP_USER_EMAIL (Secret Manager から Cloud Run に注入)。ジョブは DATABASE_URL と YAHOO_CLIENT_ID だけを使う。PORT は Cloud Run が入れる (既定 8080)
- 画面と API は同じドメイン `economeye.kikudesuyo.dev`。画面の Worker が `/api/*` を Cloud Run へ中継する (SvelteKit の hooks)。API の URL は web のコード内の定数 1 箇所だけに持ち、環境変数と CORS は使わない

## スキーマ

`sql/migrations/20261230000000_init.sql` を正とする。users / items / item_prices / tags / item_tags。
- 価格は `item_prices` (1 商品 1 日 1 行、`price` が NULL の日は Yahoo に商品なし)。日付は日本時間 (Asia/Tokyo) の日
- `condition` は new / used / both の 3 値で NOT NULL。同じ (user_id, jan_code, condition) は重複不可
- 上限は track_yahoo ごとに 30 商品ずつ。track_yahoo = false の商品はほかの販売元の出品だけを持ち、価格更新の対象外

## API (すべて `/api` 配下)

レスポンスは BLUEPRINT の共通エンベロープ (`meta`, `error`, `data_type`, `data`, `data_list`)。フィールド名は snake_case。
エラーは `error.code` (文字列) で判別する。HTTP ステータスは下の表のとおり (BLUEPRINT の `GetHTTPErrorCode` を、この表を返せるよう拡張する)。

| メソッド パス | 認証 | リクエスト | 成功 |
| --- | --- | --- | --- |
| GET /api/health | 不要 | - | 200 |
| POST /api/auth/signup | 不要 | `{email, password}` | 201 `data: {email}` + Cookie |
| POST /api/auth/login | 不要 | `{email, password}` | 200 `data: {email}` + Cookie |
| POST /api/auth/logout | 不要 | - | 200 (Cookie を消す) |
| GET /api/auth/me | 必要 | - | 200 `data: {email}` |
| GET /api/items | 必要 | - | 200 `data_list: [Item]` (作成順) |
| POST /api/items | 必要 | `{jan_code, item_name, condition}` | 201 `data: Item` |
| PATCH /api/items/{id} | 必要 | `{item_name}` | 200 `data: Item` |
| DELETE /api/items/{id} | 必要 | なし | 200 `data: {id}` (価格と出品も消える) |
| PUT /api/items/{id}/target-price | 必要 | `{target_price}` (1〜100000000 の整数、null で未設定) | 200 `data: Item` |
| PUT /api/items/{id}/purchased | 必要 | `{purchased}` | 200 `data: Item`。購入済みは価格の取得と記録の対象外で、上限にも数えない |

`Item` = `{id, jan_code, item_name, condition, image_url, url, prices: [{date: "YYYY/MM/DD", value: number|null}]}` (prices は日付の昇順)。

認証は HttpOnly Cookie `economeye_session` (JWT HS256、有効 30 日、Path=/、SameSite=Lax、リクエストが https のときだけ Secure。判定は `X-Forwarded-Proto`)。トークンを JSON や localStorage に出さない。パスワードは bcrypt。メールは trim して小文字化して保存。

入力検証: email は `x@y.z` 形式、パスワード 6 文字以上、jan_code は数字 13 桁、item_name は trim 後に空でない、condition は new / used / both。リクエスト本文は 16KB まで。

| error.code | HTTP | 意味 |
| --- | --- | --- |
| invalid_input | 400 | 入力が不正 |
| invalid_credentials | 401 | メールかパスワードが違う |
| unauthorized | 401 | 未ログイン、Cookie が不正 |
| item_not_found | 404 | Yahoo に商品がない (POST)、または自分の商品ではない (PATCH) |
| email_taken | 409 | メールが登録済み |
| duplicate_item | 409 | 同じ JAN コードと状態が登録済み (30 件上限より先に判定) |
| item_limit | 429 | 30 件に達している |
| upstream_error | 502 | Yahoo API の失敗 |
| internal_error | 500 | その他 |

BLUEPRINT の `A-`/`C-`/`E-` コードは `error.code` に使わず、上の文字列を使う (画面が分岐するため)。

### 商品登録の流れ
1. 入力検証、重複と 30 件上限を先に確認 (Yahoo を呼ぶ前)
2. Yahoo ショッピング V3 itemSearch (appid=YAHOO_CLIENT_ID, sort=+price, results=1, jan_code, shipping=free、condition は new / used のときだけ指定、both は指定なし、タイムアウト 3 秒)。URL には appid が入るのでログやエラーに出さない
3. 該当なしは 404 item_not_found。取得できたら、ユーザー行を `FOR UPDATE` でロックしたトランザクションで重複と上限を再確認して、items と今日の item_prices を追加

### 価格更新 (`./main update`)
- 今日 (JST) の item_prices が無い商品を作成順に処理。何度実行しても同じ日の行は増えない
- Yahoo は 1 秒 1 リクエストまでなので 1.1 秒あける。該当なしは price NULL にして items.url を空にする。該当ありは items.url も更新する
- 1 件の失敗で止めない。失敗が 1 件でもあれば最後に終了コード 1 (ログに商品 ID だけ出す。機密値と URL は出さない)

## MCP (`/api/mcp`)

AI クライアント (Claude のカスタムコネクタ) 向けの Streamable HTTP。`Authorization: Bearer <MCP_TOKEN>` で認証し、MCP_USER_EMAIL のユーザーとして扱う。MCP_TOKEN が 32 バイト未満か未設定なら 404。
- ツールは list_items、add_item、record_listings、set_target_price だけ。削除はできず、変更できるのは目標価格だけ
- 目標価格 (何円なら買うか) は items.target_price に持つ。価格の数値は DB を正とし、AI クライアントの会話やメモリには持たせない。利用者が決めた値だけを set_target_price で保存する (0 で未設定)
- record_listings は listings が空でもよく、確認した日時 (checked_at) だけを残す
- subscriptions/listen は断る (開いたままになるため)
- add_item は track_yahoo = false が既定で、ISBN が無くても登録できる。true なら画面からの登録と同じ
- 出品は `listings` (販売元、価格、https の URL、タイトル、確認日時)。販売元は `^[a-z0-9_]{1,30}$`
- このサーバーからメルカリなどを巡回しない。価格はクライアントが書き込む
- `Item` は `listings: [{source, price, url, title, observed_at}]` (確認日時の昇順) を含む

## 画面 (SvelteKit)

ルート: `/` ホーム、`/login`、`/signup`、`/top` (おすすめとお知らせ)、`/items` (一覧、カードとモーダルで価格推移グラフ)、`/items/new` (登録)。
- 旧 React 実装の見た目と文言を踏襲する。新しく書く文言に「。」やキャッチコピー風の言い回しを使わない
- ゲストは localStorage ではなくコードに埋めたサンプル商品 を表示する
- ログイン状態は `GET /api/auth/me` で判定 (サーバー側の load で Cookie を API へ転送)。未ログインで `/items` `/items/new` に来たら `/login` へ
- 入力検証は API と同じ規則。エラーは error.code ごとに日本語の文言を出す
- Mobile (375x812) と PC (1280x800) で崩れないこと

## 移行
Firestore の users / items / tags と Firebase Auth を、一度だけ Neon の上記スキーマへ移した (移行コードは別ブランチ `migrate/data-63` にあり、main には入れない)。`condition` が無い商品は both。旧パスワードのハッシュは引き継がず、password_hash は '!' (ログイン不可) にして、パスワードを設定し直す。

## 運用メモ
- デプロイ (`deploy-api.yml`) はマイグレーションを先に適用する。破壊的な変更は、先に互換のある形を出してから消す (expand / contract) 
- 新しいリビジョンに問題があれば、`gcloud run services update-traffic economeye-api --to-revisions <直前のリビジョン>=100` で戻す
- 価格更新の失敗は GitHub Actions の失敗通知で気づく。60 日間リポジトリに動きがないと schedule は止まるので、止まったら workflow_dispatch で再開する
