-- Create repair_status enum
CREATE TYPE repair_status AS ENUM ('in_progress', 'completed', 'failed', 'cancelled');

-- Create repair_priority enum
CREATE TYPE repair_priority AS ENUM ('low', 'medium', 'high', 'critical');

-- Create repair_history table
CREATE TABLE repair_history (
    id BIGSERIAL PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    machine_id BIGINT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
    engineer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    customer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    offer_id BIGINT REFERENCES offers(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL CHECK (length(trim(title)) > 0),
    description TEXT CHECK (length(description) <= 2000),
    status repair_status NOT NULL DEFAULT 'in_progress',
    priority repair_priority NOT NULL DEFAULT 'medium',
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE,
    estimated_duration INTEGER NOT NULL CHECK (estimated_duration > 0),
    actual_duration INTEGER CHECK (actual_duration > 0),
    cost DECIMAL(10,2) NOT NULL DEFAULT 0.00 CHECK (cost >= 0),
    parts_used JSONB DEFAULT '[]'::jsonb,
    work_performed TEXT CHECK (length(work_performed) <= 5000),
    issues TEXT CHECK (length(issues) <= 2000),
    resolution TEXT CHECK (length(resolution) <= 2000),
    quality_rating INTEGER CHECK (quality_rating >= 1 AND quality_rating <= 5),
    customer_feedback TEXT CHECK (length(customer_feedback) <= 1000),
    attachments JSONB DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX idx_repair_history_request_id ON repair_history(request_id);
CREATE INDEX idx_repair_history_machine_id ON repair_history(machine_id);
CREATE INDEX idx_repair_history_engineer_id ON repair_history(engineer_id);
CREATE INDEX idx_repair_history_customer_id ON repair_history(customer_id);
CREATE INDEX idx_repair_history_offer_id ON repair_history(offer_id);
CREATE INDEX idx_repair_history_status ON repair_history(status);
CREATE INDEX idx_repair_history_priority ON repair_history(priority);
CREATE INDEX idx_repair_history_start_date ON repair_history(start_date);
CREATE INDEX idx_repair_history_end_date ON repair_history(end_date);
CREATE INDEX idx_repair_history_cost ON repair_history(cost);
CREATE INDEX idx_repair_history_quality_rating ON repair_history(quality_rating);
CREATE INDEX idx_repair_history_created_at ON repair_history(created_at);

-- Create composite indexes for common queries
CREATE INDEX idx_repair_history_engineer_status ON repair_history(engineer_id, status, start_date);
CREATE INDEX idx_repair_history_customer_status ON repair_history(customer_id, status, start_date);
CREATE INDEX idx_repair_history_machine_date ON repair_history(machine_id, start_date DESC);

-- Create full-text search indexes
CREATE INDEX idx_repair_history_title_search ON repair_history USING gin(to_tsvector('english', title));
CREATE INDEX idx_repair_history_description_search ON repair_history USING gin(to_tsvector('english', description));
CREATE INDEX idx_repair_history_work_performed_search ON repair_history USING gin(to_tsvector('english', work_performed));

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_repair_history_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_repair_history_updated_at
    BEFORE UPDATE ON repair_history
    FOR EACH ROW
    EXECUTE FUNCTION update_repair_history_updated_at();

-- Add constraint to ensure end_date is after start_date
ALTER TABLE repair_history ADD CONSTRAINT repair_history_date_check 
CHECK (end_date IS NULL OR end_date >= start_date);

-- Add constraint to ensure completed repairs have end_date
ALTER TABLE repair_history ADD CONSTRAINT repair_history_completed_end_date_check 
CHECK ((status != 'completed') OR (status = 'completed' AND end_date IS NOT NULL));

-- Add constraint to ensure quality_rating is only set for completed repairs
ALTER TABLE repair_history ADD CONSTRAINT repair_history_quality_rating_check 
CHECK ((quality_rating IS NULL) OR (status = 'completed' AND quality_rating IS NOT NULL));

-- Add constraint to ensure actual_duration is only set when repair is completed or failed
ALTER TABLE repair_history ADD CONSTRAINT repair_history_actual_duration_check 
CHECK ((actual_duration IS NULL) OR (status IN ('completed', 'failed') AND actual_duration IS NOT NULL));
