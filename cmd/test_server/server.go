package main

import (
	"net/http"
	"log"
)


func main() {
	fs := http.FileServer(http.Dir("../web_crawler"))
	http.Handle("/", fs)

	log.Println("Starting local server on http://localhost:8080")
	// Start the server. It will run until you stop it (Ctrl+C).
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
