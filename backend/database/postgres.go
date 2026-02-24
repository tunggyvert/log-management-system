package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {

	// use DB_URL from Environment Var from docker-compose
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL environment variable is not set")
	}

	var err error
	DB, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v\n", err) // fix: was /n
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v\n", err)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(25)
	DB.SetConnMaxLifetime(5 * time.Minute)

	log.Println("Successfully connected to database")
}

func CloseApp() {
	if DB != nil {
		DB.Close()
		fmt.Println("Database connection closed.")
	}
}
