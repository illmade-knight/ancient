package handler

import (
	"net/http"

	mathsvc "fixtureapi/internal/math"
)

type SystemEndpoints interface {
	Root(w http.ResponseWriter, r *http.Request)
	Status(w http.ResponseWriter, r *http.Request)
	Hello(w http.ResponseWriter, r *http.Request)
}

type MathEndpoints interface {
	Add(w http.ResponseWriter, r *http.Request)
	Multiply(w http.ResponseWriter, r *http.Request)
}

type RouterDeps struct {
	System        SystemEndpoints
	Math          MathEndpoints
	AuthValidator TokenValidator
}

func RegisterRoutes(mux *http.ServeMux, deps RouterDeps) {
	if mux == nil {
		return
	}

	authMiddleware := RequireAuth(deps.AuthValidator)

	if deps.System != nil {
		mux.HandleFunc("GET /{$}", deps.System.Root)
		mux.HandleFunc("GET /status", deps.System.Status)
		mux.Handle("GET /hello/{name}", authMiddleware(http.HandlerFunc(deps.System.Hello)))
	}

	if deps.Math != nil {
		mux.HandleFunc("GET /math/add", deps.Math.Add)
		mux.HandleFunc("GET /math/multiply", deps.Math.Multiply)
	}
}

func NewRouter() http.Handler {
	return NewRouterWithDeps(RouterDeps{
		System:        NewSystemHandler(),
		Math:          NewMathHandler(mathsvc.NewCalculator()),
		AuthValidator: DefaultTokenValidator,
	})
}

func NewRouterWithDeps(deps RouterDeps) http.Handler {
	mux := http.NewServeMux()
	RegisterRoutes(mux, deps)
	return mux
}
