package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type routeRequest struct {
	Prompt string `json:"prompt"`
}

type routeResponse struct {
	Handler string `json:"handler"`
	Prefix  string `json:"prefix"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "serve" {
		fmt.Fprintln(os.Stderr, "usage: prouter serve --rules routes.ini")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	rulesPath := fs.String("rules", "routes.ini", "path to route rules")
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	rulesFile, err := os.Open(*rulesPath)
	if err != nil {
		log.Fatalf("open rules: %v", err)
	}
	defer rulesFile.Close()
	rules, err := ParseRules(rulesFile)
	if err != nil {
		log.Fatalf("parse rules: %v", err)
	}
	router := NewRouter(rules, log.Printf)
	mux := http.NewServeMux()
	mux.HandleFunc("/route", routeHandler(router))
	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening addr=%s rules=%d", *addr, len(rules))
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func routeHandler(router *Router) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
			return
		}
		var req routeRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
			return
		}
		if req.Prompt == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "prompt required"})
			return
		}
		decision := router.Route(req.Prompt)
		if !decision.Matched {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "no route"})
			return
		}
		writeJSON(w, http.StatusOK, routeResponse{Handler: decision.Handler, Prefix: decision.Prefix})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
