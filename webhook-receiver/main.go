package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// webhook-receiver is a tiny HTTP server used by the Pact Broker webhook demo.
// It logs every request it receives, so a triggered webhook is visible.
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	logFile := os.Getenv("WEBHOOK_LOG")
	var logger *log.Logger
	if logFile != "" {
		f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			log.Fatalf("open webhook log: %v", err)
		}
		defer f.Close()
		logger = log.New(f, "", log.LstdFlags)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("read body: %v", err)
		}
		defer r.Body.Close()

		msg := fmt.Sprintf("%s %s\nHeaders: %v\nBody: %s\n", r.Method, r.URL.String(), r.Header, string(body))
		fmt.Print(msg)
		if logger != nil {
			logger.Print(msg)
		}

		w.WriteHeader(http.StatusOK)
	})

	addr := "0.0.0.0:" + port
	log.Printf("webhook receiver listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
