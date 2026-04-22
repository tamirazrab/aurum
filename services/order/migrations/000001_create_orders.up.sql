CREATE TABLE IF NOT EXISTS orders (
    id          BIGSERIAL        PRIMARY KEY,
    user_id     BIGINT           NOT NULL,
    total_price DOUBLE PRECISION NOT NULL,
    status      VARCHAR(50)      NOT NULL DEFAULT 'pending',
    created_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

CREATE TABLE IF NOT EXISTS order_items (
    id         BIGSERIAL        PRIMARY KEY,
    order_id   BIGINT           NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id BIGINT           NOT NULL,
    quantity   INTEGER          NOT NULL CHECK (quantity > 0),
    unit_price DOUBLE PRECISION NOT NULL CHECK (unit_price >= 0),
    created_at TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
