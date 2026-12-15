-- +goose Up
-- dedup_key stays NULL for manual entries; UNIQUE allows any number of NULLs.
ALTER TABLE transactions
    ADD COLUMN dedup_key       TEXT,
    ADD COLUMN budget_excluded BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT uq_transactions_dedup_key UNIQUE (dedup_key);

-- +goose Down
ALTER TABLE transactions
    DROP CONSTRAINT uq_transactions_dedup_key;

ALTER TABLE transactions
    DROP COLUMN dedup_key,
    DROP COLUMN budget_excluded;
