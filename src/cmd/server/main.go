package main

import (
	"log"
	"net/http"

	"fixtureapi/internal/handler"
)

func main() {
	router := handler.NewRouter()
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
