package httpapi

import (
	"expense-tracker/internal/store"
	"net/http"
)

type Server struct {
	expenses *store.MemoryStore
}


func NewServer(expenses *store.MemoryStore) *Server {
	return &Server{
		expenses: expenses,
	}
}

func(s *Server) Routes() http.Handler{

	mux:=http.NewServeMux()

	mux.HandleFunc("GET /health",handleHealth)

	return mux
}