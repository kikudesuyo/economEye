-- economEye schema (Neon / PostgreSQL)
CREATE TABLE users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email         text NOT NULL UNIQUE,   -- API 側で trim + 小文字化して保存する
  password_hash text NOT NULL,          -- scrypt$N$r$p$salt$hash
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE items (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  jan_code   text NOT NULL,
  item_name  text NOT NULL,
  condition  text CHECK (condition IN ('used', 'new', 'both')),
  image_url  text NOT NULL DEFAULT '',
  url        text NOT NULL DEFAULT '',
  prices     jsonb NOT NULL,            -- [{"date":"YYYY/MM/DD","value":number|null}]
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX items_user_created ON items (user_id, created_at);
