package server

import (
	"log"
	"net/http"
	"os"
	"time"

	"go-final-project/pkg/api"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	Logger     *log.Logger
	HttpServer *http.Server
}

func Router(logI *log.Logger) *Server {
	r := chi.NewRouter()
	r.HandleFunc("/*", api.HandlerIndex)

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	var server = &Server{
		Logger: logI,
		HttpServer: &http.Server{
			Addr:         ":" + port,
			Handler:      r,
			ErrorLog:     logI,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
	return server
}
