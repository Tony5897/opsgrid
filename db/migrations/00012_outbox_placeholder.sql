-- Placeholder: outbox arrives in Gate 6 as 00012. Contiguous goose versions
-- require this slot before 00013 idempotency (db/db_test.go).

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

COMMENT ON SCHEMA app IS
    'OpsGrid app schema; outbox (00012 body) deferred to Gate 6';

-- +goose Down
SELECT 1;
