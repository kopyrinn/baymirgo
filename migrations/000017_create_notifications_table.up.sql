-- Create notification_type enum
CREATE TYPE notification_type AS ENUM (
    'info', 'warning', 'error', 'success', 'request', 'offer', 'message', 'repair', 'system'
);

-- Create notification_status enum
CREATE TYPE notification_status AS ENUM ('unread', 'read', 'hidden');

-- Create notification_priority enum
CREATE TYPE notification_priority AS ENUM ('low', 'normal', 'high', 'critical');

-- Create notifications table
CREATE TABLE notifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type notification_type NOT NULL,
    status notification_status NOT NULL DEFAULT 'unread',
    priority notification_priority NOT NULL DEFAULT 'normal',
    title VARCHAR(200) NOT NULL CHECK (length(trim(title)) > 0),
    message TEXT NOT NULL CHECK (length(trim(message)) > 0 AND length(message) <= 1000),
    entity_type VARCHAR(50) NOT NULL CHECK (length(trim(entity_type)) > 0),
    entity_id BIGINT,
    action_url VARCHAR(500),
    action_text VARCHAR(100),
    metadata TEXT CHECK (length(metadata) <= 2000),
    expires_at TIMESTAMP WITH TIME ZONE,
    read_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_status ON notifications(status);
CREATE INDEX idx_notifications_priority ON notifications(priority);
CREATE INDEX idx_notifications_entity_type ON notifications(entity_type);
CREATE INDEX idx_notifications_entity_id ON notifications(entity_id);
CREATE INDEX idx_notifications_entity_type_id ON notifications(entity_type, entity_id);
CREATE INDEX idx_notifications_created_at ON notifications(created_at);
CREATE INDEX idx_notifications_expires_at ON notifications(expires_at);
CREATE INDEX idx_notifications_read_at ON notifications(read_at);

-- Create composite indexes for common queries
CREATE INDEX idx_notifications_user_status ON notifications(user_id, status, created_at);
CREATE INDEX idx_notifications_user_unread ON notifications(user_id, status, priority, created_at) WHERE status = 'unread';
CREATE INDEX idx_notifications_user_type ON notifications(user_id, type, created_at);
CREATE INDEX idx_notifications_priority_created ON notifications(priority, created_at);
-- Note: Removed partial index with NOW() function as it's not immutable
-- CREATE INDEX idx_notifications_active ON notifications(user_id, created_at) WHERE (expires_at IS NULL OR expires_at > NOW());

-- Create GIN indexes for full-text search
CREATE INDEX idx_notifications_title_search ON notifications USING gin(to_tsvector('english', title));
CREATE INDEX idx_notifications_message_search ON notifications USING gin(to_tsvector('english', message));

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_notifications_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_notifications_updated_at
    BEFORE UPDATE ON notifications
    FOR EACH ROW
    EXECUTE FUNCTION update_notifications_updated_at();

-- Add constraints for entity relationships
-- Note: We don't add strict foreign key constraints here because entity_type can reference different tables
-- This allows flexibility but requires application-level validation

-- Add check constraint for valid entity types
ALTER TABLE notifications ADD CONSTRAINT notifications_entity_type_check 
CHECK (entity_type IN ('user', 'machine', 'request', 'offer', 'repair_history', 'message', 'file', 'system'));

-- Add constraint to ensure entity_id is provided for most entity types
ALTER TABLE notifications ADD CONSTRAINT notifications_entity_id_check 
CHECK ((entity_type = 'system' AND entity_id IS NULL) OR (entity_type != 'system' AND entity_id IS NOT NULL));

-- Add constraint for expires_at to be in the future when set
ALTER TABLE notifications ADD CONSTRAINT notifications_expires_at_check 
CHECK (expires_at IS NULL OR expires_at > created_at);

-- Add constraint for read_at to be after created_at when set
ALTER TABLE notifications ADD CONSTRAINT notifications_read_at_check 
CHECK (read_at IS NULL OR read_at >= created_at);
