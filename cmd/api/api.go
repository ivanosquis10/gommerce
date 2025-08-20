package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

type APIServer struct {
	addr string
}

func NewAPIServer(addr string) *APIServer {
	return &APIServer{addr: addr}
}

func (s *APIServer) Run() err {
	router := mux.NewRouter()

	// prefix
	router.PathPrefix("/api/v1").Subrouter()

	return http.ListenAndServe(s.addr, router)
}
