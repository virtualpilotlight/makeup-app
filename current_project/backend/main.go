package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
)

// event is one makeup item.
type event struct {
	ID          string `json:"ID"`
	Title       string `json:"Title,omitempty"`
	Description string `json:"Description,omitempty"`
}

// In-memory dummy database: it resets every time the server restarts.
var (
	mu     sync.Mutex // requests run concurrently, so guard the slice
	nextID = 2
	events = []event{
		{
			ID:          "1",
			Title:       "Glaze #1 by Inn Beauty",
			Description: "plumping gloss oil hybrid, translucent red, candy apple flavor",
		},
	}
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("write response:", err)
	}
}

// findEvent returns the index of the event, or -1. Caller must hold mu.
func findEvent(id string) int {
	for i, e := range events {
		if e.ID == id {
			return i
		}
	}
	return -1
}

func decodeEvent(w http.ResponseWriter, r *http.Request) (event, bool) {
	var e event
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, "send JSON with Title and Description", http.StatusBadRequest)
		return e, false
	}
	return e, true
}

func createEvent(w http.ResponseWriter, r *http.Request) {
	e, ok := decodeEvent(w, r)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	e.ID = strconv.Itoa(nextID)
	nextID++
	events = append(events, e)
	writeJSON(w, http.StatusCreated, e)
}

func getOneEvent(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	i := findEvent(mux.Vars(r)["id"])
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, events[i])
}

func getAllEvents(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	writeJSON(w, http.StatusOK, events)
}

// updateEvent changes only the fields that were sent.
func updateEvent(w http.ResponseWriter, r *http.Request) {
	update, ok := decodeEvent(w, r)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	i := findEvent(mux.Vars(r)["id"])
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	if update.Title != "" {
		events[i].Title = update.Title
	}
	if update.Description != "" {
		events[i].Description = update.Description
	}
	writeJSON(w, http.StatusOK, events[i])
}

func deleteEvent(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	mu.Lock()
	defer mu.Unlock()
	i := findEvent(id)
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	events = append(events[:i], events[i+1:]...)
	fmt.Fprintf(w, "The event with ID %v has been deleted, oops and/or yay!", id)
}

func homeLink(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Welcome home!")
}

// allowFrontend lets the dev frontend, on another port, read responses.
func allowFrontend(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/", homeLink).Methods("GET")
	router.HandleFunc("/events", createEvent).Methods("POST")
	router.HandleFunc("/events", getAllEvents).Methods("GET")
	router.HandleFunc("/events/{id}", getOneEvent).Methods("GET")
	router.HandleFunc("/events/{id}", updateEvent).Methods("PATCH")
	router.HandleFunc("/events/{id}", deleteEvent).Methods("DELETE")

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", allowFrontend(router)))
}
