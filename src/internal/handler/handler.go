package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type StatusResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type HelloResponse struct {
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type TokenValidator func(string) bool

func DefaultTokenValidator(token string) bool {
	return token == "secret-token"
}

func RequireAuth(validator TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			token, ok := strings.CutPrefix(authHeader, "Bearer ")
			if !ok || token == "" || validator == nil || !validator(token) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(ErrorResponse{
					Error: "unauthorized",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", RootHandler)
	mux.HandleFunc("GET /status", StatusHandler)
	mux.Handle("GET /hello/{name}", RequireAuth(DefaultTokenValidator)(http.HandlerFunc(HelloHandler)))
	return mux
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(StatusResponse{
		Status:  "ok",
		Message: "Hello World",
	})
}

func StatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(StatusResponse{
		Status:  "ok",
		Message: "Service operational",
	})
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(HelloResponse{
		Message: fmt.Sprintf("Hello, %s!", name),
	})
}
