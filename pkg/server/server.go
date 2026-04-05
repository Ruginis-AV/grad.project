package server

import (
	"log"
	"net/http"
	"strconv"

	"grad.project/pkg/api"
)

type Server struct {
	server *http.Server
	logger *log.Logger
}

func New(logger *log.Logger, addr string, port int) *Server {
	mux := http.NewServeMux()

	handle := api.New(logger)
	handle.Init(mux)

	server := &http.Server{
		Handler:  mux,
		Addr:     addr + ":" + strconv.Itoa(port),
		ErrorLog: logger,
	}

	return &Server{
		server: server,
		logger: logger,
	}
}

func (s *Server) Start() error {
	s.logger.Printf("server starts on %v\n", s.server.Addr)
	return s.server.ListenAndServe()
}
