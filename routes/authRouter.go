package routes

import "github.com/gorilla/mux"

func AuthRoutes(router *mux.Router) {
	router.HandleFunc("user/signup", controller.Signup())
}
