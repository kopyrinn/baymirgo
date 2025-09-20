-- Drop offers table and related objects
DROP TRIGGER IF EXISTS update_offers_updated_at ON offers;
DROP TABLE IF EXISTS offers;