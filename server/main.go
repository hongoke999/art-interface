package main

import (
	"fmt"
	"log"
	"net/http"
)

// Handler for the home page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Serve the HTML file
	http.ServeFile(w, r, "web/index.html")
}

// Start the server
func main() {
	// Serve static files (CSS, JS)
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/web/", http.StripPrefix("/web/", fs))

	// Define HTTP routes 
	http.HandleFunc("/", homeHandler) // Serve index.html

	// Start the server on port 8080
	port := ":8080"
	fmt.Println("Server running at http://localhost" + port)
	log.Fatal(http.ListenAndServe(port, nil))
}