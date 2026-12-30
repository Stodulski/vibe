-- +goose Up

SET LOCAL lock_timeout = '3s';

-- ============================================================================
-- CHECKOUT REQUESTS — which counter checkout each Idempotency-Key recorded.
--
-- The Redis record behind the Idempotency-Key header is lost when Redis is
-- unreachable, and dropped when the answer was a 5xx, even one that followed
-- the commit. A retry then ran the checkout again and charged the same products
-- twice. This row is written in the checkout's own transaction, so it exists
-- exactly when the checkout does, and a retry reads what was recorded instead.
--
-- fingerprint identifies what was asked for: the same key with another cart is
-- a caller's mistake, not a retry. sale_id is the sale, when products were sold;
-- checkout_id the checkout, when balances were collected; at least one is set.
--
-- Tenant-scoped like every table in 001_init.sql's ACCESS section.
CREATE TABLE checkout_requests (
    complex_id      UUID NOT NULL,
    idempotency_key TEXT NOT NULL,
    fingerprint     TEXT NOT NULL,
    sale_id         UUID,
    checkout_id     UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT checkout_requests_pkey PRIMARY KEY (complex_id, idempotency_key),
    CONSTRAINT checkout_requests_complex_id_fkey
        FOREIGN KEY (complex_id) REFERENCES complexes (id) ON DELETE CASCADE,
    CONSTRAINT checkout_requests_sale_in_same_complex
        FOREIGN KEY (sale_id, complex_id) REFERENCES sales (id, complex_id),
    CONSTRAINT checkout_requests_checkout_in_same_complex
        FOREIGN KEY (checkout_id, complex_id) REFERENCES checkouts (id, complex_id),
    CONSTRAINT checkout_requests_records_something
        CHECK (sale_id IS NOT NULL OR checkout_id IS NOT NULL)
);

ALTER TABLE checkout_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE checkout_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON checkout_requests
    USING (complex_id = nullif(current_setting('app.complex_id', true), '')::uuid)
    WITH CHECK (complex_id = nullif(current_setting('app.complex_id', true), '')::uuid);
CREATE POLICY tenant_bypass ON checkout_requests
    USING (current_setting('app.bypass_tenant', true) = 'on')
    WITH CHECK (current_setting('app.bypass_tenant', true) = 'on');

-- +goose Down

SET LOCAL lock_timeout = '3s';

DROP TABLE checkout_requests;
