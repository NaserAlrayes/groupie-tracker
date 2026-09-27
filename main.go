package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Load the data once at startup. If the API is down, the site still
	// starts and tries again on the next request.
	if _, err := getArtists(); err != nil {
		log.Println("could not load data yet:", err)
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/artist/", artistHandler)
	http.HandleFunc("/api/search", searchHandler)
	http.HandleFunc("/static/", staticHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
