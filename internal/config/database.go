//go:build postgres
// +build postgres

package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

// InitDB initializes database connection
func InitDB(cfg *Config) *sql.DB {
	db, err := sql.Open("postgres", cfg.Database.URL)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConns)

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("✓ Database connected successfully")
	return db
}

// MigrateDB runs pending migrations
func MigrateDB(db *sql.DB) error {
	// Migration queries
	migrations := []string{
		// Users table
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			full_name VARCHAR(255) NOT NULL,
			role VARCHAR(50) NOT NULL DEFAULT 'admin',
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			is_active BOOLEAN NOT NULL DEFAULT true
		);`,

		// Shipments table
		`CREATE TABLE IF NOT EXISTS shipments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tracking_number VARCHAR(50) UNIQUE NOT NULL,
			sender_name VARCHAR(255) NOT NULL,
			sender_address TEXT NOT NULL,
			recipient_name VARCHAR(255) NOT NULL,
			recipient_address TEXT NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			created_by_admin_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expected_delivery_date DATE,
			weight_kg DECIMAL(10, 2),
			contents TEXT
		);`,

		// Tracking events table
		`CREATE TABLE IF NOT EXISTS tracking_events (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			shipment_id UUID NOT NULL REFERENCES shipments(id) ON DELETE CASCADE,
			status VARCHAR(50) NOT NULL,
			location VARCHAR(255),
			description TEXT,
			updated_by_admin_id UUID NOT NULL REFERENCES users(id) ON DELETE SET NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,

		// Status history table
		`CREATE TABLE IF NOT EXISTS status_history (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			shipment_id UUID NOT NULL REFERENCES shipments(id) ON DELETE CASCADE,
			from_status VARCHAR(50),
			to_status VARCHAR(50) NOT NULL,
			changed_by_admin_id UUID NOT NULL REFERENCES users(id) ON DELETE SET NULL,
			reason TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,

		// Indexes
		`CREATE INDEX IF NOT EXISTS idx_tracking_number ON shipments(tracking_number);`,
		`CREATE INDEX IF NOT EXISTS idx_shipment_status ON shipments(status);`,
		`CREATE INDEX IF NOT EXISTS idx_shipment_created_at ON shipments(created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_tracking_shipment_id ON tracking_events(shipment_id);`,
		`CREATE INDEX IF NOT EXISTS idx_tracking_created_at ON tracking_events(created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_status_history_shipment_id ON status_history(shipment_id);`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	log.Println("✓ Database migrations completed successfully")
	return nil
}
