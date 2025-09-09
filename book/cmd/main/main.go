package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"book/pkg/routes" 
)

func main() {
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)

	log.Println("🚀 Server starting on port 9010...")
	log.Fatal(http.ListenAndServe(":9010", r))
}
