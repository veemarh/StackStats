package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"StackStats/services/data/internal/cache"
	"StackStats/services/data/internal/models"
	"StackStats/services/data/internal/repository"
)

type Server struct {
	repo   *repository.QuestionRepo
	logger *slog.Logger
	mux    *http.ServeMux
	cache  *cache.Store
}

func New(repo *repository.QuestionRepo, logger *slog.Logger, store *cache.Store) *Server {
	s := &Server{repo: repo, logger: logger, mux: http.NewServeMux(), cache: store}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return withCORS(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/stats", s.handleStats)
	s.mux.HandleFunc("/api/popularity", s.handlePopularity)
	s.mux.HandleFunc("/api/engagement", s.handleEngagement)
	s.mux.HandleFunc("/api/analysis", s.handleStats)
	s.mux.HandleFunc("/api/questions/count", s.handleQuestionsCount)
	s.mux.HandleFunc("/api/questions", s.handleQuestions)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	s.serveCached(w, r, "stats", "failed to build analysis", func() (any, error) {
		return s.repo.Analysis(r.Context())
	})
}

func (s *Server) handlePopularity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	s.serveCached(w, r, "popularity", "failed to build popularity analysis", func() (any, error) {
		technologies, err := s.repo.PopularityByMonth(r.Context())
		if err != nil {
			return nil, err
		}
		return map[string]any{"technologies": technologies}, nil
	})
}

func (s *Server) handleEngagement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	s.serveCached(w, r, "engagement", "failed to build engagement analysis", func() (any, error) {
		metrics, err := s.repo.EngagementByTechnology(r.Context())
		if err != nil {
			return nil, err
		}
		return map[string]any{"technologies": metrics}, nil
	})
}

func (s *Server) handleQuestions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleListQuestions(w, r)
	case http.MethodPost:
		s.handleSaveQuestions(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleQuestionsCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var fromUnix, toUnix int64
	if raw := r.URL.Query().Get("from"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 0 {
			writeErr(w, http.StatusBadRequest, "invalid from")
			return
		}
		fromUnix = n
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 0 {
			writeErr(w, http.StatusBadRequest, "invalid to")
			return
		}
		toUnix = n
	}
	n, err := s.repo.CountByCreationRange(r.Context(), fromUnix, toUnix)
	if err != nil {
		s.logger.Error("count questions failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "failed to count questions")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"count": n})
}

func (s *Server) handleListQuestions(w http.ResponseWriter, r *http.Request) {
	limit := int64(1000)
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 {
			limit = n
		}
	}
	s.serveCached(w, r, "questions:"+strconv.FormatInt(limit, 10), "failed to list questions", func() (any, error) {
		items, err := s.repo.List(r.Context(), limit)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items}, nil
	})
}

func (s *Server) handleSaveQuestions(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Questions []models.Question `json:"questions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	saved, duplicates, err := s.repo.SaveMany(r.Context(), body.Questions)
	if err != nil {
		s.logger.Error("save questions failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "failed to save questions")
		return
	}
	if saved > 0 {
		s.cache.Clear()
	}
	writeJSON(w, http.StatusOK, map[string]int32{
		"saved":      saved,
		"duplicates": duplicates,
	})
}

func (s *Server) serveCached(
	w http.ResponseWriter,
	r *http.Request,
	key string,
	errMsg string,
	compute func() (any, error),
) {
	if body, ok := s.cache.Get(key); ok {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Cache", "HIT")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
		return
	}

	payload, err := compute()
	if err != nil {
		s.logger.Error(errMsg, "err", err)
		writeErr(w, http.StatusInternalServerError, errMsg)
		return
	}

	body, err := json.Marshal(payload)
	if err != nil {
		s.logger.Error("marshal cached payload failed", "err", err)
		writeErr(w, http.StatusInternalServerError, errMsg)
		return
	}
	body = append(body, '\n')
	s.cache.Set(key, body)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", "MISS")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
