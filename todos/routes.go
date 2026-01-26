package todos

import (
	"github.com/UlysseChopard/simple-go-webapp/server"
)

// Routes declares todos routes
var Routes = []server.Route{
	server.Route{Method: "GET", Pattern: "/", HandlerFunc: index},
	server.Route{Method: "GET", Pattern: "/todos", HandlerFunc: get},
	server.Route{Method: "POST", Pattern: "/todos", HandlerFunc: create},
	server.Route{Method: "PATCH", Pattern: "/todos/{todo}", HandlerFunc: setCompleted},
	server.Route{Method: "DELETE", Pattern: "/todos/{todo}", HandlerFunc: remove},
}
