package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	// Using default connection string from main.go
	connStr := "postgres://observer:observer123@localhost:5432/observer_auth?sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open connection:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping DB:", err)
	}

	email := "sidharth@smarden.in"
	// Hash for 'admin123' from reset_pass.sql
	hash := "$2a$10$ygKbuEbBVezRJ6gExGyOJOyw8ByEjb1A2uZ0cxxOsS6ML72TUnMSO"

	query := "UPDATE users SET password_hash = $1, updated_at = CURRENT_TIMESTAMP WHERE email = $2"
	res, err := db.Exec(query, hash, email)
	if err != nil {
		log.Fatal("Failed to update password:", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		log.Fatal("Failed to get rows affected:", err)
	}

	if rows == 0 {
		fmt.Printf("No user found with email %s\n", email)
	} else {
		fmt.Printf("Successfully updated password for %s (Rows affected: %d)\n", email, rows)
	}
}
