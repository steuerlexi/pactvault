// Command pactpilot startet den PactPilot-Server (API + später eingebettete SPA).
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	// Routen werden in den Stories A-04+ verdrahtet.

	log.Printf("pactpilot listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
