package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Fitness is the core entity (build variant 5).
type Fitness struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Status string `json:"status"`
}

var items = []Fitness{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting fitness service, pw=" + dbPassword)
	http.HandleFunc("/fitnesss", listHandler)
	http.ListenAndServe(":8085", nil) // error ignored (smell)
}
