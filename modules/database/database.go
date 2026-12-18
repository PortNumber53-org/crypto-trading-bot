// modules/database/database.go
package database

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

// isLocalHost reports whether the database host is on the local machine.
// Only local connections may default to sslmode=disable; remote hosts keep
// their configured TLS mode (or the driver default when none is set).
func isLocalHost(host string) bool {
	switch strings.ToLower(host) {
	case "", "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}

// ensureSSLMode adds sslmode=disable only for local URLs that do not set it.
func ensureSSLMode(dbURL string) string {
	parsed, err := url.Parse(dbURL)
	if err != nil || parsed.Scheme == "" {
		return dbURL
	}
	if parsed.Query().Get("sslmode") != "" || !isLocalHost(parsed.Hostname()) {
		return dbURL
	}
	q := parsed.Query()
	q.Set("sslmode", "disable")
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

// buildKeyValueConnStr builds a lib/pq key-value DSN. It only disables TLS
// for local hosts.
func buildKeyValueConnStr(host, port, user, password, dbname string) string {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
		host, port, user, password, dbname)
	if isLocalHost(host) {
		connStr += " sslmode=disable"
	}
	return connStr
}

// OpenConnection opens a connection to the PostgreSQL database
func OpenConnection() (*sql.DB, error) {
	var connStr string

	// Prefer DATABASE_URL if set
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		connStr = ensureSSLMode(dbURL)
	} else {
		host := os.Getenv("DB_HOST")
		port := os.Getenv("DB_PORT")
		user := os.Getenv("DB_USER")
		password := os.Getenv("DB_PASSWORD")
		dbname := os.Getenv("DB_NAME")

		connStr = buildKeyValueConnStr(host, port, user, password, dbname)
	}

	// Open a connection to the database
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Error opening database connection: %s", err)
		return nil, err
	}

	// Check if the connection is successful
	if err := db.Ping(); err != nil {
		log.Fatalf("Error pinging database: %s", err)
		db.Close()
		return nil, err
	}

	log.Println("- Database connection established")
	return db, nil
}

// CloseConnection closes the connection to the PostgreSQL database
func CloseConnection(db *sql.DB) {
	if db != nil {
		if err := db.Close(); err != nil {
			log.Printf("Error closing database connection: %s", err)
		} else {
			log.Println("- Database connection closed")
		}
	}
}
