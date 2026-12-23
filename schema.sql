DROP TABLE IF EXISTS products;

CREATE TABLE products (
    owner VARCHAR(32) NOT NULL,
    source VARCHAR(32) NOT NULL,
    product_code VARCHAR(64) NOT NULL,
    target_url TEXT NOT NULL,
    name TEXT NOT NULL,
    origin_price INTEGER NOT NULL,
    current_price INTEGER NOT NULL,
    image_url TEXT NOT NULL,
    is_delisted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (owner, source, product_code)
);