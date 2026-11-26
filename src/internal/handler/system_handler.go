package handler

import (
	"fmt"
	"net/http"
)

type StatusResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type HelloResponse struct {
	Message string `json:"message"`
}

type SystemHandler struct{}

func NewSystemHandler() *SystemHandler {
	return &SystemHandler{}
}

func (h *SystemHandler) Root(w http.ResponseWriter, r *http.Request) {
	RootHandler(w, r)
}

func (h *SystemHandler) Status(w http.ResponseWriter, r *http.Request) {
	StatusHandler(w, r)
}

func (h *SystemHandler) Hello(w http.ResponseWriter, r *http.Request) {
	HelloHandler(w, r)
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	writeJSON(w, http.StatusOK, StatusResponse{
		Status:  "ok",
		Message: "Hello World",
	})
}

func StatusHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, StatusResponse{
		Status:  "ok",
		Message: "Service operational",
	})
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	writeJSON(w, http.StatusOK, HelloResponse{
		Message: fmt.Sprintf("Hello, %s!", name),
	})
}
