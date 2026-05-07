package callbacksweb

import (
	"encoding/json"
	"net/http"
	"strings"

	cbi "github.com/fireflyframework/fireflyframework-go/callbacks/interfaces"
)

// Handler returns an http.Handler exposing CRUD on Targets and a
// read-only listing of Attempts. The route prefix is /callbacks.
func Handler(store cbi.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/callbacks/targets", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			out, err := store.ListTargets(r.Context())
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, out)
		case http.MethodPost:
			var t cbi.Target
			if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			saved, err := store.UpsertTarget(r.Context(), t)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusCreated, saved)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/callbacks/targets/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/callbacks/targets/")
		switch r.Method {
		case http.MethodGet:
			t, err := store.GetTarget(r.Context(), id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, t)
		case http.MethodDelete:
			if err := store.DeleteTarget(r.Context(), id); err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/callbacks/attempts/", func(w http.ResponseWriter, r *http.Request) {
		eventID := strings.TrimPrefix(r.URL.Path, "/callbacks/attempts/")
		out, err := store.ListAttempts(r.Context(), eventID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, out)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
