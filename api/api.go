package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewHandler() http.Handler {
	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Route("/api", func(r chi.Router) {
		r.Route("/users", func(r chi.Router) {
			r.Get("/", handleGetAllUsers())
			r.Post("/", handleCreateNewUser())

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", handleGetUser())
				r.Put("/", handleUpdateUser())
				r.Delete("/", handleDeleteUser())
			})
		})
	})

	r.Get("/api/users", handleGetAllUsers())
	r.Get("/api/users/{id}", handleGetUser())
	r.Post("/api/users", handleCreateNewUser())
	r.Put("/api/users/{id}", handleUpdateUser())
	r.Delete("/api/users/{id}", handleDeleteUser())

	return r
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, resp Response, status int) {
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("failed to marshal json data", "error", err)
		sendJSON(w, Response{Error: "somenthing went wrong"}, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("failed to write response to client", "error", err)
		return
	}
}

func handleGetAllUsers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func handleGetUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func handleCreateNewUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func handleUpdateUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func handleDeleteUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}
