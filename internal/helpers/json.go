package helpers

import (
	"encoding/json"
	"log"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

func WriteOK(w http.ResponseWriter, data any) {
	WriteJSON(w, data, http.StatusOK)
}

func WriteErr(w http.ResponseWriter, data any) {
	WriteJSON(w, data, http.StatusBadRequest)
}
