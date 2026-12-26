CREATE TABLE IF NOT EXISTS products (
  id            BIGSERIAL PRIMARY KEY,
  name          TEXT NOT NULL,
  brand         TEXT NOT NULL DEFAULT '',
  type          TEXT NOT NULL DEFAULT 'other',
  color         TEXT NOT NULL DEFAULT '',
  scent         TEXT NOT NULL DEFAULT '',
  barcode       TEXT NOT NULL DEFAULT '',
  ingredients   TEXT NOT NULL DEFAULT '',
  notes         TEXT NOT NULL DEFAULT '',
  status        TEXT NOT NULL DEFAULT 'have' CHECK (status IN ('have','want')),
  rating        INT  NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
  claimed_hours NUMERIC NOT NULL DEFAULT 0 CHECK (claimed_hours >= 0),
  details       JSONB NOT NULL DEFAULT '{}',  -- extra fields that depend on type
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS photos (
  id           BIGSERIAL PRIMARY KEY,
  product_id   BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  content_type TEXT NOT NULL,
  data         BYTEA NOT NULL
);

CREATE TABLE IF NOT EXISTS wear_logs (
  id           BIGSERIAL PRIMARY KEY,
  product_id   BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  worn_on      DATE NOT NULL DEFAULT CURRENT_DATE,
  hours_lasted NUMERIC NOT NULL CHECK (hours_lasted >= 0),
  note         TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS looks (
  id          BIGSERIAL PRIMARY KEY,
  name        TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS look_products (
  look_id    BIGINT NOT NULL REFERENCES looks(id) ON DELETE CASCADE,
  product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  step       INT NOT NULL,
  PRIMARY KEY (look_id, product_id)
);

-- Added with logins. These run on every start and are safe to repeat,
-- so a database made by the earlier version upgrades without losing anything.
CREATE TABLE IF NOT EXISTS users (
  id            BIGSERIAL PRIMARY KEY,
  username      TEXT NOT NULL UNIQUE,
  password_salt BYTEA NOT NULL,
  password_hash BYTEA NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
  token_hash BYTEA PRIMARY KEY,
  user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE products ADD COLUMN IF NOT EXISTS subtype TEXT NOT NULL DEFAULT '';
ALTER TABLE products ADD COLUMN IF NOT EXISTS url TEXT NOT NULL DEFAULT '';
ALTER TABLE products ADD COLUMN IF NOT EXISTS user_id BIGINT REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE looks    ADD COLUMN IF NOT EXISTS user_id BIGINT REFERENCES users(id) ON DELETE CASCADE;
