-- Add owner_id column to machines table
ALTER TABLE machines 
ADD COLUMN owner_id BIGINT;

-- Add foreign key constraint to users table
ALTER TABLE machines 
ADD CONSTRAINT fk_machines_owner_id 
FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE RESTRICT;

-- Create index for better performance
CREATE INDEX idx_machines_owner_id ON machines(owner_id);

-- Update existing machines to have owner_id
-- For now, we'll set all existing machines to the first admin user
-- In production, this should be done more carefully with proper data migration
UPDATE machines 
SET owner_id = (
    SELECT id 
    FROM users 
    WHERE role = 'admin' 
    ORDER BY id 
    LIMIT 1
) 
WHERE owner_id IS NULL;

-- Make owner_id NOT NULL after setting values
ALTER TABLE machines 
ALTER COLUMN owner_id SET NOT NULL;
