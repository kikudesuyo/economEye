-- メールは小文字で保存する (API と移行スクリプトの両方が守る前提を DB でも保証)
ALTER TABLE users ADD CONSTRAINT users_email_lowercase CHECK (email = lower(email));
