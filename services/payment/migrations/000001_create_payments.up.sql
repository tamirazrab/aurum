CREATE TABLE IF NOT EXISTS payments (
    id                    BIGSERIAL        PRIMARY KEY,
    order_id              BIGINT           NOT NULL UNIQUE,
    user_id               BIGINT           NOT NULL,
    amount                DOUBLE PRECISION NOT NULL CHECK (amount >= 0),
    currency              VARCHAR(3)       NOT NULL DEFAULT 'usd',
    status                VARCHAR(50)      NOT NULL DEFAULT 'pending',
    stripe_session_id     VARCHAR(255),
    stripe_payment_intent VARCHAR(255),
    created_at            TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    paid_at               TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_user_id ON payments(user_id);
CREATE INDEX IF NOT EXISTS idx_payments_stripe_session ON payments(stripe_session_id);
