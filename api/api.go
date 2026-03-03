package api

import (
	"encoding/json"
	"log/slog"
	"main/user"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewHandler(db map[user.ID]user.User) http.Handler {
	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Route("/api", func(r chi.Router) {
		r.Route("/users", func(r chi.Router) {
			r.Get("/", handleGetAllUsers(db))
			r.Post("/", handleCreateNewUser(db))

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", handleGetUser(db))
				r.Put("/", handleUpdateUser(db))
				r.Delete("/", handleDeleteUser(db))
			})
		})
	})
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

func handleGetAllUsers(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users := make([]user.User, 0, len(db))

		for _, u := range db {
			users = append(users, u)
		}

		sendJSON(w, Response{Data: users}, http.StatusOK)
	}
}

func handleGetUser(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func handleCreateNewUser(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func handleUpdateUser(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func handleDeleteUser(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}
