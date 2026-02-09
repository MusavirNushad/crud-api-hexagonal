package server

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type server struct {
	ServerConfig serverConfig
	Server *http.Server
	Router *mux.Router
}

type Server interface{
	Start()
	Logger(next http.Handler) http.Handler
	Stop(ctx context.Context) error
	RegisterLogger()
}


func NewServer(config serverConfig, router *mux.Router) Server {
	srv := &http.Server{
		Addr: config.Port,
		Handler: router,
	}
	return &server{
		ServerConfig: config,
		Server: srv,
		Router: router,
	}
}

func (s *server) Start() {
	log.Printf("Starting server on port %s", s.ServerConfig.Port)
	if err := s.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Could not start server on the port %s: %v", s.ServerConfig.Port, err)
	}
}

func (s *server) Stop(ctx context.Context) error {
	log.Println("Shutting down the server...")
	return s.Server.Shutdown(ctx)
}

func (s *server) RegisterLogger() {
	s.Router.Use(s.Logger)
}





