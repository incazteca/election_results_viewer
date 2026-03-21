package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/marcboeker/go-duckdb"
)

var db *sql.DB

type Race struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

type PrecinctResult struct {
	PrecinctID string  `json:"precinct_id"`
	Votes      int     `json:"votes"`
	Geometry   string  `json:"geometry"` // GeoJSON string from ST_AsGeoJSON
}

func main() {
	var err error
	db, err = sql.Open("duckdb", "db/election.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Next()
	})

	r.GET("/api/races", func(c *gin.Context) {
		rows, err := db.Query("SELECT id, name, region FROM races")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var races []Race
		for rows.Next() {
			var r Race
			if err := rows.Scan(&r.ID, &r.Name, &r.Region); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			races = append(races, r)
		}
		c.JSON(http.StatusOK, races)
	})

	r.GET("/api/results/:raceId", func(c *gin.Context) {
		raceId := c.Param("raceId")
		query := `
			SELECT p.precinct_id, COALESCE(SUM(r.votes), 0) as total_votes, ST_AsGeoJSON(p.geometry)
			FROM precincts p
			LEFT JOIN results r ON p.precinct_id = r.precinct_id AND r.race_id = ?
			GROUP BY p.precinct_id, p.geometry
		`
		rows, err := db.Query(query, raceId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var results []PrecinctResult
		for rows.Next() {
			var res PrecinctResult
			if err := rows.Scan(&res.PrecinctID, &res.Votes, &res.Geometry); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			results = append(results, res)
		}
		c.JSON(http.StatusOK, results)
	})

	log.Println("Server starting on :8080")
	r.Run(":8080")
}
