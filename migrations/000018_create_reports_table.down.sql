-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_reports_updated_at ON reports;
DROP FUNCTION IF EXISTS update_reports_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_reports_description_search;
DROP INDEX IF EXISTS idx_reports_name_search;
DROP INDEX IF EXISTS idx_reports_completed;
DROP INDEX IF EXISTS idx_reports_processing;
DROP INDEX IF EXISTS idx_reports_pending;
DROP INDEX IF EXISTS idx_reports_type_created;
DROP INDEX IF EXISTS idx_reports_status_created;
DROP INDEX IF EXISTS idx_reports_user_type;
DROP INDEX IF EXISTS idx_reports_user_status;
DROP INDEX IF EXISTS idx_reports_expires_at;
DROP INDEX IF EXISTS idx_reports_completed_at;
DROP INDEX IF EXISTS idx_reports_started_at;
DROP INDEX IF EXISTS idx_reports_created_at;
DROP INDEX IF EXISTS idx_reports_format;
DROP INDEX IF EXISTS idx_reports_status;
DROP INDEX IF EXISTS idx_reports_type;
DROP INDEX IF EXISTS idx_reports_created_by;

-- Drop table
DROP TABLE IF EXISTS reports;

-- Drop enums
DROP TYPE IF EXISTS report_format;
DROP TYPE IF EXISTS report_status;
DROP TYPE IF EXISTS report_type;
