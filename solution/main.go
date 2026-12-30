package main

import (
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"strings"
	"time"

	"tailscale.com/client/local"
	"tailscale.com/tsnet"
)

type caller struct {
	Login  string
	Device string
	Tagged bool
}

type identifyFunc func(*http.Request) (caller, error)

func main() {
	allow := flag.String("allow", "", "Tailscale login allowed to open /admin")
	flag.Parse()
	if strings.TrimSpace(*allow) == "" {
		log.Fatal("set -allow to your Tailscale login, for example: go run . -allow YOUR_LOGIN")
	}

	srv := &tsnet.Server{Hostname: "lab-portal"}
	defer srv.Close()

	ln, err := srv.Listen("tcp", ":80")
	if err != nil {
		log.Fatal(err)
	}
	lc, err := srv.LocalClient()
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Listening at http://lab-portal on your tailnet")
	httpServer := &http.Server{
		Handler:           newMux(tailscaleIdentify(lc), *allow),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Fatal(httpServer.Serve(ln))
}

func tailscaleIdentify(lc *local.Client) identifyFunc {
	return func(r *http.Request) (caller, error) {
		who, err := lc.WhoIs(r.Context(), r.RemoteAddr)
		if err != nil {
			return caller{}, err
		}
		return caller{
			Login:  who.UserProfile.LoginName,
			Device: who.Node.ComputedName,
			Tagged: who.Node.IsTagged(),
		}, nil
	}
}

func permitted(c caller, allowed string) bool {
	return !c.Tagged && c.Login != "" && strings.EqualFold(c.Login, allowed)
}

func newMux(identify identifyFunc, allowed string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		c, err := identify(r)
		if err != nil {
			http.Error(w, "could not identify caller", http.StatusInternalServerError)
			return
		}
		if c.Tagged {
			fmt.Fprintf(w, "You are a tagged device on %s\n", html.EscapeString(c.Device))
			return
		}
		fmt.Fprintf(w, "You are %s on %s\n", html.EscapeString(c.Login), html.EscapeString(c.Device))
	})
	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		c, err := identify(r)
		if err != nil || !permitted(c, allowed) {
			http.Error(w, "not allowed", http.StatusForbidden)
			return
		}
		fmt.Fprintln(w, "admin area")
	})
	return mux
}
