package routes

import (
	"github.com/brunofilhorj/go-webapi-example/internal/handlers"
	"github.com/brunofilhorj/go-webapi-example/internal/middlewares"
	"github.com/brunofilhorj/go-webapi-example/internal/webserver"
)

// Users registers user handlers.
type Users struct{}

func (Users) Routes() []webserver.Route {
	return []webserver.Route{
		webserver.HandleFunc("GET /users", handlers.ListUsers),
		webserver.HandleFunc("POST /users", handlers.CreateUser, middlewares.Auth),
	}
}
