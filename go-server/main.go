package main

import (
	"fmt"
	"log"
	"net/http"
)

func createServerHandler(port string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Greetings from server running on port %s!", port)
	}
}

func startServer(port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", createServerHandler(port))
	
	log.Printf("Launching server on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Printf("Error on port %s: %v", port, err)
	}
}

func main() {
	ports := []string{"4040", "5050"}
	
	for _, port := range ports {
		go startServer(port)
	}
	
	// Keep main goroutine alive
	<-make(chan struct{})
}