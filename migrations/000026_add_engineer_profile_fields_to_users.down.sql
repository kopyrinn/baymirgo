ALTER TABLE users
    DROP COLUMN IF EXISTS known_machines,
    DROP COLUMN IF EXISTS work_types,
    DROP COLUMN IF EXISTS primary_equipment,
    DROP COLUMN IF EXISTS specialization,
    DROP COLUMN IF EXISTS experience_years,
    DROP COLUMN IF EXISTS company_name;
