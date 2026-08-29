ALTER TABLE comparison_slots ADD COLUMN first_observation_received_at_ms INTEGER;
ALTER TABLE comparison_slots ADD COLUMN deadline_at_ms INTEGER;
CREATE INDEX IF NOT EXISTS idx_slots_due ON comparison_slots(run_id, deadline_at_ms) WHERE current_verdict IS NULL;
