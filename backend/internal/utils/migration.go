package utils

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// RunMigrations executes all SQL migration files in the given directory
func RunMigrations(db *sql.DB, migrationDir string) error {
	log.Printf("Running database migrations from %s", migrationDir)
	
	// Create migrations table if it doesn't exist
	err := createMigrationsTable(db)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %v", err)
	}
	
	// Get list of migration files
	files, err := filepath.Glob(filepath.Join(migrationDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("failed to read migration files: %v", err)
	}
	
	// Sort files to ensure they run in order
	sort.Strings(files)
	
	for _, file := range files {
		filename := filepath.Base(file)
		
		// Check if migration has already been run
		applied, err := isMigrationApplied(db, filename)
		if err != nil {
			return fmt.Errorf("failed to check migration status for %s: %v", filename, err)
		}
		
		if applied {
			log.Printf("Migration %s already applied, skipping", filename)
			continue
		}
		
		// Read and execute migration file
		err = runMigrationFile(db, file)
		if err != nil {
			return fmt.Errorf("failed to run migration %s: %v", filename, err)
		}
		
		// Record that migration has been applied
		err = recordMigration(db, filename)
		if err != nil {
			return fmt.Errorf("failed to record migration %s: %v", filename, err)
		}
		
		log.Printf("Migration %s applied successfully", filename)
	}
	
	log.Println("All migrations completed successfully")
	return nil
}

// createMigrationsTable creates the migrations tracking table
func createMigrationsTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS migrations (
		id SERIAL PRIMARY KEY,
		filename VARCHAR(255) NOT NULL UNIQUE,
		applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`
	
	_, err := db.Exec(query)
	return err
}

// isMigrationApplied checks if a migration has already been run
func isMigrationApplied(db *sql.DB, filename string) (bool, error) {
	query := "SELECT COUNT(*) FROM migrations WHERE filename = $1"
	var count int
	err := db.QueryRow(query, filename).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// runMigrationFile reads and executes a migration file
func runMigrationFile(db *sql.DB, filepath string) error {
	// Read file content
	content, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %v", filepath, err)
	}
	
	// Split content by semicolons to handle multiple statements
	statements := strings.Split(string(content), ";")
	
	// Begin transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()
	
	// Execute each statement
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		
		_, err = tx.Exec(stmt)
		if err != nil {
			return fmt.Errorf("failed to execute statement '%s': %v", stmt, err)
		}
	}
	
	// Commit transaction
	return tx.Commit()
}

// recordMigration records that a migration has been applied
func recordMigration(db *sql.DB, filename string) error {
	query := "INSERT INTO migrations (filename) VALUES ($1)"
	_, err := db.Exec(query, filename)
	return err
}