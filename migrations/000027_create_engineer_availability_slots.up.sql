CREATE TABLE IF NOT EXISTS engineer_availability_slots (
    id BIGSERIAL PRIMARY KEY,
    engineer_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    service_types TEXT[] NOT NULL DEFAULT '{}',
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_engineer_availability_dates CHECK (end_date >= start_date)
);

CREATE INDEX IF NOT EXISTS idx_engineer_availability_slots_engineer_id
    ON engineer_availability_slots (engineer_id);

CREATE INDEX IF NOT EXISTS idx_engineer_availability_slots_date_range
    ON engineer_availability_slots (start_date, end_date);
