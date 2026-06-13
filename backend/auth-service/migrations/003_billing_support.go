package migrations

// BillingSupportMigration adds user billing and trial fields.
var BillingSupportMigration = `
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS tier VARCHAR(32) NOT NULL DEFAULT 'basic',
    ADD COLUMN IF NOT EXISTS trial_used BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS trial_activated_at TIMESTAMP NULL,
    ADD COLUMN IF NOT EXISTS trial_ends_at TIMESTAMP NULL;

CREATE INDEX IF NOT EXISTS idx_users_tier ON users(tier);
CREATE INDEX IF NOT EXISTS idx_users_trial_ends_at ON users(trial_ends_at DESC);
`
