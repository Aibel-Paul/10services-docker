package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Notification struct {
	ID      int    `json:"id"`
	UserID  int    `json:"user_id"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

var notifications []Notification
var nextID = 1

func notificationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(notifications)
	case http.MethodPost:
		var n Notification
		json.NewDecoder(r.Body).Decode(&n)
		n.ID = nextID
		nextID++
		notifications = append(notifications, n)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(n)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", notificationHandler)
	fmt.Println("notification-service running on :9007")
	http.ListenAndServe(":9007", nil)
}
