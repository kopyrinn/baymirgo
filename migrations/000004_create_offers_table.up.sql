-- Create offers table
CREATE TABLE offers (
    id BIGSERIAL PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    engineer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    price DECIMAL(10,2) NOT NULL CHECK (price > 0),
    comment TEXT,
    status offer_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Ensure engineer can only make one offer per request
    UNIQUE(request_id, engineer_id)
);

-- Create indexes for better performance
CREATE INDEX idx_offers_request_id ON offers(request_id);
CREATE INDEX idx_offers_engineer_id ON offers(engineer_id);
CREATE INDEX idx_offers_status ON offers(status);
CREATE INDEX idx_offers_created_at ON offers(created_at);
CREATE INDEX idx_offers_price ON offers(price);

-- Create trigger to update updated_at column
CREATE TRIGGER update_offers_updated_at
    BEFORE UPDATE ON offers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();