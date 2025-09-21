-- Create file_type enum
CREATE TYPE file_type AS ENUM ('image', 'document', 'video', 'audio', 'archive', 'other');

-- Create file_status enum
CREATE TYPE file_status AS ENUM ('uploading', 'active', 'deleted', 'corrupted');

-- Create files table
CREATE TABLE files (
    id BIGSERIAL PRIMARY KEY,
    original_name VARCHAR(255) NOT NULL CHECK (length(trim(original_name)) > 0),
    storage_name VARCHAR(255) NOT NULL UNIQUE CHECK (length(trim(storage_name)) > 0),
    storage_path VARCHAR(500) NOT NULL CHECK (length(trim(storage_path)) > 0),
    mime_type VARCHAR(100) NOT NULL CHECK (length(trim(mime_type)) > 0),
    file_type file_type NOT NULL,
    size BIGINT NOT NULL CHECK (size >= 0 AND size <= 104857600), -- 100MB limit
    status file_status NOT NULL DEFAULT 'uploading',
    uploader_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entity_type VARCHAR(50) NOT NULL CHECK (length(trim(entity_type)) > 0),
    entity_id BIGINT,
    description TEXT CHECK (length(description) <= 1000),
    tags JSONB DEFAULT '[]'::jsonb,
    metadata TEXT CHECK (length(metadata) <= 2000),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX idx_files_uploader_id ON files(uploader_id);
CREATE INDEX idx_files_entity_type ON files(entity_type);
CREATE INDEX idx_files_entity_id ON files(entity_id);
CREATE INDEX idx_files_entity_type_id ON files(entity_type, entity_id);
CREATE INDEX idx_files_file_type ON files(file_type);
CREATE INDEX idx_files_status ON files(status);
CREATE INDEX idx_files_mime_type ON files(mime_type);
CREATE INDEX idx_files_size ON files(size);
CREATE INDEX idx_files_created_at ON files(created_at);
CREATE INDEX idx_files_storage_name ON files(storage_name);

-- Create composite indexes for common queries
CREATE INDEX idx_files_uploader_status ON files(uploader_id, status, created_at);
CREATE INDEX idx_files_entity_status ON files(entity_type, entity_id, status, created_at);
CREATE INDEX idx_files_type_status ON files(file_type, status, created_at);

-- Create GIN indexes for JSON fields and full-text search
CREATE INDEX idx_files_tags ON files USING gin(tags);
CREATE INDEX idx_files_name_search ON files USING gin(to_tsvector('english', original_name));
CREATE INDEX idx_files_description_search ON files USING gin(to_tsvector('english', description));

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_files_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_files_updated_at
    BEFORE UPDATE ON files
    FOR EACH ROW
    EXECUTE FUNCTION update_files_updated_at();

-- Add constraints for entity relationships (optional foreign keys)
-- Note: We don't add strict foreign key constraints here because entity_type can reference different tables
-- This allows flexibility but requires application-level validation

-- Add check constraint for valid entity types
ALTER TABLE files ADD CONSTRAINT files_entity_type_check 
CHECK (entity_type IN ('machine', 'request', 'offer', 'repair_history', 'message', 'user', 'system'));

-- Add constraint to ensure entity_id is provided for most entity types
ALTER TABLE files ADD CONSTRAINT files_entity_id_check 
CHECK ((entity_type = 'system' AND entity_id IS NULL) OR (entity_type != 'system' AND entity_id IS NOT NULL));
