package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"StackStats/services/data/internal/cache"
	"StackStats/services/data/internal/httpapi"
	"StackStats/services/data/internal/models"
	"StackStats/services/data/internal/repository"
	"StackStats/services/data/internal/testutil"
)

func openAPI(t *testing.T) (*httpapi.Server, *repository.QuestionRepo, func()) {
	t.Helper()
	coll, cleanup := testutil.OpenTestCollection(t)
	repo := repository.NewQuestionRepo(coll, slog.Default())
	if err := repo.EnsureIndexes(context.Background()); err != nil {
		cleanup()
		t.Fatalf("ensure indexes: %v", err)
	}
	return httpapi.New(repo, slog.Default(), cache.New(time.Minute)), repo, cleanup
}

func TestHealthEndpoint(t *testing.T) {
	srv, _, cleanup := openAPI(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("body=%v", body)
	}
}

func TestStatsEngagementPopularityHTTP(t *testing.T) {
	srv, repo, cleanup := openAPI(t)
	defer cleanup()
	if _, _, err := repo.SaveMany(context.Background(), testutil.GoldenQuestions()); err != nil {
		t.Fatal(err)
	}

	t.Run("stats", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var analysis models.Analysis
		if err := json.NewDecoder(rec.Body).Decode(&analysis); err != nil {
			t.Fatal(err)
		}
		if analysis.TotalQuestions != 4 {
			t.Fatalf("total=%d", analysis.TotalQuestions)
		}
		byTag := map[string]models.SolvedByTech{}
		for _, row := range analysis.Solved.ByTech {
			byTag[row.Tag] = row
		}
		want := testutil.ExpectedSolvedByTech()[0] // python
		got := byTag["python"]
		if got.Total != want.Total || got.SolvedPercent != want.SolvedPercent {
			t.Fatalf("python=%+v want %+v", got, want)
		}
	})

	t.Run("engagement", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/engagement", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var payload struct {
			Technologies []models.EngagementByTech `json:"technologies"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		byTag := map[string]models.EngagementByTech{}
		for _, row := range payload.Technologies {
			byTag[row.Tag] = row
		}
		goRow := byTag["go"]
		if goRow.AverageAnswers != 1.5 || goRow.AverageViews != 90 {
			t.Fatalf("go engagement=%+v", goRow)
		}
	})

	t.Run("popularity", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/popularity", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		body, _ := io.ReadAll(rec.Body)
		var payload struct {
			Technologies []models.TechnologyPopularity `json:"technologies"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		byTag := map[string]map[string]int64{}
		for _, row := range payload.Technologies {
			points := map[string]int64{}
			for _, p := range row.Points {
				points[p.Date] = p.Count
			}
			byTag[row.Tag] = points
		}
		if byTag["javascript"]["2020-02"] != 1 {
			t.Fatalf("javascript popularity=%v", byTag["javascript"])
		}
	})
}

func TestAnalyticsCacheHitAndClearOnSave(t *testing.T) {
	srv, repo, cleanup := openAPI(t)
	defer cleanup()
	if _, _, err := repo.SaveMany(context.Background(), testutil.GoldenQuestions()); err != nil {
		t.Fatal(err)
	}

	first := httptest.NewRecorder()
	srv.Handler().ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/stats", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first status=%d", first.Code)
	}
	if first.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("first X-Cache=%q", first.Header().Get("X-Cache"))
	}

	second := httptest.NewRecorder()
	srv.Handler().ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/api/stats", nil))
	if second.Header().Get("X-Cache") != "HIT" {
		t.Fatalf("second X-Cache=%q", second.Header().Get("X-Cache"))
	}

	save := httptest.NewRecorder()
	saveReq := httptest.NewRequest(http.MethodPost, "/api/questions", jsonBody(t, map[string]any{
		"questions": []models.Question{{
			Title: "extra",
			Tags:  []string{"python"},
			Link:  "https://stackoverflow.com/q/extra-1",
		}},
	}))
	srv.Handler().ServeHTTP(save, saveReq)
	if save.Code != http.StatusOK {
		t.Fatalf("save status=%d body=%s", save.Code, save.Body.String())
	}

	third := httptest.NewRecorder()
	srv.Handler().ServeHTTP(third, httptest.NewRequest(http.MethodGet, "/api/stats", nil))
	if third.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("after save X-Cache=%q", third.Header().Get("X-Cache"))
	}
}

func TestQuestionsListAndCount(t *testing.T) {
	srv, repo, cleanup := openAPI(t)
	defer cleanup()
	if _, _, err := repo.SaveMany(context.Background(), testutil.GoldenQuestions()); err != nil {
		t.Fatal(err)
	}

	list := httptest.NewRecorder()
	srv.Handler().ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/questions?limit=10", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d", list.Code)
	}
	var payload struct {
		Items []models.Question `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Items) != 4 {
		t.Fatalf("items=%d", len(payload.Items))
	}

	count := httptest.NewRecorder()
	srv.Handler().ServeHTTP(count, httptest.NewRequest(http.MethodGet, "/api/questions/count?from=1577836800&to=1580515200", nil))
	if count.Code != http.StatusOK {
		t.Fatalf("count status=%d", count.Code)
	}
	var countBody map[string]int64
	if err := json.NewDecoder(count.Body).Decode(&countBody); err != nil {
		t.Fatal(err)
	}
	if countBody["count"] != 2 {
		t.Fatalf("count=%d, want 2", countBody["count"])
	}
}

func TestMethodNotAllowed(t *testing.T) {
	srv, _, cleanup := openAPI(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", rec.Code)
	}
}

func jsonBody(t *testing.T, v any) io.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(b)
}
