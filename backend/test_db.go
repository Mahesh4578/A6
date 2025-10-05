package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"

	"github.com/leelamahesh/A6/backend/internal/utils"
)

// Test database connection and migrations
func main() {
	// Database connection - use environment variables or defaults for testing
	host := getEnvOrDefault("DB_HOST", "localhost")
	port := getEnvOrDefault("DB_PORT", "5432")
	user := getEnvOrDefault("DB_USER", "postgres")
	password := getEnvOrDefault("DB_PASSWORD", "password")
	dbname := getEnvOrDefault("DB_NAME", "ecommerce_test")
	
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
		
	fmt.Printf("Attempting to connect to database with connection string: host=%s port=%s user=%s dbname=%s\n", 
		host, port, user, dbname)
		
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Check the connection
	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("✅ Successfully connected to the database")
	
	// Run database migrations
	migrationDir := "migrations"
	fmt.Println("Running database migrations...")
	if err := utils.RunMigrations(db, migrationDir); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}
	
	fmt.Println("✅ All migrations completed successfully")
	
	// Test basic queries
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		log.Printf("Warning: Could not query users table: %v", err)
	} else {
		fmt.Printf("✅ Users table exists with %d records\n", count)
	}
	
	err = db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if err != nil {
		log.Printf("Warning: Could not query products table: %v", err)
	} else {
		fmt.Printf("✅ Products table exists with %d records\n", count)
	}
	
	err = db.QueryRow("SELECT COUNT(*) FROM categories").Scan(&count)
	if err != nil {
		log.Printf("Warning: Could not query categories table: %v", err)
	} else {
		fmt.Printf("✅ Categories table exists with %d records\n", count)
	}
	
	fmt.Println("🎉 Database setup and migrations test completed successfully!")
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}