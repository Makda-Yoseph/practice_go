package main

import (
	"fmt"
	"net/http"
	"time"
)

// 1. recoverPanic catches any unexpected crash in inner handlers/middleware
func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Connection", "close")
				app.serverError(w, fmt.Errorf("%s", err))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// 2. logRequest logs every incoming request and how long it took
func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Pass the request down to the next handler (enableCORS -> mux)
		next.ServeHTTP(w, r)

		// Runs on the way OUT after the handler finishes
		duration := time.Since(start)
		fmt.Printf("%s - %s %s (%v)\n", r.RemoteAddr, r.Method, r.URL.Path, duration)
	})
}

// 3. enableCORS adds headers so web browsers/frontends can talk to this API
func (app *application) enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from any origin during development (or put your frontend URL like "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONs")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle browser preflight OPTIONS requests immediately
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
