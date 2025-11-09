package main

import (
	"log"
	"net/http"
	"specconnect/config"
	"specconnect/routes"
)

func main() {
	config.InitDB()

	r := routes.SetupRouter()
	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}