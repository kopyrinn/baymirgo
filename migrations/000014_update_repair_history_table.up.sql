-- Update repair_history table structure to match new requirements

-- First, drop the old repair_result enum and add new columns
DROP TYPE IF EXISTS repair_result CASCADE;

-- Add new columns
ALTER TABLE repair_history 
ADD COLUMN customer_id BIGINT,
ADD COLUMN offer_id BIGINT,
ADD COLUMN title VARCHAR(200),
ADD COLUMN description TEXT,
ADD COLUMN status repair_status DEFAULT 'in_progress',
ADD COLUMN priority repair_priority DEFAULT 'medium',
ADD COLUMN start_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN end_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN estimated_duration INTEGER,
ADD COLUMN actual_duration INTEGER,
ADD COLUMN cost DECIMAL(10,2) DEFAULT 0.00,
ADD COLUMN parts_used JSONB DEFAULT '[]'::jsonb,
ADD COLUMN work_performed TEXT,
ADD COLUMN issues TEXT,
ADD COLUMN resolution TEXT,
ADD COLUMN quality_rating INTEGER,
ADD COLUMN customer_feedback TEXT,
ADD COLUMN attachments JSONB DEFAULT '[]'::jsonb,
ADD COLUMN updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

-- Update existing data with default values
UPDATE repair_history SET
    customer_id = 1, -- Default customer ID, should be updated based on business logic
    title = COALESCE(SUBSTRING(problem_description, 1, 200), 'Repair Work'),
    description = problem_description,
    work_performed = solution_description,
    start_date = created_at,
    estimated_duration = 8, -- Default 8 hours
    cost = 0.00,
    status = 'completed'::repair_status, -- Default to completed since old records are done
    priority = 'medium'::repair_priority,
    updated_at = created_at
WHERE customer_id IS NULL;

-- Make required columns NOT NULL
ALTER TABLE repair_history 
ALTER COLUMN customer_id SET NOT NULL,
ALTER COLUMN title SET NOT NULL,
ALTER COLUMN status SET NOT NULL,
ALTER COLUMN priority SET NOT NULL,
ALTER COLUMN start_date SET NOT NULL,
ALTER COLUMN estimated_duration SET NOT NULL,
ALTER COLUMN cost SET NOT NULL,
ALTER COLUMN updated_at SET NOT NULL;

-- Add foreign key constraints
ALTER TABLE repair_history 
ADD CONSTRAINT fk_repair_history_customer FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE CASCADE,
ADD CONSTRAINT fk_repair_history_offer FOREIGN KEY (offer_id) REFERENCES offers(id) ON DELETE SET NULL;

-- Add check constraints
ALTER TABLE repair_history 
ADD CONSTRAINT repair_history_title_check CHECK (length(trim(title)) > 0),
ADD CONSTRAINT repair_history_description_check CHECK (length(description) <= 2000),
ADD CONSTRAINT repair_history_estimated_duration_check CHECK (estimated_duration > 0),
ADD CONSTRAINT repair_history_actual_duration_check CHECK (actual_duration > 0),
ADD CONSTRAINT repair_history_cost_check CHECK (cost >= 0),
ADD CONSTRAINT repair_history_work_performed_check CHECK (length(work_performed) <= 5000),
ADD CONSTRAINT repair_history_issues_check CHECK (length(issues) <= 2000),
ADD CONSTRAINT repair_history_resolution_check CHECK (length(resolution) <= 2000),
ADD CONSTRAINT repair_history_quality_rating_check CHECK (quality_rating >= 1 AND quality_rating <= 5),
ADD CONSTRAINT repair_history_customer_feedback_check CHECK (length(customer_feedback) <= 1000);

-- Create missing indexes
CREATE INDEX IF NOT EXISTS idx_repair_history_customer_id ON repair_history(customer_id);
CREATE INDEX IF NOT EXISTS idx_repair_history_offer_id ON repair_history(offer_id);
CREATE INDEX IF NOT EXISTS idx_repair_history_status ON repair_history(status);
CREATE INDEX IF NOT EXISTS idx_repair_history_priority ON repair_history(priority);
CREATE INDEX IF NOT EXISTS idx_repair_history_start_date ON repair_history(start_date);
CREATE INDEX IF NOT EXISTS idx_repair_history_end_date ON repair_history(end_date);
CREATE INDEX IF NOT EXISTS idx_repair_history_cost ON repair_history(cost);
CREATE INDEX IF NOT EXISTS idx_repair_history_quality_rating ON repair_history(quality_rating);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_repair_history_engineer_status ON repair_history(engineer_id, status, start_date);
CREATE INDEX IF NOT EXISTS idx_repair_history_customer_status ON repair_history(customer_id, status, start_date);
CREATE INDEX IF NOT EXISTS idx_repair_history_machine_date ON repair_history(machine_id, start_date DESC);

-- Create full-text search indexes
CREATE INDEX IF NOT EXISTS idx_repair_history_title_search ON repair_history USING gin(to_tsvector('english', title));
CREATE INDEX IF NOT EXISTS idx_repair_history_description_search ON repair_history USING gin(to_tsvector('english', description));
CREATE INDEX IF NOT EXISTS idx_repair_history_work_performed_search ON repair_history USING gin(to_tsvector('english', work_performed));

-- Add business logic constraints
ALTER TABLE repair_history ADD CONSTRAINT repair_history_date_check 
CHECK (end_date IS NULL OR end_date >= start_date);

ALTER TABLE repair_history ADD CONSTRAINT repair_history_completed_end_date_check 
CHECK ((status != 'completed') OR (status = 'completed' AND end_date IS NOT NULL));

-- Drop old columns (after data migration)
ALTER TABLE repair_history 
DROP COLUMN IF EXISTS problem_description,
DROP COLUMN IF EXISTS solution_description,
DROP COLUMN IF EXISTS result;
