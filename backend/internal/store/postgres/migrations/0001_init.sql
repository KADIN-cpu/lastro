CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL CHECK (role IN ('operator', 'manager', 'admin')),
    active        BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE suppliers (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         TEXT        NOT NULL,
    cnpj         CHAR(14)    NOT NULL UNIQUE,
    email        TEXT        NOT NULL DEFAULT '',
    phone        TEXT        NOT NULL DEFAULT '',
    contact_name TEXT        NOT NULL DEFAULT '',
    lead_days    INTEGER     NOT NULL DEFAULT 7 CHECK (lead_days BETWEEN 0 AND 365),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE products (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sku         TEXT        NOT NULL UNIQUE,
    name        TEXT        NOT NULL,
    category    TEXT        NOT NULL,
    unit        TEXT        NOT NULL,
    quantity    INTEGER     NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    min_stock   INTEGER     NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
    cost_cents  BIGINT      NOT NULL DEFAULT 0 CHECK (cost_cents >= 0),
    supplier_id BIGINT      REFERENCES suppliers (id) ON DELETE SET NULL,
    active      BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX products_category_idx ON products (category);

CREATE TABLE purchase_orders (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        TEXT        UNIQUE,
    supplier_id BIGINT      NOT NULL REFERENCES suppliers (id),
    status      TEXT        NOT NULL DEFAULT 'draft'
                CHECK (status IN ('draft', 'submitted', 'approved', 'received', 'cancelled')),
    notes       TEXT        NOT NULL DEFAULT '',
    expected_at DATE,
    created_by  BIGINT      NOT NULL REFERENCES users (id),
    approved_by BIGINT      REFERENCES users (id),
    approved_at TIMESTAMPTZ,
    received_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX purchase_orders_status_idx ON purchase_orders (status);

CREATE TABLE purchase_order_items (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id        BIGINT  NOT NULL REFERENCES purchase_orders (id) ON DELETE CASCADE,
    product_id      BIGINT  NOT NULL REFERENCES products (id),
    quantity        INTEGER NOT NULL CHECK (quantity > 0),
    unit_cost_cents BIGINT  NOT NULL CHECK (unit_cost_cents >= 0),
    UNIQUE (order_id, product_id)
);

CREATE TABLE stock_movements (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id        BIGINT      NOT NULL REFERENCES products (id),
    type              TEXT        NOT NULL CHECK (type IN ('in', 'out', 'adjust')),
    delta             INTEGER     NOT NULL,
    balance_after     INTEGER     NOT NULL CHECK (balance_after >= 0),
    reason            TEXT        NOT NULL DEFAULT '',
    purchase_order_id BIGINT      REFERENCES purchase_orders (id),
    user_id           BIGINT      NOT NULL REFERENCES users (id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX stock_movements_product_idx ON stock_movements (product_id, created_at DESC);
CREATE INDEX stock_movements_created_idx ON stock_movements (created_at DESC);

CREATE TABLE audit_logs (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT      REFERENCES users (id),
    action     TEXT        NOT NULL,
    entity     TEXT        NOT NULL,
    entity_id  BIGINT      NOT NULL,
    detail     JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_logs_created_idx ON audit_logs (created_at DESC);
