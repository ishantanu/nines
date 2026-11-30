-- Tenant-authored workflows and skills: every revision is kept, and an
-- approval is recorded on the revision it activates.
CREATE TABLE IF NOT EXISTS automation_revisions (
 kind text NOT NULL,
 name text NOT NULL,
 revision bigint NOT NULL CHECK (revision > 0),
 document jsonb NOT NULL,
 PRIMARY KEY (kind, name, revision)
);
