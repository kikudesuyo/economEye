-- ISBN が分からない本も登録できるようにする
ALTER TABLE items ALTER COLUMN jan_code DROP NOT NULL;

-- 外部 (メルカリなど) で見つけた出品。1 件ごとに価格、リンク、確認日時を持つ
CREATE TABLE listings (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id     UUID NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    source      TEXT NOT NULL CHECK (source ~ '^[a-z0-9_]{1,30}$'),
    price       INTEGER NOT NULL CHECK (price >= 0),
    url         TEXT NOT NULL CHECK (url LIKE 'https://%'),
    title       TEXT NOT NULL DEFAULT '',
    observed_at TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (item_id, url, price, observed_at)
);
CREATE INDEX listings_item_id_observed_at ON listings (item_id, observed_at);
