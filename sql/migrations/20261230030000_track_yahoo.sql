-- Yahoo で毎日価格を取る商品かどうか。false はほかの販売元の価格だけを記録する商品
ALTER TABLE items ADD COLUMN track_yahoo BOOLEAN NOT NULL DEFAULT true;
UPDATE items SET track_yahoo = false WHERE jan_code IS NULL;
