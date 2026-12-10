package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"StackStats/services/data/internal/models"
	"StackStats/services/data/internal/repository"
)

type Server struct {
	repo   *repository.QuestionRepo
	logger *slog.Logger
	mux    *http.ServeMux
}

func New(repo *repository.QuestionRepo, logger *slog.Logger) *Server {
	s := &Server{repo: repo, logger: logger, mux: http.NewServeMux()}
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
	stats, err := s.repo.Analysis(r.Context())
	if err != nil {
		s.logger.Error("analysis failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "failed to build analysis")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handlePopularity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	technologies, err := s.repo.PopularityByMonth(r.Context())

	if err != nil {
		s.logger.Error("popularity analysis failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "failed to build popularity analysis")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"technologies": technologies})
}

func (s *Server) handleEngagement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	metrics, err := s.repo.EngagementByTechnology(r.Context())
	if err != nil {
		s.logger.Error("engagement analysis failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "failed to build engagement analysis")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"technologies": metrics})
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
	items, err := s.repo.List(r.Context(), limit)
	if err != nil {
		s.logger.Error("list questions failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "failed to list questions")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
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
	writeJSON(w, http.StatusOK, map[string]int32{
		"saved":      saved,
		"duplicates": duplicates,
	})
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
