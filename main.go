package main

import (
	"encoding/json"
	routes "golang-jwt-project/routes"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()
	routes.AuthRoutes(router)
	routes.UserRoutes(router)
	router.HandleFunc("/api-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		err := json.NewEncoder(w).Encode(map[string]any{
			"status":  http.StatusAccepted,
			"message": "Access granted for api-1",
		})
		if err != nil {
			log.Fatal(err)
		}

	})
	router.HandleFunc("/api-1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(map[string]any{
			"status":  http.StatusAccepted,
			"message": "Access granted for api-2",
		})
		if err != nil {
			log.Fatal(err)
		}

	})
	if err := http.ListenAndServe(":8000", router); err != nil {
		log.Fatal("Can't start a server ", err)
	}
}
