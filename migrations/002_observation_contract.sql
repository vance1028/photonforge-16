DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'optical_readings' AND column_name = 'value'
    ) THEN
        ALTER TABLE optical_readings RENAME COLUMN value TO risk_score;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'optical_readings' AND column_name = 'unit'
    ) THEN
        ALTER TABLE optical_readings RENAME COLUMN unit TO scale;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'optical_readings' AND column_name = 'limit_value'
    ) THEN
        ALTER TABLE optical_readings RENAME COLUMN limit_value TO alert_threshold;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'optical_readings' AND column_name = 'measured_at'
    ) THEN
        ALTER TABLE optical_readings RENAME COLUMN measured_at TO observed_at;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'optical_readings_risk_score_nonnegative') THEN
        ALTER TABLE optical_readings
            ADD CONSTRAINT optical_readings_risk_score_nonnegative CHECK (risk_score >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'optical_readings_alert_threshold_nonnegative') THEN
        ALTER TABLE optical_readings
            ADD CONSTRAINT optical_readings_alert_threshold_nonnegative CHECK (alert_threshold >= 0);
    END IF;
END $$;

ALTER TABLE drift_alerts DROP CONSTRAINT IF EXISTS drift_alerts_kind_check;
UPDATE drift_alerts SET kind = 'reassess' WHERE kind = 'retask';
ALTER TABLE drift_alerts
    ADD CONSTRAINT drift_alerts_kind_check CHECK (kind IN ('reassess', 'repeat_chip_lot', 'safety_adjustment', 'close_record'));
