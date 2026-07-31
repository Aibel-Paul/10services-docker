package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Metric struct {
	ID    int     `json:"id"`
	Event string  `json:"event"`
	Value float64 `json:"value"`
}

var metrics []Metric
var nextID = 1

func analyticsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(metrics)
	case http.MethodPost:
		var m Metric
		json.NewDecoder(r.Body).Decode(&m)
		m.ID = nextID
		nextID++
		metrics = append(metrics, m)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(m)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", analyticsHandler)
	fmt.Println("analytics-service running on :9010")
	http.ListenAndServe(":9010", nil)
}
