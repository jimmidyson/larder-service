// Package httpapi serves the Larder contract (larder-api's openapi.json)
// over HTTP.
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	larder "github.com/jimmidyson/larder-api"

	"github.com/jimmidyson/larder-service/internal/store"
)

// The kinds of problem the service answers with (the README lists them).
const (
	problemNotFound = "/problems/not-found"
	problemInvalid  = "/problems/invalid"
)

// New returns the service's handler over a store.
func New(s *store.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, s.List())
	})
	mux.HandleFunc("POST /items", func(w http.ResponseWriter, r *http.Request) {
		var n larder.NewItem
		if !read(w, r, &n) {
			return
		}
		if err := n.Validate(); err != nil {
			problem(w, http.StatusBadRequest, problemInvalid, "Not a valid item", err.Error())
			return
		}
		write(w, http.StatusCreated, s.Add(n))
	})
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		it, err := s.Get(r.PathValue("id"))
		if err != nil {
			failed(w, r, err)
			return
		}
		write(w, http.StatusOK, it)
	})
	mux.HandleFunc("POST /items/{id}/consume", func(w http.ResponseWriter, r *http.Request) {
		var c larder.Consume
		if !read(w, r, &c) {
			return
		}
		if c.Quantity < 1 {
			problem(w, http.StatusBadRequest, problemInvalid, "Not a valid quantity", "quantity must be at least 1")
			return
		}
		it, err := s.Consume(r.PathValue("id"), c.Quantity)
		if err != nil {
			failed(w, r, err)
			return
		}
		write(w, http.StatusOK, it)
	})
	mux.HandleFunc("DELETE /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Delete(r.PathValue("id")); err != nil {
			failed(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// read decodes a request's JSON body, answering 400 itself when it cannot.
func read(w http.ResponseWriter, r *http.Request, into any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		problem(w, http.StatusBadRequest, problemInvalid, "Not valid JSON for this call", err.Error())
		return false
	}
	return true
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// failed answers for an error of the store.
func failed(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		problem(w, http.StatusNotFound, problemNotFound, "No such item", "there is no item "+r.PathValue("id"))
		return
	}
	if errors.Is(err, store.ErrNotEnough) {
		problem(w, http.StatusBadRequest, problemInvalid, "Not enough left", err.Error())
		return
	}
	problem(w, http.StatusInternalServerError, "about:blank", "Internal error", err.Error())
}

func problem(w http.ResponseWriter, status int, kind, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(larder.Problem{Type: kind, Title: title, Status: status, Detail: detail})
}
