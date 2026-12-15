-- +goose Up
CREATE TABLE accounts (
    id              BIGSERIAL     PRIMARY KEY,
    name            TEXT          NOT NULL UNIQUE,
    type            TEXT          NOT NULL,
    currency        TEXT          NOT NULL DEFAULT 'RSD',
    opening_balance NUMERIC(12,2) NOT NULL DEFAULT 0,
    opening_date    DATE          NOT NULL,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT chk_account_type     CHECK (type IN ('card', 'cash', 'savings')),
    CONSTRAINT chk_account_currency CHECK (currency ~ '^[A-Z]{3}$')
);

COMMENT ON COLUMN accounts.opening_date IS 'Date the opening_balance refers to';

-- +goose Down
DROP TABLE IF EXISTS accounts;
