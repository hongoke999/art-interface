package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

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
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var req Request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Input == "" {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	encodedOutput := encodeArt(req.Input)

	response := Response{Result: encodedOutput}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func encodeArt(input string) string {
	// Encoding logic here
	encoded:= core.Encode(input)
	return encoded
}

// Handler for the decoder endpoint 
func decoderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Invalid request method"}`, http.StatusMethodNotAllowed)
		return
	}

	// Read the request body
	body, err := io.ReadAll(r.Body) 
	if err != nil {
		http.Error(w, `{"error": "Failed to read request body"}`, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse JSON request 
	var req DecodeRequest
	err = json.Unmarshal(body, &req)
	if err != nil || req.EncodedText == "" {
		http.Error(w, `{"error": "Invalid request format"}`, http.StatusBadRequest)
		return
	}

	// Process the encoded text using the decoder (placeholder function)
	decodedText, error := decodeArt(req.EncodedText)

	// Send response 
	// resp := DecodeResponse{DecodedText: decodedText}
	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusAccepted)
	// json.NewEncoder(w).Encode(resp)

	// Send response 
	resp := DecodeResponse{DecodedText: decodedText}
	w.Header().Set("Content-Type", "application/json")
	
	if error != nil {
		w.WriteHeader(http.StatusBadRequest)
	} else {
		w.WriteHeader(http.StatusAccepted)
	}
	json.NewEncoder(w).Encode(resp)
}

func decodeArt(encoded string) (string, error) {
	// Placeholder Logic (replce this with actual shapes-decoder logic)
	decoded, err := core.Decode(encoded)
	if err != nil {
		// return fmt.Sprintf("%s", err)
		return "", err
	}
	return decoded, nil
}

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
	http.HandleFunc("/decoder", decoderHandler) // Add decoder route
	http.HandleFunc("/encoder", encodeHandler) // Add encoder route

	// Start the server on port 8080
	port := ":8080"
	fmt.Println("Server running at http://localhost" + port)
	log.Fatal(http.ListenAndServe(port, nil))
}






