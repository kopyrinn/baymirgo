-- Update repair_history table to match current entity structure

-- Drop existing table and recreate with new structure
DROP TABLE IF EXISTS repair_history CASCADE;

-- Create repair_history table with updated structure
CREATE TABLE repair_history (
    id BIGSERIAL PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES requests(id) ON DELETE RESTRICT,
    machine_id BIGINT NOT NULL REFERENCES machines(id) ON DELETE RESTRICT,
    engineer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    customer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    offer_id BIGINT REFERENCES offers(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'in_progress',
    priority VARCHAR(20) NOT NULL DEFAULT 'medium',
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE,
    estimated_duration INTEGER NOT NULL, -- in hours
    actual_duration INTEGER, -- in hours
    cost DECIMAL(10,2) NOT NULL DEFAULT 0,
    parts_used JSONB DEFAULT '[]'::jsonb,
    work_performed TEXT,
    issues TEXT,
    resolution TEXT,
    quality_rating INTEGER CHECK (quality_rating >= 1 AND quality_rating <= 5),
    customer_feedback TEXT,
    attachments JSONB DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Ensure only one repair history per request
    UNIQUE(request_id)
);

-- Create indexes for better performance
CREATE INDEX idx_repair_history_request_id ON repair_history(request_id);
CREATE INDEX idx_repair_history_machine_id ON repair_history(machine_id);
CREATE INDEX idx_repair_history_engineer_id ON repair_history(engineer_id);
CREATE INDEX idx_repair_history_customer_id ON repair_history(customer_id);
CREATE INDEX idx_repair_history_offer_id ON repair_history(offer_id);
CREATE INDEX idx_repair_history_status ON repair_history(status);
CREATE INDEX idx_repair_history_priority ON repair_history(priority);
CREATE INDEX idx_repair_history_created_at ON repair_history(created_at);

-- Create full-text search index for repair descriptions
CREATE INDEX idx_repair_history_search ON repair_history USING gin(
    to_tsvector('english', COALESCE(issues, '') || ' ' || COALESCE(resolution, '') || ' ' || COALESCE(work_performed, ''))
);

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_repair_history_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_repair_history_updated_at
    BEFORE UPDATE ON repair_history
    FOR EACH ROW
    EXECUTE FUNCTION update_repair_history_updated_at();
