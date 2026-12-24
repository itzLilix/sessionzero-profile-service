-- Fails if two accounts differ only by letter case: resolve those by hand first.
ALTER TABLE users
DROP CONSTRAINT users_username_key,
DROP CONSTRAINT users_email_key;

CREATE UNIQUE INDEX users_username_lower_key ON users (lower(username));
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));
