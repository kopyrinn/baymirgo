-- Create machines table
CREATE TABLE machines (
    id BIGSERIAL PRIMARY KEY,
    manufacturer VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    model VARCHAR(255) NOT NULL,
    year INTEGER NOT NULL CHECK (year > 1900 AND year <= EXTRACT(YEAR FROM CURRENT_DATE) + 1),
    description TEXT,
    serial_number VARCHAR(255) UNIQUE NOT NULL,
    attachments JSONB DEFAULT '[]'::jsonb,
    archived BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX idx_machines_manufacturer ON machines(manufacturer);
CREATE INDEX idx_machines_model ON machines(model);
CREATE INDEX idx_machines_year ON machines(year);
CREATE INDEX idx_machines_serial_number ON machines(serial_number);
CREATE INDEX idx_machines_archived ON machines(archived);
CREATE INDEX idx_machines_created_at ON machines(created_at);

-- Create full-text search index for searching
CREATE INDEX idx_machines_search ON machines USING gin(
    to_tsvector('english', manufacturer || ' ' || model || ' ' || COALESCE(description, ''))
);

-- Create trigger to update updated_at column
CREATE TRIGGER update_machines_updated_at
    BEFORE UPDATE ON machines
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();