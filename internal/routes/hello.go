package routes

import (
	"github.com/brunofilhorj/go-webapi-example/internal/handlers"
	"github.com/brunofilhorj/go-webapi-example/internal/webserver"
)

// Hello registers hello handlers.
type Hello struct{}

func (Hello) Routes() []webserver.Route {
	return []webserver.Route{
		webserver.HandleFunc("GET /hello", handlers.Hello),
	}
}
