package repository_test

import (
	"context"
	"log/slog"
	"testing"

	"StackStats/services/data/internal/repository"
	"StackStats/services/data/internal/testutil"
)

func openRepo(t *testing.T) (*repository.QuestionRepo, func()) {
	t.Helper()
	coll, cleanup := testutil.OpenTestCollection(t)
	repo := repository.NewQuestionRepo(coll, slog.Default())
	if err := repo.EnsureIndexes(context.Background()); err != nil {
		cleanup()
		t.Fatalf("ensure indexes: %v", err)
	}
	return repo, cleanup
}

func TestAnalysisMatchesGolden(t *testing.T) {
	repo, cleanup := openRepo(t)
	defer cleanup()
	ctx := context.Background()

	saved, dup, err := repo.SaveMany(ctx, testutil.GoldenQuestions())
	if err != nil {
		t.Fatal(err)
	}
	if saved != 4 || dup != 0 {
		t.Fatalf("saved=%d duplicates=%d", saved, dup)
	}

	analysis, err := repo.Analysis(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if analysis.TotalQuestions != 4 {
		t.Fatalf("total_questions=%d, want 4", analysis.TotalQuestions)
	}

	got := map[string]struct {
		total, answered int32
		pct             float64
	}{}
	for _, row := range analysis.Solved.ByTech {
		got[row.Tag] = struct {
			total, answered int32
			pct             float64
		}{row.Total, row.Answered, row.SolvedPercent}
	}
	for _, want := range testutil.ExpectedSolvedByTech() {
		row, ok := got[want.Tag]
		if !ok {
			t.Fatalf("missing tag %s in analysis", want.Tag)
		}
		if row.total != want.Total || row.answered != want.Answered || row.pct != want.SolvedPercent {
			t.Fatalf("tag %s: got %+v want %+v", want.Tag, row, want)
		}
	}
	if _, ok := got["cobol"]; ok {
		t.Fatal("cobol must not appear in solved analytics")
	}
}

func TestEngagementMatchesGolden(t *testing.T) {
	repo, cleanup := openRepo(t)
	defer cleanup()
	ctx := context.Background()

	if _, _, err := repo.SaveMany(ctx, testutil.GoldenQuestions()); err != nil {
		t.Fatal(err)
	}

	rows, err := repo.EngagementByTechnology(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]struct{ answers, views float64 }{}
	for _, row := range rows {
		got[row.Tag] = struct{ answers, views float64 }{row.AverageAnswers, row.AverageViews}
	}
	for _, want := range testutil.ExpectedEngagementByTech() {
		row, ok := got[want.Tag]
		if !ok {
			t.Fatalf("missing engagement tag %s", want.Tag)
		}
		if row.answers != want.AverageAnswers || row.views != want.AverageViews {
			t.Fatalf("engagement[%s]=%+v want answers=%v views=%v",
				want.Tag, row, want.AverageAnswers, want.AverageViews)
		}
	}
}

func TestPopularityMatchesGolden(t *testing.T) {
	repo, cleanup := openRepo(t)
	defer cleanup()
	ctx := context.Background()

	if _, _, err := repo.SaveMany(ctx, testutil.GoldenQuestions()); err != nil {
		t.Fatal(err)
	}

	rows, err := repo.PopularityByMonth(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]map[string]int64{}
	for _, row := range rows {
		points := make(map[string]int64, len(row.Points))
		for _, p := range row.Points {
			points[p.Date] = p.Count
		}
		got[row.Tag] = points
	}
	for _, want := range testutil.ExpectedPopularityByTech() {
		points, ok := got[want.Tag]
		if !ok {
			t.Fatalf("missing popularity tag %s", want.Tag)
		}
		if len(points) != len(want.Points) {
			t.Fatalf("popularity[%s] points=%v want %v", want.Tag, points, want.Points)
		}
		for date, count := range want.Points {
			if points[date] != count {
				t.Fatalf("popularity[%s][%s]=%d want %d", want.Tag, date, points[date], count)
			}
		}
	}
}

func TestSaveManyDeduplicatesByLink(t *testing.T) {
	repo, cleanup := openRepo(t)
	defer cleanup()
	ctx := context.Background()

	qs := testutil.GoldenQuestions()[:1]
	if _, _, err := repo.SaveMany(ctx, qs); err != nil {
		t.Fatal(err)
	}
	saved, dup, err := repo.SaveMany(ctx, qs)
	if err != nil {
		t.Fatal(err)
	}
	if saved != 0 || dup != 1 {
		t.Fatalf("saved=%d duplicates=%d, want 0/1", saved, dup)
	}
}

func TestAliasesCanonicalizedAndDeduped(t *testing.T) {
	repo, cleanup := openRepo(t)
	defer cleanup()
	ctx := context.Background()

	if _, _, err := repo.SaveMany(ctx, testutil.AliasQuestions()); err != nil {
		t.Fatal(err)
	}

	analysis, err := repo.Analysis(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gotSolved := map[string]struct {
		total, answered int32
		pct             float64
	}{}
	for _, row := range analysis.Solved.ByTech {
		gotSolved[row.Tag] = struct {
			total, answered int32
			pct             float64
		}{row.Total, row.Answered, row.SolvedPercent}
	}
	for _, want := range testutil.ExpectedAliasSolvedByTech() {
		row, ok := gotSolved[want.Tag]
		if !ok {
			t.Fatalf("missing canonical tag %s", want.Tag)
		}
		if row.total != want.Total || row.answered != want.Answered || row.pct != want.SolvedPercent {
			t.Fatalf("alias solved %s: got %+v want %+v", want.Tag, row, want)
		}
	}
	for _, alias := range []string{"js", "golang", "react", "ts"} {
		if _, ok := gotSolved[alias]; ok {
			t.Fatalf("alias %s must not appear as a separate analytics tag", alias)
		}
	}

	engRows, err := repo.EngagementByTechnology(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gotEng := map[string]struct{ answers, views float64 }{}
	for _, row := range engRows {
		gotEng[row.Tag] = struct{ answers, views float64 }{row.AverageAnswers, row.AverageViews}
	}
	for _, want := range testutil.ExpectedAliasEngagementByTech() {
		row, ok := gotEng[want.Tag]
		if !ok {
			t.Fatalf("missing alias engagement tag %s", want.Tag)
		}
		if row.answers != want.AverageAnswers || row.views != want.AverageViews {
			t.Fatalf("alias engagement[%s]=%+v want %+v", want.Tag, row, want)
		}
	}

	popRows, err := repo.PopularityByMonth(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gotPop := map[string]map[string]int64{}
	for _, row := range popRows {
		points := make(map[string]int64, len(row.Points))
		for _, p := range row.Points {
			points[p.Date] = p.Count
		}
		gotPop[row.Tag] = points
	}
	for _, want := range testutil.ExpectedAliasPopularityByTech() {
		points, ok := gotPop[want.Tag]
		if !ok {
			t.Fatalf("missing alias popularity tag %s", want.Tag)
		}
		for date, count := range want.Points {
			if points[date] != count {
				t.Fatalf("alias popularity[%s][%s]=%d want %d", want.Tag, date, points[date], count)
			}
		}
	}
}
