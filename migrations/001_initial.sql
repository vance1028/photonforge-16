CREATE TABLE IF NOT EXISTS calibration_operators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('chip_lot_calibration_operator', 'gas_reading_calibration_operator', 'quality_reviewer', 'safety_supervisor')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS test_programs (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    status text NOT NULL CHECK (status IN ('draft', 'scheduled', 'active', 'closed')),
    timezone text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_by uuid NOT NULL REFERENCES calibration_operators(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS chip_lots (
    id uuid PRIMARY KEY,
    case_id uuid NOT NULL REFERENCES test_programs(id) ON DELETE CASCADE,
    code text NOT NULL,
    testbed_slot text NOT NULL,
    required_cycles integer NOT NULL CHECK (required_cycles > 0),
    completed_cycles integer NOT NULL DEFAULT 0 CHECK (completed_cycles >= 0),
    UNIQUE (case_id, code)
);

CREATE TABLE IF NOT EXISTS assignments (
    id uuid PRIMARY KEY,
    case_id uuid NOT NULL REFERENCES test_programs(id) ON DELETE CASCADE,
    chip_lot_id uuid NOT NULL REFERENCES chip_lots(id) ON DELETE CASCADE,
    calibration_operator_id uuid NOT NULL REFERENCES calibration_operators(id),
    status text NOT NULL CHECK (status IN ('queued','active','completed','cancelled')),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (chip_lot_id, starts_at),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS measurement_jobs (
    id uuid PRIMARY KEY,
    case_id uuid NOT NULL REFERENCES test_programs(id),
    chip_lot_id uuid NOT NULL REFERENCES chip_lots(id),
    task_code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'completed', 'probe_transfer_pending', 'accepted', 'in_progress', 'verified', 'rejected', 'archived')),
    completed_at timestamptz,
    accepted_at timestamptz,
    expires_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS probe_transfer_events (
    id uuid PRIMARY KEY,
    measurement_job_id uuid NOT NULL REFERENCES measurement_jobs(id) ON DELETE CASCADE,
    from_operator uuid REFERENCES calibration_operators(id),
    to_operator uuid NOT NULL REFERENCES calibration_operators(id),
    location text NOT NULL,
    recorded_at timestamptz NOT NULL,
    note text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS calibration_runs (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'cancelled')),
    method text NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    started_at timestamptz,
    completed_at timestamptz,
    version bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS calibration_run_items (
    calibration_run_id uuid NOT NULL REFERENCES calibration_runs(id) ON DELETE CASCADE,
    measurement_job_id uuid NOT NULL REFERENCES measurement_jobs(id),
    PRIMARY KEY (calibration_run_id, measurement_job_id)
);

CREATE TABLE IF NOT EXISTS optical_readings (
    id uuid PRIMARY KEY,
    measurement_job_id uuid NOT NULL REFERENCES measurement_jobs(id),
    calibration_run_id uuid NOT NULL REFERENCES calibration_runs(id),
    recorded_by uuid NOT NULL REFERENCES calibration_operators(id),
    status text NOT NULL CHECK (status IN ('pending', 'verified', 'rejected')),
    value numeric(18,6) NOT NULL,
    unit text NOT NULL,
    limit_value numeric(18,6) NOT NULL,
    measured_at timestamptz NOT NULL,
    reviewed_at timestamptz,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (measurement_job_id, calibration_run_id)
);

CREATE TABLE IF NOT EXISTS drift_alerts (
    id uuid PRIMARY KEY,
    measurement_job_id uuid NOT NULL REFERENCES measurement_jobs(id),
    kind text NOT NULL CHECK (kind IN ('retask', 'repeat_chip_lot', 'safety_adjustment', 'close_record')),
    status text NOT NULL CHECK (status IN ('open', 'in_progress', 'closed')),
    reason text NOT NULL,
    due_at timestamptz NOT NULL,
    closed_at timestamptz,
    UNIQUE (measurement_job_id, kind, status)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id uuid PRIMARY KEY,
    request_id text NOT NULL,
    calibration_operator_id uuid REFERENCES calibration_operators(id),
    object_type text NOT NULL,
    object_id uuid NOT NULL,
    action text NOT NULL,
    outcome text NOT NULL,
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS idempotency_keys (
    key text PRIMARY KEY,
    request_hash text NOT NULL,
    response_code integer NOT NULL,
    response_body jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS measurement_jobs_case_record_status_idx ON measurement_jobs(case_id, status);
CREATE INDEX IF NOT EXISTS measurement_jobs_expiry_idx ON measurement_jobs(status, expires_at);
CREATE INDEX IF NOT EXISTS probe_transfer_task_time_idx ON probe_transfer_events(measurement_job_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS optical_readings_status_idx ON optical_readings(status, measured_at);
CREATE INDEX IF NOT EXISTS drift_alerts_due_idx ON drift_alerts(status, due_at);
CREATE INDEX IF NOT EXISTS audit_object_idx ON audit_events(object_type, object_id, created_at DESC);
