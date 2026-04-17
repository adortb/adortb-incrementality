CREATE TABLE IF NOT EXISTS incrementality_experiments (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    method VARCHAR(30) NOT NULL,
    campaign_id BIGINT,
    treatment_pct INT NOT NULL,
    targeting JSONB,
    primary_metric VARCHAR(64),
    start_at TIMESTAMPTZ,
    end_at TIMESTAMPTZ,
    status VARCHAR(20) DEFAULT 'draft',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS incrementality_assignments (
    id BIGSERIAL PRIMARY KEY,
    experiment_id BIGINT REFERENCES incrementality_experiments(id),
    unit_id VARCHAR(128) NOT NULL,
    group_name VARCHAR(20) NOT NULL,
    assigned_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_inc_unit ON incrementality_assignments(experiment_id, unit_id);

CREATE TABLE IF NOT EXISTS incrementality_results (
    id BIGSERIAL PRIMARY KEY,
    experiment_id BIGINT REFERENCES incrementality_experiments(id),
    metric_name VARCHAR(64),
    treatment_n BIGINT,
    treatment_conv BIGINT,
    control_n BIGINT,
    control_conv BIGINT,
    lift DECIMAL(10,6),
    lift_ci_lower DECIMAL(10,6),
    lift_ci_upper DECIMAL(10,6),
    p_value DECIMAL(8,6),
    is_significant BOOLEAN,
    computed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS incrementality_ghost_bids (
    id BIGSERIAL PRIMARY KEY,
    experiment_id BIGINT REFERENCES incrementality_experiments(id),
    unit_id VARCHAR(128) NOT NULL,
    campaign_id BIGINT,
    would_have_won BOOLEAN NOT NULL DEFAULT FALSE,
    bid_price DECIMAL(12,6),
    recorded_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ghost_unit ON incrementality_ghost_bids(experiment_id, unit_id);
