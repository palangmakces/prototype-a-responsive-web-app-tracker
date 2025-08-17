package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// App structure
type App struct {
	Router *mux.Router
}

// Tracker structure
type Tracker struct {
	ID    string `json:"id,omitempty"`
	URL   string `json:"url,omitempty"`
	Title string `json:"title,omitempty"`
}

// TrackerCollection structure
type TrackerCollection []Tracker

// Initialize app
func (a *App) Initialize() {
	a.Router = mux.NewRouter()
	a.initializeRoutes()
}

// Initialize routes
func (a *App) initializeRoutes() {
	a.Router.HandleFunc("/trackers", getTrackers).Methods("GET")
	a.Router.HandleFunc("/trackers/{id}", getTracker).Methods("GET")
	a.Router.HandleFunc("/trackers", createTracker).Methods("POST")
	a.Router.HandleFunc("/trackers/{id}", updateTracker).Methods("PUT")
	a.Router.HandleFunc("/trackers/{id}", deleteTracker).Methods("DELETE")
}

// Run app
func (a *App) Run(addr string) {
	fmt.Printf("Starting app on port %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, a.Router))
}

// Get all trackers
func getTrackers(w http.ResponseWriter, r *http.Request) {
	trackers := TrackerCollection{
		Tracker{ID: "1", URL: "https://www.google.com", Title: "Google"},
		Tracker{ID: "2", URL: "https://www.bing.com", Title: "Bing"},
	}
	json.NewEncoder(w).Encode(trackers)
}

// Get tracker by id
func getTracker(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	tracker := Tracker{ID: id, URL: "https://www.google.com", Title: "Google"}
	json.NewEncoder(w).Encode(tracker)
}

// Create new tracker
func createTracker(w http.ResponseWriter, r *http.Request) {
	var tracker Tracker
	_ = json.NewDecoder(r.Body).Decode(&tracker)
	tracker.ID = "3"
	json.NewEncoder(w).Encode(tracker)
}

// Update existing tracker
func updateTracker(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	tracker := Tracker{ID: id, URL: "https://www.updated.com", Title: "Updated"}
	json.NewEncoder(w).Encode(tracker)
}

// Delete tracker by id
func deleteTracker(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	w.Write([]byte("Tracker with ID " + id + " deleted"))
}

func main() {
	a := App{}
	a.Initialize()
	a.Run(":8000")
}