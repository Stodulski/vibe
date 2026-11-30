-- +goose Up

SET LOCAL lock_timeout = '3s';

-- ============================================================================
-- VOIDING A COUNTER CHECKOUT THAT COLLECTED A BOOKING BALANCE
-- ============================================================================
-- Until now a checkout that collected a booking balance could not be undone: the
-- payment had no reversal and bookings.collection_status could never return to
-- 'unpaid'. The owner may now void such a checkout while the cash session it was
-- collected in is still open (internal/sales/store.Store.Void).
--
--   * payments.status gains 'voided': the payment never counts as money received
--     anywhere. It is deliberately in none of the "counted" lists (reporting's
--     countedPaymentStatuses, paymentstatus.CollectedStatuses, ReceivedMoney), so
--     a till's expected cash, the reports and the stats drop it without any
--     expense movement being written (which would subtract the amount twice). The
--     value is used by later transactions only: ALTER TYPE ... ADD VALUE inside a
--     transaction is fine on PostgreSQL 12+, as in 002_counter_payment_methods.sql.
--   * checkouts gets voided_at / voided_by, the same pair sales carries, so a
--     balance-only checkout (which has no sales row) shows as voided in the list.
--   * sale_booking_payments.collection_before records what the booking's
--     collection_status was before the checkout collected its balance ('unpaid'
--     or 'deposit_paid'), written by the checkout itself. A booking with a
--     deposit does not always have a payment row (an owner may state a deposit
--     taken at the counter without naming a method), so the status before cannot
--     be rebuilt from payments; the void restores this value. NULL for the rows
--     written before this migration, which the void derives from the booking's
--     other payments.
--   * bookings_forbid_status_reversal keeps forbidding collection_status going
--     back to 'unpaid' EXCEPT in a transaction that says it is reverting a
--     collection: SET LOCAL app.allow_collection_reversal = 'on', which only the
--     void transaction sets, around its one UPDATE. Every other writer stays
--     refused.
ALTER TYPE payment_status ADD VALUE IF NOT EXISTS 'voided';

ALTER TABLE checkouts
    ADD COLUMN voided_at timestamptz,
    ADD COLUMN voided_by uuid,
    ADD CONSTRAINT checkouts_voided_by_fkey FOREIGN KEY (voided_by) REFERENCES users (id),
    ADD CONSTRAINT checkouts_voided_pair CHECK ((voided_at IS NULL) = (voided_by IS NULL));

-- 047's definition, with the one exception in the collection_status check.
ALTER TABLE sale_booking_payments
    ADD COLUMN collection_before text,
    ADD CONSTRAINT sale_booking_payments_collection_before_check
        CHECK (collection_before IS NULL OR collection_before IN ('unpaid', 'deposit_paid'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION bookings_forbid_status_reversal() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public
AS $$
BEGIN
    IF OLD.status IN ('cancelled', 'completed', 'no_show')
       AND NEW.status IN ('pending', 'confirmed')
       AND NOT (
           OLD.status = 'cancelled'
           AND NEW.status = 'confirmed'
           AND OLD.collection_status = 'unpaid'
           AND NEW.collection_status <> 'unpaid'
           AND OLD.refund_status = 'none'
           AND OLD.refund_intent_at IS NULL
           AND EXISTS (SELECT 1 FROM booking_hold_expiries e
                       WHERE e.booking_id = OLD.id AND e.cause = 'expired')
       ) THEN
        RAISE EXCEPTION
            'booking %: status cannot return to % from the terminal status %',
            OLD.id, NEW.status, OLD.status
            USING ERRCODE = '23514',
                  CONSTRAINT = 'bookings_status_no_terminal_reentry';
    END IF;

    IF OLD.collection_status <> 'unpaid' AND NEW.collection_status = 'unpaid'
       AND coalesce(current_setting('app.allow_collection_reversal', true), '') <> 'on' THEN
        RAISE EXCEPTION
            'booking %: collection_status cannot return to unpaid from %',
            OLD.id, OLD.collection_status
            USING ERRCODE = '23514',
                  CONSTRAINT = 'bookings_collection_status_no_return_to_unpaid';
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose Down

SET LOCAL lock_timeout = '3s';

-- Voided payments and checkouts keep their rows. The enum value stays (PostgreSQL
-- cannot drop one), and a payment is NOT turned back into 'fully_paid': that would
-- make its money count again while the bookings it was reversed on still owe it,
-- and a data change under FORCE ROW LEVEL SECURITY without app.bypass_tenant would
-- silently touch nothing anyway. Rolling back past the void means fixing those rows
-- by hand. The checkouts lose their voided mark, and the bookings stay as the void
-- left them.

ALTER TABLE sale_booking_payments
    DROP CONSTRAINT sale_booking_payments_collection_before_check,
    DROP COLUMN collection_before;

ALTER TABLE checkouts
    DROP CONSTRAINT checkouts_voided_pair,
    DROP CONSTRAINT checkouts_voided_by_fkey,
    DROP COLUMN voided_by,
    DROP COLUMN voided_at;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION bookings_forbid_status_reversal() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public
AS $$
BEGIN
    IF OLD.status IN ('cancelled', 'completed', 'no_show')
       AND NEW.status IN ('pending', 'confirmed')
       AND NOT (
           OLD.status = 'cancelled'
           AND NEW.status = 'confirmed'
           AND OLD.collection_status = 'unpaid'
           AND NEW.collection_status <> 'unpaid'
           AND OLD.refund_status = 'none'
           AND OLD.refund_intent_at IS NULL
           AND EXISTS (SELECT 1 FROM booking_hold_expiries e
                       WHERE e.booking_id = OLD.id AND e.cause = 'expired')
       ) THEN
        RAISE EXCEPTION
            'booking %: status cannot return to % from the terminal status %',
            OLD.id, NEW.status, OLD.status
            USING ERRCODE = '23514',
                  CONSTRAINT = 'bookings_status_no_terminal_reentry';
    END IF;

    IF OLD.collection_status <> 'unpaid' AND NEW.collection_status = 'unpaid' THEN
        RAISE EXCEPTION
            'booking %: collection_status cannot return to unpaid from %',
            OLD.id, OLD.collection_status
            USING ERRCODE = '23514',
                  CONSTRAINT = 'bookings_collection_status_no_return_to_unpaid';
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd
