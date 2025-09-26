-- Fix messages table to allow system messages with sender_id = 0
-- This migration allows system messages to have sender_id = 0 without foreign key constraint violation

-- Drop the existing foreign key constraint on sender_id
ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_sender_id_fkey;

-- Add a simple check constraint that allows sender_id = 0 for system messages
ALTER TABLE messages ADD CONSTRAINT messages_sender_id_check
CHECK (sender_id >= 0);

-- Create a partial index for non-system messages to maintain performance
CREATE INDEX idx_messages_sender_id_non_system ON messages(sender_id)
WHERE sender_id != 0;

-- Add comment to explain the change
COMMENT ON CONSTRAINT messages_sender_id_check ON messages IS
'Allows sender_id = 0 for system messages, positive values for regular users';
