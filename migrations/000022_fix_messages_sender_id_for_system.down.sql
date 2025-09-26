-- Rollback: Restore original foreign key constraint on sender_id

-- Drop the custom constraint
ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_sender_id_check;

-- Drop the partial index
DROP INDEX IF EXISTS idx_messages_sender_id_non_system;

-- Restore the original foreign key constraint
-- Note: This will fail if there are system messages with sender_id = 0 in the database
ALTER TABLE messages ADD CONSTRAINT messages_sender_id_fkey 
FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE RESTRICT;
