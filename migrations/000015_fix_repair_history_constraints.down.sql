-- Add back unique constraint on request_id (this may fail if there are multiple records)
ALTER TABLE repair_history ADD CONSTRAINT repair_history_request_id_key UNIQUE (request_id);
