package sqlite

import "database/sql"

func Migrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			parent_id INTEGER NULL,
			sort_order INTEGER NOT NULL DEFAULT 0,
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			amount REAL NOT NULL,
			type TEXT NOT NULL,
			category_id INTEGER NOT NULL,
			subcategory_id INTEGER NULL,
			occurred_at TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			merchant TEXT NOT NULL DEFAULT '',
			source TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'confirmed',
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS import_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			file_name TEXT NOT NULL,
			bank TEXT NOT NULL,
			account_mask TEXT NOT NULL DEFAULT '',
			period_start TEXT NOT NULL DEFAULT '',
			period_end TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'completed',
			imported_count INTEGER NOT NULL DEFAULT 0,
			skipped_wealth_count INTEGER NOT NULL DEFAULT 0,
			skipped_duplicate_count INTEGER NOT NULL DEFAULT 0,
			skipped_unmapped_count INTEGER NOT NULL DEFAULT 0,
			matched_refund_reversal_count INTEGER NOT NULL DEFAULT 0,
			imported_unmatched_refund_count INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS import_batch_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_id INTEGER NOT NULL,
			sequence INTEGER NOT NULL,
			entry_date TEXT NOT NULL DEFAULT '',
			amount REAL NOT NULL,
			summary TEXT NOT NULL DEFAULT '',
			counterparty TEXT NOT NULL DEFAULT '',
			category_id INTEGER NULL,
			subcategory_id INTEGER NULL,
			fingerprint TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			transaction_id INTEGER NULL,
			matched_transaction_id INTEGER NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(batch_id) REFERENCES import_batches(id)
		);`,
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
			updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		);`,
		`CREATE TABLE IF NOT EXISTS auth_sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			token_hash TEXT NOT NULL UNIQUE,
			expires_at TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
			FOREIGN KEY(user_id) REFERENCES users(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_auth_sessions_token_hash ON auth_sessions(token_hash);`,
		`CREATE INDEX IF NOT EXISTS idx_auth_sessions_user_id ON auth_sessions(user_id);`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}

	if err := ensureColumn(db, "import_batch_items", "category_id", "INTEGER NULL"); err != nil {
		return err
	}
	if err := ensureColumn(db, "import_batch_items", "subcategory_id", "INTEGER NULL"); err != nil {
		return err
	}
	if err := ensureColumn(db, "transactions", "user_id", "INTEGER NULL"); err != nil {
		return err
	}
	if err := ensureColumn(db, "import_batches", "user_id", "INTEGER NULL"); err != nil {
		return err
	}

	return nil
}

func ensureColumn(db *sql.DB, table string, column string, definition string) error {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name string
		var dataType string
		var notNull int
		var defaultValue any
		var primaryKey int
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + definition)
	return err
}
