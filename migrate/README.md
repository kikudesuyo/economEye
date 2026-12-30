# データ移行 (一時、main に入れない)

    cd migrate
    go run .                                  # 元データの集計のみ (DATABASE_URL 無し)
    DATABASE_URL=... go run .                 # ドライラン (トランザクションを巻き戻す)
    DATABASE_URL=... go run . --apply         # 書き込み (冪等)
    DATABASE_URL=... go run set-password.go <メール>   # パスワード設定し直し (端末で実行)

- DATABASE_URL は direct 接続 (ホストから -pooler を外す)
- gcloud は h.kiku1224@gmail.com を使う (--account で変更可)
- スキーマ適用は `atlas migrate apply --dir file://sql/migrations --url "$URL&search_path=public"`
