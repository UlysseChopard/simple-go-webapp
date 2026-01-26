package server

import (
	"errors"
	"log"
	"net/http"

	"github.com/cvilsmeier/sqinn-go/v2"
)

// Server represents a server
type Server struct {
	addr   string
	router *http.ServeMux
	Db     *sqinn.Sqinn
}

// New create and returns an APIServer
func New(addr string, db *sqinn.Sqinn) *Server {
	return &Server{addr: addr, Db: db, router: http.NewServeMux()}
}

// Run starts an http.Server
func (s *Server) Run() error {
	middlewares := MiddlewareChain(s.RequestLoggerMiddleware)
	Server := http.Server{
		Addr:    s.addr,
		Handler: middlewares(s.router),
	}

	log.Printf("Server has started %s", s.addr)
	err := Server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		log.Printf("Server closed\n")
	} else if err != nil {
		log.Printf("error starting Server: %s\n", err)
	}
	return err
}
