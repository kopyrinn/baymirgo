-- Create report_type enum
CREATE TYPE report_type AS ENUM (
    'requests', 'offers', 'repairs', 'machines', 'users', 'revenue', 'performance', 'custom'
);

-- Create report_status enum
CREATE TYPE report_status AS ENUM ('pending', 'processing', 'completed', 'failed', 'cancelled');

-- Create report_format enum
CREATE TYPE report_format AS ENUM ('json', 'csv', 'pdf', 'xlsx');

-- Create reports table
CREATE TABLE reports (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL CHECK (length(trim(name)) > 0),
    description TEXT CHECK (length(description) <= 1000),
    type report_type NOT NULL,
    status report_status NOT NULL DEFAULT 'pending',
    format report_format NOT NULL DEFAULT 'json',
    created_by BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    parameters TEXT CHECK (length(parameters) <= 5000),
    query TEXT CHECK (length(query) <= 10000),
    file_path VARCHAR(500),
    file_size BIGINT DEFAULT 0 CHECK (file_size >= 0),
    record_count BIGINT DEFAULT 0 CHECK (record_count >= 0),
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    error_msg TEXT CHECK (length(error_msg) <= 2000),
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX idx_reports_created_by ON reports(created_by);
CREATE INDEX idx_reports_type ON reports(type);
CREATE INDEX idx_reports_status ON reports(status);
CREATE INDEX idx_reports_format ON reports(format);
CREATE INDEX idx_reports_created_at ON reports(created_at);
CREATE INDEX idx_reports_started_at ON reports(started_at);
CREATE INDEX idx_reports_completed_at ON reports(completed_at);
CREATE INDEX idx_reports_expires_at ON reports(expires_at);

-- Create composite indexes for common queries
CREATE INDEX idx_reports_user_status ON reports(created_by, status, created_at);
CREATE INDEX idx_reports_user_type ON reports(created_by, type, created_at);
CREATE INDEX idx_reports_status_created ON reports(status, created_at);
CREATE INDEX idx_reports_type_created ON reports(type, created_at);
CREATE INDEX idx_reports_pending ON reports(status, created_at) WHERE status = 'pending';
CREATE INDEX idx_reports_processing ON reports(status, started_at) WHERE status = 'processing';
CREATE INDEX idx_reports_completed ON reports(status, completed_at) WHERE status = 'completed';

-- Create GIN indexes for full-text search
CREATE INDEX idx_reports_name_search ON reports USING gin(to_tsvector('english', name));
CREATE INDEX idx_reports_description_search ON reports USING gin(to_tsvector('english', description));

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_reports_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_reports_updated_at
    BEFORE UPDATE ON reports
    FOR EACH ROW
    EXECUTE FUNCTION update_reports_updated_at();

-- Add constraints for business rules
-- Ensure started_at is set when status is processing or completed
ALTER TABLE reports ADD CONSTRAINT reports_started_at_check 
CHECK (
    (status IN ('pending', 'cancelled', 'failed') AND started_at IS NULL) OR
    (status IN ('processing', 'completed') AND started_at IS NOT NULL)
);

-- Ensure completed_at is set when status is completed
ALTER TABLE reports ADD CONSTRAINT reports_completed_at_check 
CHECK (
    (status != 'completed' AND completed_at IS NULL) OR
    (status = 'completed' AND completed_at IS NOT NULL)
);

-- Ensure file_path is set when status is completed
ALTER TABLE reports ADD CONSTRAINT reports_file_path_check
CHECK (
    (status != 'completed') OR
    (status = 'completed' AND file_path IS NOT NULL AND length(trim(file_path)) > 0)
);

-- Ensure completed_at is after started_at
ALTER TABLE reports ADD CONSTRAINT reports_completion_time_check 
CHECK (completed_at IS NULL OR started_at IS NULL OR completed_at >= started_at);

-- Ensure expires_at is in the future when set
ALTER TABLE reports ADD CONSTRAINT reports_expires_at_check 
CHECK (expires_at IS NULL OR expires_at > created_at);

-- Add default parameters as empty JSON object
ALTER TABLE reports ALTER COLUMN parameters SET DEFAULT '{}';

-- Add default query as empty string
ALTER TABLE reports ALTER COLUMN query SET DEFAULT '';

-- Add default error_msg as empty string
ALTER TABLE reports ALTER COLUMN error_msg SET DEFAULT '';
