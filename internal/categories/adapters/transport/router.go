package transport

import(
	"github.com/gorilla/mux"
)

type Router struct {
	Router *mux.Router
	Handler CategoryHandler
}


func NewRouter(r *mux.Router, h CategoryHandler) Router {
	return Router{
		Router: r,
		Handler: h,
	}
}

func (r *Router) RegisterRoutes() {
CategoriesRouter := r.Router.PathPrefix("/categories").Subrouter()
	CategoriesRouter.HandleFunc("/list", r.Handler.ListCategory).Methods("GET")
	CategoriesRouter.HandleFunc("/create", r.Handler.CreateCategory).Methods("POST")
}

