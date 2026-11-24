-- Placeholder: assignment tables arrive in Gate 3. Contiguous goose versions
-- require this slot (db/db_test.go); body deferred so IMPLEMENTATION_PLAN §5.3
-- numbering stays aligned (assignments = 00009).

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

COMMENT ON SCHEMA app IS
    'OpsGrid app schema; assignments (00009 body) deferred to Gate 3';

-- +goose Down
SELECT 1;
