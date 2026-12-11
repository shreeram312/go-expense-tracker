package httpapi

import "net/http"



func handleHealth(w http.ResponseWriter,r *http.Request){
	writeJson(w,http.StatusOK,map[string]string{
	"status":"ok"})
}

