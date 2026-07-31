package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Coupon struct {
	ID       int     `json:"id"`
	Code     string  `json:"code"`
	Discount float64 `json:"discount"`
	Active   bool    `json:"active"`
}

var coupons []Coupon
var nextID = 1

func couponHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(coupons)
	case http.MethodPost:
		var c Coupon
		json.NewDecoder(r.Body).Decode(&c)
		c.ID = nextID
		nextID++
		coupons = append(coupons, c)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(c)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", couponHandler)
	fmt.Println("coupon-service running on :9009")
	http.ListenAndServe(":9009", nil)
}
