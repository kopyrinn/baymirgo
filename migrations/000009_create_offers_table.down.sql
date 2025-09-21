-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_offers_updated_at ON offers;
DROP FUNCTION IF EXISTS update_offers_updated_at();

-- Drop table and enum
DROP TABLE IF EXISTS offers;
DROP TYPE IF EXISTS offer_status;
