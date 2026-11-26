package handler

import (
	"fmt"
	stdmath "math"
	"net/http"
	"strconv"

	mathsvc "fixtureapi/internal/math"
)

type MathResponse struct {
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
	Result    float64 `json:"result"`
}

type MathHandler struct {
	calc mathsvc.Calculator
}

func NewMathHandler(calc mathsvc.Calculator) *MathHandler {
	return &MathHandler{
		calc: calc,
	}
}

func (h *MathHandler) Add(w http.ResponseWriter, r *http.Request) {
	if h.calc == nil {
		writeError(w, http.StatusInternalServerError, "calculator not configured")
		return
	}
	h.handleOperation(w, r, "add", h.calc.Add)
}

func (h *MathHandler) Multiply(w http.ResponseWriter, r *http.Request) {
	if h.calc == nil {
		writeError(w, http.StatusInternalServerError, "calculator not configured")
		return
	}
	h.handleOperation(w, r, "multiply", h.calc.Multiply)
}

func (h *MathHandler) handleOperation(w http.ResponseWriter, r *http.Request, opName string, op func(float64, float64) float64) {
	a, b, err := parseMathOperands(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result := op(a, b)
	if stdmath.IsNaN(result) || stdmath.IsInf(result, 0) {
		writeError(w, http.StatusBadRequest, "calculation result out of range")
		return
	}

	writeJSON(w, http.StatusOK, MathResponse{
		Operation: opName,
		A:         a,
		B:         b,
		Result:    result,
	})
}

func parseMathOperands(r *http.Request) (float64, float64, error) {
	query := r.URL.Query()
	rawA := query.Get("a")
	if rawA == "" {
		return 0, 0, fmt.Errorf("missing required query parameter 'a'")
	}
	rawB := query.Get("b")
	if rawB == "" {
		return 0, 0, fmt.Errorf("missing required query parameter 'b'")
	}

	a, err := strconv.ParseFloat(rawA, 64)
	if err != nil || stdmath.IsNaN(a) || stdmath.IsInf(a, 0) {
		return 0, 0, fmt.Errorf("invalid query parameter 'a': must be a finite number")
	}

	b, err := strconv.ParseFloat(rawB, 64)
	if err != nil || stdmath.IsNaN(b) || stdmath.IsInf(b, 0) {
		return 0, 0, fmt.Errorf("invalid query parameter 'b': must be a finite number")
	}

	return a, b, nil
}
