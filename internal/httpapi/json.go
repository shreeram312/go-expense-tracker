package httpapi

import (
	"encoding/json"
	"net/http"
)



func writeJson(w http.ResponseWriter, status int, data any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}


func writeError(w http.ResponseWriter, status int, msg string){
	writeJson(w,status,map[string]string{"error":msg})
	
}