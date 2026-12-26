package repository

import (
	"math"
	"testing"

	"StackStats/services/data/internal/models"
	"StackStats/services/data/internal/testutil"
)

func TestRound2(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want float64
	}{
		{1.234, 1.23},
		{1.235, 1.24},
		{50, 50},
		{0, 0},
		{99.999, 100},
	}
	for _, tc := range cases {
		if got := round2(tc.in); got != tc.want {
			t.Fatalf("round2(%v)=%v, want %v", tc.in, got, tc.want)
		}
	}
}

func canonicalOrSelf(tag string) string {
	if name, ok := models.CanonicalTechTag(tag); ok {
		return name
	}
	return tag
}

// referenceSolved — чистая эталонная реализация формулы solved%% (без Mongo).
// Алиасы сворачиваются в каноническое имя; повтор одного канона в вопросе не считается дважды.
func referenceSolved(questions []models.Question, tracked []string) map[string]testutil.ExpectedSolved {
	allowed := make(map[string]struct{}, len(tracked))
	for _, tag := range tracked {
		allowed[tag] = struct{}{}
	}
	type agg struct{ total, answered int32 }
	byTag := map[string]*agg{}
	for _, q := range questions {
		seen := map[string]struct{}{}
		for _, tag := range q.Tags {
			if _, ok := allowed[tag]; !ok {
				continue
			}
			name := canonicalOrSelf(tag)
			if _, dup := seen[name]; dup {
				continue
			}
			seen[name] = struct{}{}
			a := byTag[name]
			if a == nil {
				a = &agg{}
				byTag[name] = a
			}
			a.total++
			if q.IsAnswered {
				a.answered++
			}
		}
	}
	out := make(map[string]testutil.ExpectedSolved, len(byTag))
	for tag, a := range byTag {
		pct := 0.0
		if a.total > 0 {
			pct = round2(float64(a.answered) / float64(a.total) * 100)
		}
		out[tag] = testutil.ExpectedSolved{
			Tag: tag, Total: a.total, Answered: a.answered, SolvedPercent: pct,
		}
	}
	return out
}

func referenceEngagement(questions []models.Question, tracked []string) map[string]testutil.ExpectedEngagement {
	allowed := make(map[string]struct{}, len(tracked))
	for _, tag := range tracked {
		allowed[tag] = struct{}{}
	}
	type agg struct{ count, answers, views int64 }
	byTag := map[string]*agg{}
	for _, q := range questions {
		seen := map[string]struct{}{}
		for _, tag := range q.Tags {
			if _, ok := allowed[tag]; !ok {
				continue
			}
			name := canonicalOrSelf(tag)
			if _, dup := seen[name]; dup {
				continue
			}
			seen[name] = struct{}{}
			a := byTag[name]
			if a == nil {
				a = &agg{}
				byTag[name] = a
			}
			a.count++
			a.answers += int64(q.AnswerCount)
			a.views += int64(q.ViewCount)
		}
	}
	out := make(map[string]testutil.ExpectedEngagement, len(byTag))
	for tag, a := range byTag {
		out[tag] = testutil.ExpectedEngagement{
			Tag:            tag,
			AverageAnswers: round2(float64(a.answers) / float64(a.count)),
			AverageViews:   round2(float64(a.views) / float64(a.count)),
		}
	}
	return out
}

func assertSolved(t *testing.T, got map[string]testutil.ExpectedSolved, want []testutil.ExpectedSolved) {
	t.Helper()
	for _, row := range want {
		g, ok := got[row.Tag]
		if !ok {
			t.Fatalf("missing solved tag %s", row.Tag)
		}
		if g.Total != row.Total || g.Answered != row.Answered || g.SolvedPercent != row.SolvedPercent {
			t.Fatalf("solved[%s]=%+v, want %+v", row.Tag, g, row)
		}
	}
}

func assertEngagement(t *testing.T, got map[string]testutil.ExpectedEngagement, want []testutil.ExpectedEngagement) {
	t.Helper()
	for _, row := range want {
		g, ok := got[row.Tag]
		if !ok {
			t.Fatalf("missing engagement tag %s", row.Tag)
		}
		if math.Abs(g.AverageAnswers-row.AverageAnswers) > 1e-9 ||
			math.Abs(g.AverageViews-row.AverageViews) > 1e-9 {
			t.Fatalf("engagement[%s]=%+v, want %+v", row.Tag, g, row)
		}
	}
}

func TestGoldenAnalyticsReferenceFormulas(t *testing.T) {
	t.Parallel()
	qs := testutil.GoldenQuestions()

	solved := referenceSolved(qs, models.TrackedTechTags)
	assertSolved(t, solved, testutil.ExpectedSolvedByTech())
	if _, ok := solved["cobol"]; ok {
		t.Fatal("cobol must be excluded from tracked analytics")
	}

	eng := referenceEngagement(qs, models.TrackedTechTags)
	assertEngagement(t, eng, testutil.ExpectedEngagementByTech())
}

func TestAliasAnalyticsReferenceFormulas(t *testing.T) {
	t.Parallel()
	qs := testutil.AliasQuestions()

	solved := referenceSolved(qs, models.TrackedTechTags)
	assertSolved(t, solved, testutil.ExpectedAliasSolvedByTech())
	if _, ok := solved["js"]; ok {
		t.Fatal("alias js must collapse into javascript")
	}
	if _, ok := solved["golang"]; ok {
		t.Fatal("alias golang must collapse into go")
	}

	eng := referenceEngagement(qs, models.TrackedTechTags)
	assertEngagement(t, eng, testutil.ExpectedAliasEngagementByTech())
}
