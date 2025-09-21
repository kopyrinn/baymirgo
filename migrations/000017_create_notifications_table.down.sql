-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_notifications_updated_at ON notifications;
DROP FUNCTION IF EXISTS update_notifications_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_notifications_read_at_check;
DROP INDEX IF EXISTS idx_notifications_message_search;
DROP INDEX IF EXISTS idx_notifications_title_search;
DROP INDEX IF EXISTS idx_notifications_active;
DROP INDEX IF EXISTS idx_notifications_priority_created;
DROP INDEX IF EXISTS idx_notifications_user_type;
DROP INDEX IF EXISTS idx_notifications_user_unread;
DROP INDEX IF EXISTS idx_notifications_user_status;
DROP INDEX IF EXISTS idx_notifications_read_at;
DROP INDEX IF EXISTS idx_notifications_expires_at;
DROP INDEX IF EXISTS idx_notifications_created_at;
DROP INDEX IF EXISTS idx_notifications_entity_type_id;
DROP INDEX IF EXISTS idx_notifications_entity_id;
DROP INDEX IF EXISTS idx_notifications_entity_type;
DROP INDEX IF EXISTS idx_notifications_priority;
DROP INDEX IF EXISTS idx_notifications_status;
DROP INDEX IF EXISTS idx_notifications_type;
DROP INDEX IF EXISTS idx_notifications_user_id;

-- Drop table
DROP TABLE IF EXISTS notifications;

-- Drop enums
DROP TYPE IF EXISTS notification_priority;
DROP TYPE IF EXISTS notification_status;
DROP TYPE IF EXISTS notification_type;
