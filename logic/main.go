package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// user struct
type Citizen struct {
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	LastName   string `json:"last_name"`
}

type Response struct {
	Message string `json:"message"`
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// set status header
	w.Header().Set("Content-Type", "application/json")

	// set status code
	w.WriteHeader(http.StatusOK)

	// send the body
	resp := Response{Message: "Home handler "}

	json.NewEncoder(w).Encode(resp)
}

func StatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	resp := Response{Message: "All Systems Operational "}

	json.NewEncoder(w).Encode(resp)
}

func CreateCitizenHandler(w http.ResponseWriter, r *http.Request) {

	var c Citizen
	err := json.NewDecoder(r.Body).Decode(&c)

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("Got:", c.FirstName, c.MiddleName, c.LastName)
	w.Header().Add("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(c)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	fmt.Println("identity..")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", HomeHandler)
	mux.HandleFunc("GET /status/{$}", StatusHandler)
	mux.HandleFunc("POST /citizens/{$}", CreateCitizenHandler)

	// status
	http.ListenAndServe(":4000", logging(mux))
}
