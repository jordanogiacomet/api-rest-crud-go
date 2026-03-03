package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"main/user"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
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
		idStr := chi.URLParam(r, "id")
		parsed, err := uuid.Parse(idStr)
		if err != nil {
			sendJSON(w, Response{Error: "invalid uuid"}, http.StatusBadRequest)
			return
		}

		id := user.ID(parsed)

		user, ok := db[id]
		if !ok {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}
		sendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func handleCreateNewUser(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1000)
		data, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				sendJSON(w, Response{Error: "body too large"}, http.StatusRequestEntityTooLarge)
				return
			}
			slog.Error("failed to read user json", "error", err)
			sendJSON(w, Response{Error: "something went wrong"}, http.StatusInternalServerError)
			return
		}
		var u user.User
		if err := json.Unmarshal(data, &u); err != nil {
			sendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		if err := validateUser(u); err != nil {
			sendJSON(w, Response{Error: err.Error()}, http.StatusBadRequest)
			return
		}

		newID := user.ID(uuid.New())

		db[newID] = u

		sendJSON(w, Response{
			Data: map[string]any{
				"id":   uuid.UUID(newID).String(),
				"user": u,
			},
		}, http.StatusCreated)
	}
}

func handleUpdateUser(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1000)
		data, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				sendJSON(w, Response{Error: "body too large"}, http.StatusRequestEntityTooLarge)
				return
			}
			slog.Error("failed to read user json", "error", err)
			sendJSON(w, Response{Error: "something went wrong"}, http.StatusInternalServerError)
			return
		}

		idStr := chi.URLParam(r, "id")
		parsed, err := uuid.Parse(idStr)
		if err != nil {
			sendJSON(w, Response{Error: "invalid uuid"}, http.StatusBadRequest)
			return
		}

		id := user.ID(parsed)
		if ok := exists(db, id); !ok {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		u := db[id]

		if err := json.Unmarshal(data, &u); err != nil {
			sendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		if err := validateUser(u); err != nil {
			sendJSON(w, Response{Error: err.Error()}, http.StatusBadRequest)
			return
		}
		db[id] = u
		sendJSON(w, Response{Data: u}, http.StatusOK)
	}
}

func handleDeleteUser(db map[user.ID]user.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		parsed, err := uuid.Parse(idStr)
		if err != nil {
			sendJSON(w, Response{Error: "invalid uuid"}, http.StatusBadRequest)
			return
		}

		id := user.ID(parsed)

		if ok := deleteUser(db, id); !ok {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func deleteUser(db map[user.ID]user.User, id user.ID) bool {
	if _, ok := db[id]; !ok {
		return false
	}
	delete(db, id)
	return true
}

func exists(db map[user.ID]user.User, id user.ID) bool {
	if _, ok := db[id]; !ok {
		return false
	}
	return true
}

func validateUser(u user.User) error {
	if strings.TrimSpace(u.FirstName) == "" {
		return errors.New("first_name is required")
	}
	if strings.TrimSpace(u.LastName) == "" {
		return errors.New("last_name is required")
	}

	if strings.TrimSpace(u.Biography) == "" {
		return errors.New("biography is required")
	}
	return nil
}
