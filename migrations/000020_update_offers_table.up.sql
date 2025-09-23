-- Update offers table to match entity structure
-- Add missing columns and rename comment to description

-- Add missing columns
ALTER TABLE offers 
ADD COLUMN description TEXT,
ADD COLUMN estimated_duration INTEGER DEFAULT 0,
ADD COLUMN start_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN attachments JSONB DEFAULT '[]'::jsonb;

-- Copy data from comment to description
UPDATE offers SET description = comment WHERE comment IS NOT NULL;

-- Drop the old comment column
ALTER TABLE offers DROP COLUMN comment;

-- Add constraints
ALTER TABLE offers 
ADD CONSTRAINT offers_estimated_duration_check CHECK (estimated_duration >= 0);

-- Create index for attachments
CREATE INDEX idx_offers_attachments ON offers USING gin(attachments);

-- Create index for start_date
CREATE INDEX idx_offers_start_date ON offers(start_date);

-- Create index for estimated_duration
CREATE INDEX idx_offers_estimated_duration ON offers(estimated_duration);
