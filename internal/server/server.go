package server

import (
	"log"
	"net/http"
	"my-go-project/internal/handler"
)

type Server struct {
	mux *http.ServeMux
}

func New() *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.HomeHandler)
	mux.HandleFunc("/api/hello", handler.HelloHandler)
	return &Server{mux: mux}
}

func (s *Server) Start(addr string) {
	log.Fatal(http.ListenAndServe(addr, s.mux))
}
