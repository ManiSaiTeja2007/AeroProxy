package discovery

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ManiSaiTeja2007/aeroproxy/internal/logger"
	"github.com/ManiSaiTeja2007/aeroproxy/internal/proxy"
	"go.uber.org/zap"
)

func isAuthorized(r *http.Request, token string) bool {
	if token == "" {
		return true
	}
	candidate := r.Header.Get("X-Admin-Token")
	if candidate == "" {
		auth := r.Header.Get("Authorization")
		if after, ok := strings.CutPrefix(auth, "Bearer "); ok {
			candidate = after
		}
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(token)) == 1
}

// AddBackendRequest represents the schema for adding a backend.
type AddBackendRequest struct {
	URL string `json:"url"`
}

// RegisterDiscoveryAPI wires the /backends/list and POST /backends/add handlers to the provided mux.
// If ADMIN_TOKEN is set, POST /backends/add requires X-Admin-Token or Authorization: Bearer <token>.
func RegisterDiscoveryAPI(mux *http.ServeMux, pool *proxy.ServerPool, onAdd func(string)) {
	adminToken := os.Getenv("ADMIN_TOKEN")
	mux.HandleFunc("/backends/list", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		backends := pool.GetBackends()
		list := make([]string, 0, len(backends))
		for _, b := range backends {
			list = append(list, b.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(list)
	})

	mux.HandleFunc("/backends/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		if !isAuthorized(r, adminToken) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var req AddBackendRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logger.Log.Error("Failed to decode add backend request", zap.Error(err))
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		var timeout time.Duration
		backends := pool.GetBackends()
		if len(backends) > 0 {
			timeout = backends[0].TripDuration
		}

		_, err := proxy.RegisterBackendURL(pool, req.URL, timeout)
		if err != nil {
			logger.Log.Error("Invalid backend URL in request", zap.String("url", req.URL), zap.Error(err))
			http.Error(w, "Invalid URL", http.StatusBadRequest)
			return
		}

		logger.Log.Info("Backend server dynamically registered via API", zap.String("url", req.URL))

		if onAdd != nil {
			onAdd(req.URL)
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("Backend added successfully"))
	})
}
