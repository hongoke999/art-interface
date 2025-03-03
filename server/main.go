package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"gitea.koodsisu.fi/chakahongoke/art-interface.git/core"
)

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

// Handler for encoding endpoint
func encodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Invalid request method"}`, http.StatusMethodNotAllowed)
		return
	}

	var req Request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Input == "" {
		http.Error(w, `{"error": "Invalid input: ensure the request is a valid JSON with 'input' field"}`, http.StatusBadRequest)
		return
	}

	encodedOutput, err := encodeArt(req.Input)
	if err != nil {
		log.Println("Encoding error:", err)
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	response := Response{Result: encodedOutput}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func encodeArt(input string) (string, error) {
	// Encoding logic here
	encoded, err := core.Encode(input)
	if err != nil {
		return "", fmt.Errorf("encoding failed: %w", err)
	}
	return encoded, nil
}

// Handler for the decoder endpoint 
func decoderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Invalid request method"}`, http.StatusMethodNotAllowed)
		return
	}

	var req DecodeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.EncodedText == "" {
		http.Error(w, `{"error": "Invalid request format or empty input"}`, http.StatusBadRequest)
		return
	}

	decodedText, err := decodeArt(req.EncodedText)
	if err != nil {
		log.Println("Decoding error:", err)
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	resp := DecodeResponse{DecodedText: decodedText}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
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
		notFoundHandler(w, r)
		return
	}
	// Serve the HTML file
	http.ServeFile(w, r, "web/index.html")
}

// Custom 404 handler
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	errorMsg := fmt.Sprintf("404 - %s endpoint does not exist.", r.URL.Path)
	json.NewEncoder(w).Encode(map[string]string{"error": errorMsg})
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
	
	// Configure the HTTP server with timeouts
	server := &http.Server{
		Addr:         ":8080",
		Handler:      loggingMiddleware(mux), // Attach logging middleware
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	log.Println("Server running at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}





