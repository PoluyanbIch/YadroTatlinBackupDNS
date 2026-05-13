package main

import (
	"encoding/json"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"dns-manager/internal/dns"
)

type DNSRequest struct {
	IP string `json:"ip"`
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{w, http.StatusOK}
		next.ServeHTTP(rw, r)

		slog.Info("Request processed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.statusCode,
			"duration", time.Since(start),
			"remote_ip", r.RemoteAddr,
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func main() {
	resolvPath := flag.String("file", "/etc/resolv.conf", "Path to resolv.conf")
	port := flag.String("port", ":8080", "Server port")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	manager := dns.NewManager(*resolvPath)
	mux := http.NewServeMux()

	mux.HandleFunc("/api/dns", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			servers, err := manager.List()
			if err != nil {
				slog.Error("Failed to list DNS servers", "error", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(map[string]interface{}{"servers": servers})

		case http.MethodPost:
			var req DNSRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}
			if err := manager.Add(req.IP); err != nil {
				slog.Warn("Failed to add DNS server", "ip", req.IP, "error", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusCreated)

		case http.MethodDelete:
			var req DNSRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}
			if err := manager.Remove(req.IP); err != nil {
				slog.Warn("Failed to remove DNS server", "ip", req.IP, "error", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	server := &http.Server{
		Addr:    *port,
		Handler: loggingMiddleware(mux),
	}

	slog.Info("Starting DNS Manager Server", "port", *port, "file", *resolvPath)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
