package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Review struct {
	ID        int    `json:"id"`
	ProductID int    `json:"product_id"`
	UserID    int    `json:"user_id"`
	Rating    int    `json:"rating"`
	Comment   string `json:"comment"`
}

var reviews []Review
var nextID = 1

func reviewHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(reviews)
	case http.MethodPost:
		var rv Review
		json.NewDecoder(r.Body).Decode(&rv)
		rv.ID = nextID
		nextID++
		reviews = append(reviews, rv)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(rv)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", reviewHandler)
	fmt.Println("review-service running on :9008")
	http.ListenAndServe(":9008", nil)
}
