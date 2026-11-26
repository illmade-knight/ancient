package handler_test

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"fixtureapi/internal/handler"
)

func TestMathEndpoints(t *testing.T) {
	router := handler.NewRouter()

	successCases := []struct {
		name      string
		target    string
		operation string
		wantA     float64
		wantB     float64
		wantRes   float64
	}{
		{
			name:      "add positive integers",
			target:    "/math/add?a=10&b=20",
			operation: "add",
			wantA:     10,
			wantB:     20,
			wantRes:   30,
		},
		{
			name:      "add negative numbers",
			target:    "/math/add?a=-5&b=-3",
			operation: "add",
			wantA:     -5,
			wantB:     -3,
			wantRes:   -8,
		},
		{
			name:      "add decimals",
			target:    "/math/add?a=1.5&b=2.25",
			operation: "add",
			wantA:     1.5,
			wantB:     2.25,
			wantRes:   3.75,
		},
		{
			name:      "multiply positive integers",
			target:    "/math/multiply?a=6&b=7",
			operation: "multiply",
			wantA:     6,
			wantB:     7,
			wantRes:   42,
		},
		{
			name:      "multiply negative and positive",
			target:    "/math/multiply?a=-4&b=2.5",
			operation: "multiply",
			wantA:     -4,
			wantB:     2.5,
			wantRes:   -10,
		},
		{
			name:      "multiply by zero",
			target:    "/math/multiply?a=123.45&b=0",
			operation: "multiply",
			wantA:     123.45,
			wantB:     0,
			wantRes:   0,
		},
	}

	for _, tc := range successCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("expected Content-Type application/json, got %q", ct)
			}

			var resp handler.MathResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if resp.Operation != tc.operation {
				t.Fatalf("expected operation %q, got %q", tc.operation, resp.Operation)
			}
			if resp.A != tc.wantA || resp.B != tc.wantB || math.Abs(resp.Result-tc.wantRes) > 1e-9 {
				t.Fatalf("unexpected response: %+v", resp)
			}
		})
	}

	badRequestCases := []struct {
		name   string
		target string
	}{
		{name: "add missing a", target: "/math/add?b=5"},
		{name: "add missing b", target: "/math/add?a=5"},
		{name: "add missing both", target: "/math/add"},
		{name: "add empty a", target: "/math/add?a=&b=5"},
		{name: "add non-numeric a", target: "/math/add?a=abc&b=5"},
		{name: "add non-numeric b", target: "/math/add?a=5&b=xyz"},
		{name: "add NaN input", target: "/math/add?a=NaN&b=5"},
		{name: "add Inf input", target: "/math/add?a=Inf&b=5"},
		{name: "multiply missing a", target: "/math/multiply?b=5"},
		{name: "multiply missing b", target: "/math/multiply?a=5"},
		{name: "multiply non-numeric b", target: "/math/multiply?a=5&b=invalid"},
		{name: "multiply Inf input", target: "/math/multiply?a=5&b=-Inf"},
		{name: "multiply overflow", target: "/math/multiply?a=1e308&b=10"},
	}

	for _, tc := range badRequestCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("expected Content-Type application/json, got %q", ct)
			}

			var resp handler.ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode error response: %v", err)
			}
			if resp.Error == "" {
				t.Fatal("expected non-empty error message")
			}
		})
	}

	t.Run("POST /math/add returns 405 Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/math/add?a=1&b=2", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
		}
	})

	t.Run("POST /math/multiply returns 405 Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/math/multiply?a=1&b=2", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
		}
	})
}

func TestMathHandler_NilCalculator(t *testing.T) {
	h := handler.NewMathHandler(nil)

	for _, target := range []struct {
		name   string
		handle func(http.ResponseWriter, *http.Request)
	}{
		{name: "add", handle: h.Add},
		{name: "multiply", handle: h.Multiply},
	} {
		t.Run(target.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/math/"+target.name+"?a=1&b=2", nil)
			rec := httptest.NewRecorder()

			target.handle(rec, req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
			}
		})
	}
}
