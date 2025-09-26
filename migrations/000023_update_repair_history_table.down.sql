-- Revert repair_history table to original structure

-- Drop the updated table
DROP TABLE IF EXISTS repair_history CASCADE;

-- Drop the trigger function
DROP FUNCTION IF EXISTS update_repair_history_updated_at();

-- Recreate original repair_history table
CREATE TABLE repair_history (
    id BIGSERIAL PRIMARY KEY,
    machine_id BIGINT NOT NULL REFERENCES machines(id) ON DELETE RESTRICT,
    engineer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    request_id BIGINT NOT NULL REFERENCES requests(id) ON DELETE RESTRICT,
    problem_description TEXT NOT NULL,
    solution_description TEXT NOT NULL,
    result repair_result NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Ensure only one repair history per request
    UNIQUE(request_id)
);

-- Create indexes for better performance
CREATE INDEX idx_repair_history_machine_id ON repair_history(machine_id);
CREATE INDEX idx_repair_history_engineer_id ON repair_history(engineer_id);
CREATE INDEX idx_repair_history_request_id ON repair_history(request_id);
CREATE INDEX idx_repair_history_result ON repair_history(result);
CREATE INDEX idx_repair_history_created_at ON repair_history(created_at);

-- Create full-text search index for repair descriptions
CREATE INDEX idx_repair_history_search ON repair_history USING gin(
    to_tsvector('english', problem_description || ' ' || solution_description)
);
