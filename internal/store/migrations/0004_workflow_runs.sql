-- Runs of tenant workflows. A trigger event starts at most one run per
-- workflow; a worker leases a run while it executes a step.
CREATE TABLE IF NOT EXISTS workflow_runs (
 id text PRIMARY KEY,
 workflow text NOT NULL,
 event_key text NOT NULL,
 state text NOT NULL,
 created_at timestamptz NOT NULL,
 lease_until timestamptz,
 version bigint NOT NULL CHECK (version > 0),
 document jsonb NOT NULL,
 UNIQUE (workflow, event_key)
);
CREATE INDEX IF NOT EXISTS workflow_runs_active ON workflow_runs (created_at) WHERE state IN ('queued', 'running');
CREATE INDEX IF NOT EXISTS workflow_runs_recent ON workflow_runs (workflow, created_at DESC);
