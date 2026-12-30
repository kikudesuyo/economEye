CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    -- bcrypt。Firebase から移したユーザーでパスワード未設定のものは '!' (ログイン不可)
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE items (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    jan_code   TEXT NOT NULL CHECK (jan_code ~ '^[0-9]{13}$'),
    item_name  TEXT NOT NULL CHECK (item_name <> ''),
    condition  TEXT NOT NULL CHECK (condition IN ('new', 'used', 'both')),
    image_url  TEXT NOT NULL DEFAULT '',
    url        TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, jan_code, condition)
);
CREATE INDEX items_user_id_created_at ON items (user_id, created_at, id);

-- 日ごとの最安値。price が NULL の日は Yahoo に商品が無かった日
CREATE TABLE item_prices (
    item_id    UUID NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    price_date DATE NOT NULL,
    price      INTEGER CHECK (price >= 0),
    PRIMARY KEY (item_id, price_date)
);

CREATE TABLE tags (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT NOT NULL CHECK (name <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, name)
);

CREATE TABLE item_tags (
    item_id UUID NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    tag_id  UUID NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, tag_id)
);
CREATE INDEX item_tags_tag_id ON item_tags (tag_id);
