package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

type contextKey string

const ownerContextKey contextKey = "owner"

type APIServer struct {
	listenAddr string
	keyToOwner map[string]string
	cronSecret string
	svc        *TrackerService
}

func NewAPIServer(listenAddr string, keyToOwner map[string]string, cronSecret string, svc *TrackerService) *APIServer {
	return &APIServer{
		listenAddr: listenAddr,
		keyToOwner: keyToOwner,
		cronSecret: cronSecret,
		svc:        svc,
	}
}

func (s *APIServer) Run() error {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./public"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})

	mux.HandleFunc("POST /api/track", s.authUser(s.handleTrack))
	mux.HandleFunc("GET /api/list", s.authUser(s.handleList))
	mux.HandleFunc("DELETE /api/products/{source}/{productCode}", s.authUser(s.handleDelete))

	mux.HandleFunc("POST /api/cron/check", s.authCron(s.handleCronCheck))

	slog.Info("Server start", "addr", s.listenAddr)
	return http.ListenAndServe(s.listenAddr, mux)
}

type trackRequest struct {
	TargetURL string `json:"target_url"`
}

func (s *APIServer) handleTrack(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req trackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	owner := getOwner(r.Context())
	product, err := s.svc.TrackNewProduct(r.Context(), owner, req.TargetURL)
	if err != nil {
		responseErr(w, err, "track product failed", "owner", owner, "url", req.TargetURL)
		return
	}

	slog.Info("product tracked",
		"owner", owner,
		"source", product.Source,
		"code", product.ProductCode,
		"price", product.CurrentPrice,
	)

	writeJSON(w, http.StatusOK, product)
}

func (s *APIServer) handleList(w http.ResponseWriter, r *http.Request) {
	owner := getOwner(r.Context())
	products, err := s.svc.GetUserProducts(r.Context(), owner)
	if err != nil {
		slog.Error("handle list failed", "owner", owner, "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}
	if products == nil {
		products = []Product{}
	}
	writeJSON(w, http.StatusOK, products)
}

func (s *APIServer) handleDelete(w http.ResponseWriter, r *http.Request) {
	owner := getOwner(r.Context())
	source := r.PathValue("source")
	productCode := r.PathValue("productCode")

	if err := s.svc.RemoveProduct(r.Context(), owner, source, productCode); err != nil {
		responseErr(w, err, "delete product failed", "owner", owner, "source", source, "code", productCode)
		return
	}

	slog.Info("product deleted", "owner", owner, "source", source, "code", productCode)
	w.WriteHeader(http.StatusNoContent)
}

func (s *APIServer) handleCronCheck(w http.ResponseWriter, r *http.Request) {
	summary, err := s.svc.CheckAllPrices(r.Context())
	if err != nil {
		slog.Error("cron check failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	slog.Info("cron check completed",
		"unique_checked", summary.TotalUniqueChecked,
		"dropped", summary.PriceDropped,
		"failed", summary.Failed,
	)
	writeJSON(w, http.StatusOK, summary)
}

func (s *APIServer) authUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provided := r.Header.Get("X-API-Key")
		var matchedOwner string

		for k, owner := range s.keyToOwner {
			if subtle.ConstantTimeCompare([]byte(provided), []byte(k)) == 1 {
				matchedOwner = owner
			}
		}

		if matchedOwner == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}

		ctx := context.WithValue(r.Context(), ownerContextKey, matchedOwner)
		next(w, r.WithContext(ctx))
	}
}

func (s *APIServer) authCron(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provided := r.Header.Get("X-Cron-Secret")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(s.cronSecret)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func getOwner(ctx context.Context) string {
	owner, _ := ctx.Value(ownerContextKey).(string)
	return owner
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func responseErr(w http.ResponseWriter, err error, logMsg string, attrs ...any) {
	allAttrs := append(attrs, "err", err)

	switch {
	case errors.Is(err, ErrInvalidURL):
		slog.Warn(logMsg, allAttrs...)
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "網址格式不正確",
		})
	case errors.Is(err, ErrProductNotFound):
		slog.Warn(logMsg, allAttrs...)
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "找不到該商品",
		})
	case errors.Is(err, ErrUpstreamFailed):
		slog.Error(logMsg, allAttrs...)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": "目前無回應，請稍後再試",
		})
	default:
		slog.Error(logMsg, allAttrs...)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "系統發生未預期錯誤，請稍後再試",
		})
	}
}
