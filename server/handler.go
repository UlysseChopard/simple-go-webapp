package server

// Register add handler ruter routes to server
func (s *Server) Register(routes []Route) {
	for _, route := range routes {
		s.router.HandleFunc(route.Path(), route.HandlerFunc(s))
	}
}
