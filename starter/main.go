package main

import (
	"fmt"
	"log"
	"net/http"

	"tailscale.com/tsnet"
)

func main() {
	srv := &tsnet.Server{Hostname: "lab-portal"}
	defer srv.Close()

	ln, err := srv.Listen("tcp", ":80")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		// Step 2: replace this greeting with the caller's Tailscale login and device.
		fmt.Fprintln(w, "Hello from your tailnet")
	})

	// Step 3: add /admin. Allow only one Tailscale login.
	// Deny every other user and every tagged device with 403.

	log.Fatal(http.Serve(ln, mux))
}
