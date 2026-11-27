package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	StatusCode http.ResponseWriter
	Success    bool
	message    string
	data       interface{}
}

func Json(w http.ResponseWriter, StatusCode int, success bool, message string, data struct{}) {
	response := &Response{
		w, success, message, data,
	}
	json, err := json.Marshal(response)
	if err != nil {
		log.Printf("Failed to decode Json data %v", err)
	}
	http.Error(w, "Server error", http.StatusInternalServerError)
	w.Header().Add("Content-type", "application/json")
	w.WriteHeader(StatusCode)
	w.Write(json)
}
