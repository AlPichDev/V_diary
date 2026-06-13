package migrations

// CreateUsersTable migration
var CreateUsersTable = `
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(255) PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    username VARCHAR(255) NOT NULL,
    tier VARCHAR(32) NOT NULL DEFAULT 'basic',
    trial_used BOOLEAN NOT NULL DEFAULT FALSE,
    trial_activated_at TIMESTAMP NULL,
    trial_ends_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_tier ON users(tier);
`

// GetMigrations returns all migrations
func GetMigrations() []string {
	return []string{
		CreateUsersTable,
		AdminSupportMigration,
		BillingSupportMigration,
	}
}
