-- 何円なら買うかの目安。未設定は NULL
ALTER TABLE items ADD COLUMN target_price INTEGER CHECK (target_price > 0);
