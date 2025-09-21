-- Remove unique constraint on request_id to allow multiple repair histories per request
ALTER TABLE repair_history DROP CONSTRAINT IF EXISTS repair_history_request_id_key;
