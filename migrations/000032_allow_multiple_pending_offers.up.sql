-- Allow any number of pending offers for the same request.
-- The customer chooses the best offer from the list.

DROP INDEX IF EXISTS idx_offers_one_pending_per_engineer_request;
