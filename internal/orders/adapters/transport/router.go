package transport

import (
	"github.com/gorilla/mux"
)

type Router struct {
	Router  *mux.Router
	Handler OrderHandler
}

func NewRouter(r *mux.Router, h OrderHandler) Router {
	return Router{
		Router:  r,
		Handler: h,
	}
}

func (r *Router) RegisterRoutes() {
	ordersRouter := r.Router.PathPrefix("/orders").Subrouter()
	
	
	ordersRouter.HandleFunc("/create", r.Handler.CreateOrder).Methods("POST")
	
	
	ordersRouter.HandleFunc("/{id}", r.Handler.GetOrder).Methods("GET")
	
	
	ordersRouter.HandleFunc("/{id}/pay", r.Handler.PayOrder).Methods("PUT")
	

	ordersRouter.HandleFunc("/{id}/ship", r.Handler.ShipOrder).Methods("PUT")
	
	ordersRouter.HandleFunc("/{id}/address", r.Handler.ChangeAddress).Methods("PUT")
}


