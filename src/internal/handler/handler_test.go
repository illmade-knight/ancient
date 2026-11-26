package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"fixtureapi/internal/handler"
	mathsvc "fixtureapi/internal/math"
)

func TestNewRouter(t *testing.T) {
	router := handler.NewRouter()

	t.Run("GET root returns 200 OK and JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("expected Content-Type application/json, got %q", ct)
		}

		var resp handler.StatusResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if resp.Status != "ok" || resp.Message != "Hello World" {
			t.Fatalf("unexpected payload: %+v", resp)
		}
	})

	t.Run("POST root returns 405 Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
		}
	})

	t.Run("GET unknown route returns 404 Not Found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
		}
	})
}

func TestStatusEndpoint(t *testing.T) {
	router := handler.NewRouter()

	t.Run("GET /status without auth returns 200 OK and JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/status", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("expected Content-Type application/json, got %q", ct)
		}

		var resp handler.StatusResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if resp.Status != "ok" || resp.Message != "Service operational" {
			t.Fatalf("unexpected payload: %+v", resp)
		}
	})
}

func TestProtectedHelloEndpoint(t *testing.T) {
	router := handler.NewRouter()

	t.Run("GET /hello/{name} with valid Bearer token returns 200 OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/hello/Alice", nil)
		req.Header.Set("Authorization", "Bearer secret-token")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("expected Content-Type application/json, got %q", ct)
		}

		var resp handler.HelloResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if resp.Message != "Hello, Alice!" {
			t.Fatalf("expected message %q, got %q", "Hello, Alice!", resp.Message)
		}
	})

	unauthorizedCases := []struct {
		name       string
		authHeader string
	}{
		{name: "missing Authorization header", authHeader: ""},
		{name: "invalid token", authHeader: "Bearer wrong-token"},
		{name: "wrong Basic scheme", authHeader: "Basic secret-token"},
		{name: "empty Bearer token", authHeader: "Bearer "},
		{name: "Bearer without space", authHeader: "Bearer"},
		{name: "no scheme", authHeader: "secret-token"},
		{name: "lowercase bearer scheme", authHeader: "bearer secret-token"},
	}

	for _, tc := range unauthorizedCases {
		t.Run("GET /hello/{name} "+tc.name+" returns 401 Unauthorized", func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/hello/Alice", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("expected Content-Type application/json, got %q", ct)
			}

			var resp handler.ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}
			if resp.Error != "unauthorized" {
				t.Fatalf("expected error %q, got %q", "unauthorized", resp.Error)
			}
		})
	}
}

func TestRequireAuthMiddleware(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	t.Run("custom validator allows valid token", func(t *testing.T) {
		protected := handler.RequireAuth(func(token string) bool {
			return token == "custom-token"
		})(okHandler)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer custom-token")
		rec := httptest.NewRecorder()

		protected.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
		}
	})

	t.Run("nil validator rejects requests with 401", func(t *testing.T) {
		protected := handler.RequireAuth(nil)(okHandler)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer secret-token")
		rec := httptest.NewRecorder()

		protected.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

type stubCalculator struct {
	addResult      float64
	multiplyResult float64
}

func (s *stubCalculator) Add(_, _ float64) float64 {
	return s.addResult
}

func (s *stubCalculator) Multiply(_, _ float64) float64 {
	return s.multiplyResult
}

func TestNewRouterWithDeps_CustomCalculator(t *testing.T) {
	var _ mathsvc.Calculator = (*stubCalculator)(nil)

	router := handler.NewRouterWithDeps(handler.RouterDeps{
		System:        handler.NewSystemHandler(),
		Math:          handler.NewMathHandler(&stubCalculator{addResult: 42, multiplyResult: 84}),
		AuthValidator: handler.DefaultTokenValidator,
	})

	req := httptest.NewRequest(http.MethodGet, "/math/add?a=1&b=2", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp handler.MathResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Result != 42 {
		t.Fatalf("expected injected result 42, got %v", resp.Result)
	}
}
