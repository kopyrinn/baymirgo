-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_files_updated_at ON files;
DROP FUNCTION IF EXISTS update_files_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_files_description_search;
DROP INDEX IF EXISTS idx_files_name_search;
DROP INDEX IF EXISTS idx_files_tags;
DROP INDEX IF EXISTS idx_files_type_status;
DROP INDEX IF EXISTS idx_files_entity_status;
DROP INDEX IF EXISTS idx_files_uploader_status;
DROP INDEX IF EXISTS idx_files_storage_name;
DROP INDEX IF EXISTS idx_files_created_at;
DROP INDEX IF EXISTS idx_files_size;
DROP INDEX IF EXISTS idx_files_mime_type;
DROP INDEX IF EXISTS idx_files_status;
DROP INDEX IF EXISTS idx_files_file_type;
DROP INDEX IF EXISTS idx_files_entity_type_id;
DROP INDEX IF EXISTS idx_files_entity_id;
DROP INDEX IF EXISTS idx_files_entity_type;
DROP INDEX IF EXISTS idx_files_uploader_id;

-- Drop table
DROP TABLE IF EXISTS files;

-- Drop enums
DROP TYPE IF EXISTS file_status;
DROP TYPE IF EXISTS file_type;
