// Package main is the starting point of a Go program
package main

// Import required packages
import (
	"fmt"       // For printing output to console or HTTP response
	"net/http"  // For building the HTTP server and handling requests
)

// handler is a function that handles requests to the root route "/"
func handler(w http.ResponseWriter, r *http.Request) {
	// Fprintln writes "Hello from Go!" to the HTTP response
	// 'w' is the response writer that sends data back to the client
	fmt.Fprintln(w, "Hello from Go!")
}

func main() {
	// http.HandleFunc maps the "/" route to the handler function
	// Any HTTP GET/POST request to "/" will trigger handler
	http.HandleFunc("/", handler)

	// Print to console so we know the server is running
	fmt.Println("Server running at http://localhost:8080")

	// Start the HTTP server on port 8080
	// The second parameter 'nil' uses the default ServeMux
	// ListenAndServe blocks execution until the server is stopped or errors
	err := http.ListenAndServe(":8080", nil)

	// If server fails to start, print the error
	if err != nil {
		fmt.Println("Server failed:", err)
	}
}
