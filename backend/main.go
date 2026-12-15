package main

import (
	"database/sql"
	"flag"
	"log"
	"net/http"
	"path/filepath"
	"rocketlab_takehome_test/handlers"

	"github.com/rs/cors"
	_ "modernc.org/sqlite"
)

var db *sql.DB
var createTableQuery string = `CREATE TABLE IF NOT EXISTS telemetry(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	satelliteId TEXT NOT NULL,
	timestamp TEXT NOT NULL,
	altitude REAL NOT NULL,
	velocity REAL NOT NULL,
	status TEXT
);`
var dropTableStatment string = `DROP TABLE telemetry;`
var insertDataStatement string = `INSERT INTO telemetry (satelliteId, timestamp, altitude, velocity, status) VALUES 
	('satelliteA', '2026-12-13T08:46:00Z', 23423.153, 158, 'healthy'),
	('satelliteC', '2026-12-13T15:03:58Z', 543187, 158.12387, 'healthy'),
	('satelliteB', '2026-12-15T09:30:26Z', 5783.4, 158, 'healthy'),
	('satelliteD', '2026-12-03T22:46:34Z', 785734.3876, 158, 'degraded'),
	('satelliteA', '2026-12-13T19:59:59Z', 12.153, 123943, 'offline'),
	('satelliteC', '2026-12-13T15:03:58Z', 543187, 158.12387, 'healthy');
`

func initDb() {
	var err error
	db, err = sql.Open("sqlite", "./satellites.db")
	if err != nil {
		log.Fatalf("Unable to open/connect to sqlite3: %s\n", err)
	}
	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Fatalf("Failed to create telemetry table: %v", err)
	}
	dbPath, err := filepath.Abs("./satellites.db")
	log.Printf("Successfully initialized the db at %s\n", dbPath)
}

func seedDb() {
	// will drop and re-create table with only seed data!
	_, err := db.Exec(dropTableStatment)
	if err != nil {
		log.Panicf("Failed to drop telemetry table: %v", err)
	}
	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Panicf("Failed to create telemetry table: %v", err)
	}
	_, err = db.Query(insertDataStatement)
	if err != nil {
		log.Fatalf("error seeding the DB: %v", err)
	}
	log.Print("Successfully seeded the DB.\n")
}

func main() {
	testDataFlag := flag.Bool("useTestData", false, "initialize with basic seed data (use for testing/development)")
	frontendUrl := flag.String("frontendUrl", "http://localhost:5173", "CORS permissions, url of the expected frontend to be interacting with this app. Defaults to localhost:5173 for local vite/react development.")
	flag.Parse()
	initDb()
	defer db.Close()
	if *testDataFlag {
		seedDb()
	}
	server := handlers.TelemetryServer{
		DB: db,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /telemetry", server.GetTelemetry)
	mux.HandleFunc("POST /telemetry", server.PostTelemetry)
	mux.HandleFunc("DELETE /telemetry/{id}", server.DeleteTelemetry)

	handler := cors.New(cors.Options{
		AllowedOrigins: []string{*frontendUrl}, // whitelist deployed frontend URLs here
		AllowedMethods: []string{"GET", "POST", "DELETE"},
		AllowedHeaders: []string{"Content-Type"},
	}).Handler(mux)

	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
