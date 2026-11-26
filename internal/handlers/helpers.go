package handlers

import (
	"encoding/json"
	"net/http"
)

/*
 package-level utilities that set the Content-Type header, 
    write the status code, and encode the response body.
*/
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
    writeJSON(w, status, map[string]string{"error": msg})
}   

