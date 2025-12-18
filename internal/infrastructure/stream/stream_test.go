package stream

import (
	"testing"

	db "back-end/internal/infrastructure/db" // SQLite driver for testing
)

func TestReadRows(t *testing.T) {
	// Database configuration
	cfg := db.Config{
		Server:   "localhost",
		Port:     1433,
		User:     "hieu.nguyenminh",
		Password: "Pass@work1",
		Database: "TESTING",
	}

	// Attempt to connect to the database
	conn, err := db.NewDB(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to the database: %v", err)
	}
	defer conn.Close()
	t.Log("Connection to the database was successful!")

	// Define a query that returns multiple rows
	query := "SELECT element_id, IP, Status FROM [TESTING].[dbo].[Coherent_Tag_Runtime_Press_RA1.1]" // Replace with your actual table and columns

	// Execute the query
	rows, err := conn.Query(query)
	if err != nil {
		t.Fatalf("Failed to execute stream query: %v", err)
	}
	defer rows.Close()

	// Use ReadRows to map rows to structs
	// Dynamically create the struct type from the configuration
	configPath := "settings/config.json"
	structType, err := DynamicStruct(configPath)
	if err != nil {
		t.Fatalf("Failed to create struct from config: %v", err)
	}

	// Use ReadRowsDynamic to map rows to dynamically created structs
	results, err := ReadRows(rows, structType)
	if err != nil {
		t.Fatalf("Failed to read rows: %v", err)
	}

	// Validate the results
	if len(results) == 0 {
		t.Error("Expected at least one row, but got none")
	}

	// Log each result for debugging
	for _, result := range results {
		t.Logf("Read result: %+v", result)
	}
}
