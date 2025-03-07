package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"gitea.koodsisu.fi/chakahongoke/art-interface.git/core"
)

// TemplateData holds dynamic content for the template
type TemplateData struct {
	Title        string
	Heading      string
	OutputHeader string
	DecodedArt   string
	StatusMessage string
}

// Request structure for decoding input
type DecodeRequest struct {
	EncodedText string `json:"encoded_text"`
}

// Response structure for decoding output 
type DecodeResponse struct {
	DecodedText string `json:"decoded_text"`
	Error 			string `json:"error,omitempty"`
}

// Request structure
type Request struct {
	Input string `json:"input"`
}

// Response structure
type Response struct {
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
}

// Load and parse templates
var tmpl = template.Must(template.ParseFiles("web/index.html")) // Declare the template

// Handler for encoding endpoint
func encodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Invalid request method"}`, http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Get input from form
	decodedText := r.FormValue("encodedText")
	if decodedText == "" {
		http.Error(w, "Input text is required", http.StatusBadRequest)
		return
	}

	encodedOutput, err := encodeArt(decodedText)
	if err != nil {
		log.Println("Encoding error:", err)
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	// Also render the template with updated output
	data := TemplateData{
		Title:        "Art Interface",
		Heading:      "Text-Based Art Generator",
		OutputHeader: "Encoded Art",
		DecodedArt:   encodedOutput,
		StatusMessage: "Encoding successful!",
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

func encodeArt(input string) (string, error) {
	// Encoding logic here
	encoded, err := core.Encode(input)
	if err != nil {
		return "", fmt.Errorf("encoding failed: %w", err)
	}
	return encoded, nil
}

func decoderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Get input from form
	encodedText := r.FormValue("encodedText")
	if encodedText == "" {
		http.Error(w, "Input text is required", http.StatusBadRequest)
		return
	}

	// Process the input
	decodedText, err := decodeArt(encodedText)
	if err != nil {
		log.Println("Decoding error:", err)
		http.Error(w, fmt.Sprintf("Decoding error: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	// Render the updated template with the output
	data := TemplateData{
		Title:        "Art Interface",
		Heading:      "Text-Based Art Generator",
		OutputHeader: "Decoded Art",
		DecodedArt:   decodedText,
		StatusMessage: "Decoding successful!",
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

func decodeArt(encoded string) (string, error) {
	decoded, err := core.Decode(encoded)
	if err != nil {
		return "", fmt.Errorf("decoding failed: %w", err)
	}
	return decoded, nil
}

// Middleware to log requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[%s] %s %s", r.Method, r.URL.Path, time.Since(start))
		next.ServeHTTP(w, r)
	})
}

// Handler for the home page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { // Ensure only "/" is allowed
		notFoundHandler(w)
		return
	}
	// Serve the HTML file
	// http.ServeFile(w, r, "web/index.html")

	// Example dynamic data (can be modified as needed)
	data := TemplateData{
		Title:        "Art Interface",
		Heading:      "Text-Based Art Generator",
		OutputHeader: "Generated Art",
		DecodedArt:   "",
		StatusMessage: "",
	}

	// Execute the template
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

// Custom 404 handler
func notFoundHandler(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "404 - Page Not Found"})
}

// Middleware Chaining Function
func chainMiddleware(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- { // Apply middlewares in reverse order
		handler = middlewares[i](handler)
	}
	return handler
}


// Start the server
func main() {
	// Create a new ServeMux (router)
	mux := http.NewServeMux()

	// Serve static files (CSS, JS, images)
	fs := http.FileServer(http.Dir("web")) // "web" is the folder containing CSS/JS
	mux.Handle("/web/", http.StripPrefix("/web/", fs))

	// Define routes
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/decoder", decoderHandler)
	mux.HandleFunc("/encoder", encodeHandler)

	// Apply multiple middlewares dynamically
	middlewareStack := chainMiddleware(
		mux,
		loggingMiddleware,
	)
	
	// Configure the HTTP server with timeouts
	server := &http.Server{
		Addr:         ":8080",
		Handler:      middlewareStack, 
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	log.Println("Server running at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
