-- Rollback repair_history table structure changes

-- Add back old columns
ALTER TABLE repair_history 
ADD COLUMN problem_description TEXT,
ADD COLUMN solution_description TEXT,
ADD COLUMN result repair_result;

-- Migrate data back
UPDATE repair_history SET 
    problem_description = COALESCE(description, title),
    solution_description = COALESCE(work_performed, 'Work completed'),
    result = CASE 
        WHEN status = 'completed' THEN 'success'::repair_result
        WHEN status = 'failed' THEN 'fail'::repair_result
        ELSE 'success'::repair_result
    END;

-- Make old columns NOT NULL
ALTER TABLE repair_history 
ALTER COLUMN problem_description SET NOT NULL,
ALTER COLUMN solution_description SET NOT NULL,
ALTER COLUMN result SET NOT NULL;

-- Drop new columns and constraints
ALTER TABLE repair_history 
DROP CONSTRAINT IF EXISTS fk_repair_history_customer,
DROP CONSTRAINT IF EXISTS fk_repair_history_offer,
DROP CONSTRAINT IF EXISTS repair_history_title_check,
DROP CONSTRAINT IF EXISTS repair_history_description_check,
DROP CONSTRAINT IF EXISTS repair_history_estimated_duration_check,
DROP CONSTRAINT IF EXISTS repair_history_actual_duration_check,
DROP CONSTRAINT IF EXISTS repair_history_cost_check,
DROP CONSTRAINT IF EXISTS repair_history_work_performed_check,
DROP CONSTRAINT IF EXISTS repair_history_issues_check,
DROP CONSTRAINT IF EXISTS repair_history_resolution_check,
DROP CONSTRAINT IF EXISTS repair_history_quality_rating_check,
DROP CONSTRAINT IF EXISTS repair_history_customer_feedback_check,
DROP CONSTRAINT IF EXISTS repair_history_date_check,
DROP CONSTRAINT IF EXISTS repair_history_completed_end_date_check;

-- Drop new indexes
DROP INDEX IF EXISTS idx_repair_history_customer_id;
DROP INDEX IF EXISTS idx_repair_history_offer_id;
DROP INDEX IF EXISTS idx_repair_history_status;
DROP INDEX IF EXISTS idx_repair_history_priority;
DROP INDEX IF EXISTS idx_repair_history_start_date;
DROP INDEX IF EXISTS idx_repair_history_end_date;
DROP INDEX IF EXISTS idx_repair_history_cost;
DROP INDEX IF EXISTS idx_repair_history_quality_rating;
DROP INDEX IF EXISTS idx_repair_history_engineer_status;
DROP INDEX IF EXISTS idx_repair_history_customer_status;
DROP INDEX IF EXISTS idx_repair_history_machine_date;
DROP INDEX IF EXISTS idx_repair_history_title_search;
DROP INDEX IF EXISTS idx_repair_history_description_search;
DROP INDEX IF EXISTS idx_repair_history_work_performed_search;

-- Drop new columns
ALTER TABLE repair_history 
DROP COLUMN IF EXISTS customer_id,
DROP COLUMN IF EXISTS offer_id,
DROP COLUMN IF EXISTS title,
DROP COLUMN IF EXISTS description,
DROP COLUMN IF EXISTS status,
DROP COLUMN IF EXISTS priority,
DROP COLUMN IF EXISTS start_date,
DROP COLUMN IF EXISTS end_date,
DROP COLUMN IF EXISTS estimated_duration,
DROP COLUMN IF EXISTS actual_duration,
DROP COLUMN IF EXISTS cost,
DROP COLUMN IF EXISTS parts_used,
DROP COLUMN IF EXISTS work_performed,
DROP COLUMN IF EXISTS issues,
DROP COLUMN IF EXISTS resolution,
DROP COLUMN IF EXISTS quality_rating,
DROP COLUMN IF EXISTS customer_feedback,
DROP COLUMN IF EXISTS attachments,
DROP COLUMN IF EXISTS updated_at;
