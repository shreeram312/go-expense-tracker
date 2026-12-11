package main

import (
	"expense-tracker/internal/httpapi"
	"expense-tracker/internal/store"
	"log"
	"net/http"
	"time"
)

func main() {

	st:=store.NewMemoryStore()
	api:=httpapi.NewServer(st)
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           api.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Listeneing on %s", srv.Addr)

	log.Fatal(srv.ListenAndServe())  

}
