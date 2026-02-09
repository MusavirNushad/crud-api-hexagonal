package transport

import "github.com/gorilla/mux"

type Router struct {
	Router  *mux.Router
	Handler UserHandler
}

func NewRouter(r *mux.Router, h UserHandler) Router {
	return Router{Router: r, Handler: h}
}

func (r Router) RegisterRoutes() {
	r.Router.HandleFunc("/signup", r.Handler.CreateUser).Methods("POST")
	r.Router.HandleFunc("/login", r.Handler.AuthenticateUser).Methods("POST")
}
