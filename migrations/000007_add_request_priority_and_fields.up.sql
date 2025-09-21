-- Add priority, location, budget, and deadline columns to requests table
ALTER TABLE requests 
ADD COLUMN priority VARCHAR(20) NOT NULL DEFAULT 'medium',
ADD COLUMN location TEXT NOT NULL DEFAULT '',
ADD COLUMN budget DECIMAL(10,2),
ADD COLUMN deadline TIMESTAMP WITH TIME ZONE;

-- Add check constraint for priority values
ALTER TABLE requests 
ADD CONSTRAINT requests_priority_check 
CHECK (priority IN ('low', 'medium', 'high', 'critical'));

-- Update existing records to have valid location
UPDATE requests SET location = 'Not specified' WHERE location = '';

-- Add not null constraint to location after updating existing records
ALTER TABLE requests ALTER COLUMN location SET NOT NULL;
