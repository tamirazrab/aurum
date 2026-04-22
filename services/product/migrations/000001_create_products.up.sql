CREATE TABLE IF NOT EXISTS products (
    id          BIGSERIAL        PRIMARY KEY,
    name        VARCHAR(200)     NOT NULL,
    description TEXT,
    price       DOUBLE PRECISION NOT NULL CHECK (price >= 0),
    stock       INTEGER          NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);
CREATE INDEX IF NOT EXISTS idx_products_price ON products(price);
