package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

const SATELLITEID string = "satelliteId"
const TIMESTAMP string = "timestamp"
const ALTITUDE string = "altitude"
const VELOCITY string = "velocity"
const STATUS string = "status"

type TelemetryServer struct {
	DB *sql.DB
}

type TelemetryData struct {
	Id          int     `json:"id"`
	SatelliteId string  `json:"satelliteId"`
	Timestamp   string  `json:"timestamp"`
	Altitude    float64 `json:"altitude"`
	Velocity    float64 `json:"velocity"`
	Status      *string `json:"status"` // string or null
}

type TelemetryInput struct {
	SatelliteId string  `json:"satelliteId"`
	Timestamp   string  `json:"timestamp"` // makes for validating RFC3339 easy
	Altitude    float64 `json:"altitude"`
	Velocity    float64 `json:"velocity"`
	Status      *string `json:"status"` // string or null
}

func (s *TelemetryServer) GetTelemetry(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	satelliteId := strings.TrimSpace(q.Get("satelliteId"))
	status := strings.TrimSpace(q.Get("status"))

	query := `SELECT id, satelliteId, timestamp, altitude, velocity, status FROM telemetry`
	var clauses []string
	var args []any

	if satelliteId != "" {
		clauses = append(clauses, `satelliteId = ?`)
		args = append(args, satelliteId)
	}
	if status != "" {
		clauses = append(clauses, `status = ?`)
		args = append(args, status)
	}
	if len(clauses) > 0 {
		query += ` WHERE ` + strings.Join(clauses, ` AND `)
	}
	query += ` ORDER BY id DESC`
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		log.Printf("Querying DB for telemetry failed: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	results := []TelemetryData{}
	for rows.Next() {
		teleItem := TelemetryData{}
		err := rows.Scan(&teleItem.Id, &teleItem.SatelliteId, &teleItem.Timestamp, &teleItem.Altitude, &teleItem.Velocity, &teleItem.Status)
		if err != nil {
			log.Printf("err on processing row: %v", err)
			http.Error(w, "Logic error", http.StatusInternalServerError)
			return
		}
		results = append(results, teleItem)
	}
	if err := rows.Err(); err != nil {
		log.Printf("error in rows: %v", err)
		http.Error(w, "data processing error", http.StatusInternalServerError)
		return
	}

	payload, err := json.Marshal(results)
	if err != nil {
		log.Printf("unable to serialize processed results: %v", err)
		http.Error(w, "Json serialization error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(payload)
	log.Printf("GET /telemetry: %v, %v", http.StatusOK, time.Now())
}

func (s *TelemetryServer) PostTelemetry(w http.ResponseWriter, r *http.Request) {
	var input TelemetryInput
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&input)
	if err != nil {
		log.Printf("Failed deserializing telemetry input: %v\n", err)
		http.Error(w, "Deserialization error, input likely incorrectly formatted", http.StatusBadRequest)
		return
	}
	if input.SatelliteId == "" || input.Altitude < 0 || input.Velocity < 0 {
		log.Printf("Input data does not meet requirements (either satelliteId, altitude, or velocity)\n")
		http.Error(w, "Input data does not meet requirements (either satelliteId, altitude, or velocity)", http.StatusBadRequest)
		return
	}

	parsedTs, err := time.Parse(time.RFC3339, input.Timestamp)
	if err != nil || parsedTs.IsZero() {
		log.Printf("Invalid timestamp: %v", input.Timestamp)
		http.Error(w, "Invalid timestamp", http.StatusBadRequest)
		return
	}
	normalizedTs := parsedTs.UTC().Format(time.RFC3339)
	insertTelemetryQuery := `INSERT INTO telemetry (satelliteId, timestamp, altitude, velocity, status) VALUES (?, ?, ?, ?, ?);`
	res, err := s.DB.Exec(insertTelemetryQuery, input.SatelliteId, normalizedTs, input.Altitude, input.Velocity, input.Status)
	if err != nil {
		log.Printf("Failed inserting new telemetry entry: %v", err)
		http.Error(w, "Unable to persist new telemetry", http.StatusInternalServerError)
		return
	}

	insertedId, err := res.LastInsertId()
	if err != nil {
		log.Printf("LastInsertId error: %v", err)
		http.Error(w, "Failed to retrieve new id", http.StatusInternalServerError)
	}
	log.Printf("Succesfully inserted id: %v", insertedId)

	response := TelemetryData{
		Id:          int(insertedId),
		SatelliteId: input.SatelliteId,
		Timestamp:   normalizedTs,
		Altitude:    input.Altitude,
		Velocity:    input.Velocity,
	}
	if input.Status != nil {
		response.Status = input.Status
	}
	data, err := json.Marshal(response)
	if err != nil {
		log.Printf("Serialization error: %v", err)
		http.Error(w, "Error preparing response payload", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(data)
	log.Printf("POST /telemetry: %v, %v", http.StatusCreated, time.Now())
}

func (s *TelemetryServer) DeleteTelemetry(w http.ResponseWriter, r *http.Request) {
	deleteId := r.PathValue("id")
	if deleteId == "" {
		log.Println("No id provided.")
		http.Error(w, "No id provided", http.StatusBadRequest)
		return
	}
	res, err := s.DB.Exec(`DELETE from telemetry WHERE id=?`, deleteId)
	if err != nil {
		log.Printf("Error deleteing from DB: %v", err)
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}
	rowsDeleted, err := res.RowsAffected()
	if err == nil && rowsDeleted == 0 {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	log.Printf("DELETE /telemetry/%v: %v, %v", deleteId, http.StatusNoContent, time.Now())
}
