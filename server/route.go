package server

import (
	"fmt"
	"net/http"
)

// ServerHandler defines type for retruning HandlerFunc
type Handler func(s *Server) http.HandlerFunc

// Route exposes structure for server registration
type Route struct {
	Method      string
	Pattern     string
	HandlerFunc Handler
}

// Path returns Route path definition for HandlerFunc
func (r Route) Path() string {
	return fmt.Sprintf("%s %s", r.Method, r.Pattern)
}
