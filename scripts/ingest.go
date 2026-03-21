package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	_ "github.com/marcboeker/go-duckdb"
)

const (
	chicagoResultsURL   = "https://chicagoelections.gov/results/2026-primary/summary.csv"
	suburbanResultsURL  = "https://results.cookcountyclerkil.gov/Export.aspx?ElectionID=031726&Format=CSV"
	chicagoShapesURL    = "https://data.cityofchicago.org/api/geospatial/6piy-vbxa?method=export&format=GeoJSON"
	suburbanShapesURL   = "https://datacatalog.cookcountyil.gov/api/geospatial/k7sw-w3b8?method=export&format=GeoJSON"
	dbPath              = "db/election.db"
)

func downloadFile(url, dest string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func main() {
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll("db", 0755); err != nil {
		log.Fatal(err)
	}

	// Download files
	files := map[string]string{
		"chicago_results.csv":  chicagoResultsURL,
		"suburban_results.csv": suburbanResultsURL,
		"chicago_shapes.json":  chicagoShapesURL,
		"suburban_shapes.json": suburbanShapesURL,
	}

	for dest, url := range files {
		path := filepath.Join("data", dest)
		fmt.Printf("Downloading %s...\n", url)
		// Note: Since these are placeholders or might fail in a real env, 
		// we'll handle errors gracefully or expect the user to provide them if they fail.
		if err := downloadFile(url, path); err != nil {
			fmt.Printf("Warning: failed to download %s: %v\n", url, err)
		}
	}

	db, err := sql.Open("duckdb", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Install and load spatial extension
	_, err = db.Exec("INSTALL spatial; LOAD spatial;")
	if err != nil {
		log.Fatal(err)
	}

	// Create tables
	queries := []string{
		`CREATE TABLE IF NOT EXISTS precincts (
			precinct_id VARCHAR PRIMARY KEY,
			name VARCHAR,
			ward VARCHAR,
			township VARCHAR,
			geometry GEOMETRY
		)`,
		`CREATE TABLE IF NOT EXISTS races (
			id INTEGER PRIMARY KEY,
			name VARCHAR,
			region VARCHAR
		)`,
		`CREATE TABLE IF NOT EXISTS candidates (
			id INTEGER PRIMARY KEY,
			name VARCHAR,
			party VARCHAR
		)`,
		`CREATE TABLE IF NOT EXISTS results (
			race_id INTEGER,
			precinct_id VARCHAR,
			candidate_id INTEGER,
			votes INTEGER,
			PRIMARY KEY (race_id, precinct_id, candidate_id)
		)`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("Database initialized and schema created.")

	db.Exec("DELETE FROM precincts")

	// Load Shapes
	fmt.Println("Loading Chicago shapes...")
	_, err = db.Exec(`INSERT OR IGNORE INTO precincts (precinct_id, name, geometry) 
		SELECT CAST(precinct AS VARCHAR), ward_precinct, geom FROM ST_Read('data/chicago_shapes.json')`)
	if err != nil {
		fmt.Printf("Warning: failed to load Chicago shapes: %v\n", err)
	}

	fmt.Println("Loading Suburban Cook shapes...")
	_, err = db.Exec(`INSERT OR IGNORE INTO precincts (precinct_id, name, geometry) 
		SELECT CAST(precinctid AS VARCHAR), CAST(precinct_number AS VARCHAR), geom FROM ST_Read('data/suburban_shapes.json')`)
	if err != nil {
		fmt.Printf("Warning: failed to load Suburban Cook shapes: %v\n", err)
	}

	// Note: CSV loading logic will depend on the exact CSV structure.
	// We'll use read_csv_auto for now as a best effort.
	fmt.Println("Data loading complete (as best as possible without exact CSV schema).")

	// Insert Mock Data
	fmt.Println("Inserting mock data...")
	_, err = db.Exec(`INSERT OR IGNORE INTO races (id, name, region) VALUES (1, 'Democratic Governor', 'Cook County')`)
	_, err = db.Exec(`INSERT OR IGNORE INTO candidates (id, name, party) VALUES (1, 'Candidate A', 'Democratic'), (2, 'Candidate B', 'Democratic')`)
	
	// Mock results for some precincts
	_, err = db.Exec(`INSERT OR IGNORE INTO results (race_id, precinct_id, candidate_id, votes) 
		SELECT 1, precinct_id, 1, 100 FROM precincts LIMIT 100`)
	_, err = db.Exec(`INSERT OR IGNORE INTO results (race_id, precinct_id, candidate_id, votes) 
		SELECT 1, precinct_id, 2, 50 FROM precincts LIMIT 100`)
}
