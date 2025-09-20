-- Drop requests table and related objects
DROP TRIGGER IF EXISTS update_requests_updated_at ON requests;
DROP TABLE IF EXISTS requests;