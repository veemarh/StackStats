package testutil

import "StackStats/services/data/internal/models"

// Reference dataset for analytics checks.
//
// Expected results:
//
//	Solved:
//	  python:       total=2,    answered=1 -> 50%
//	  go:           total=2,    answered=2 -> 100%
//	  javascript:   total=1,    answered=0 -> 0%
//	  reactjs:      total=1,    answered=0 -> 0%
//
//	Engagement:
//	  go:           answers=(2+1)/2=1.5,  views=(100+80)/2=90
//	  python:       answers=(2+0)/2=1,    views=(100+50)/2=75
//	  javascript:   answers=0/1=0,        views=50/1=50
//	  reactjs:      answers=0/1=0,        views=50/1=50
//
//	Popularity:
//	  python:       2020-01->1,  2020-02 -> 1
//	  go:           2020-01->1,  2020-02 -> 1
//	  javascript:   2020-02->1
//	  reactjs:      2020-02->1
func GoldenQuestions() []models.Question {
	return []models.Question{
		{
			Title:        "Python list tips",
			Tags:         []string{"python", "go"},
			Link:         "https://stackoverflow.com/q/golden-1",
			CreationDate: 1577836800, // 2020-01-01 UTC
			AnswerCount:  2,
			ViewCount:    100,
			IsAnswered:   true,
		},
		{
			Title:        "Go routines",
			Tags:         []string{"go"},
			Link:         "https://stackoverflow.com/q/golden-2",
			CreationDate: 1580515200, // 2020-02-01 UTC
			AnswerCount:  1,
			ViewCount:    80,
			IsAnswered:   true,
		},
		{
			Title:        "Python vs JS",
			Tags:         []string{"python", "javascript", "reactjs"},
			Link:         "https://stackoverflow.com/q/golden-3",
			CreationDate: 1580515200, // 2020-02-01 UTC
			AnswerCount:  0,
			ViewCount:    50,
			IsAnswered:   false,
		},
		{
			Title:        "Ignored tag only",
			Tags:         []string{"cobol"},
			Link:         "https://stackoverflow.com/q/golden-4",
			CreationDate: 1577836800,
			AnswerCount:  5,
			ViewCount:    999,
			IsAnswered:   true,
		},
	}
}

// Dataset for checking canonical names and alias deduplication.
//
//	js+javascript -> javascript total=1
//	golang -> go
//	react -> reactjs
//	ts -> typescript
func AliasQuestions() []models.Question {
	return []models.Question{
		{
			Title:        "Vanilla JS aliases",
			Tags:         []string{"js", "javascript"},
			Link:         "https://stackoverflow.com/q/alias-1",
			CreationDate: 1577836800, // 2020-01-01 UTC
			AnswerCount:  2,
			ViewCount:    40,
			IsAnswered:   true,
		},
		{
			Title:        "Golang concurrency",
			Tags:         []string{"golang"},
			Link:         "https://stackoverflow.com/q/alias-2",
			CreationDate: 1580515200, // 2020-02-01 UTC
			AnswerCount:  1,
			ViewCount:    60,
			IsAnswered:   false,
		},
		{
			Title:        "React hooks",
			Tags:         []string{"react", "ts"},
			Link:         "https://stackoverflow.com/q/alias-3",
			CreationDate: 1580515200, // 2020-02-01 UTC
			AnswerCount:  3,
			ViewCount:    90,
			IsAnswered:   true,
		},
	}
}

type ExpectedSolved struct {
	Tag           string
	Total         int32
	Answered      int32
	SolvedPercent float64
}

func ExpectedSolvedByTech() []ExpectedSolved {
	return []ExpectedSolved{
		{Tag: "python", Total: 2, Answered: 1, SolvedPercent: 50},
		{Tag: "go", Total: 2, Answered: 2, SolvedPercent: 100},
		{Tag: "javascript", Total: 1, Answered: 0, SolvedPercent: 0},
		{Tag: "reactjs", Total: 1, Answered: 0, SolvedPercent: 0},
	}
}

func ExpectedAliasSolvedByTech() []ExpectedSolved {
	return []ExpectedSolved{
		{Tag: "javascript", Total: 1, Answered: 1, SolvedPercent: 100},
		{Tag: "go", Total: 1, Answered: 0, SolvedPercent: 0},
		{Tag: "reactjs", Total: 1, Answered: 1, SolvedPercent: 100},
		{Tag: "typescript", Total: 1, Answered: 1, SolvedPercent: 100},
	}
}

type ExpectedEngagement struct {
	Tag            string
	AverageAnswers float64
	AverageViews   float64
}

func ExpectedEngagementByTech() []ExpectedEngagement {
	return []ExpectedEngagement{
		{Tag: "go", AverageAnswers: 1.5, AverageViews: 90},
		{Tag: "python", AverageAnswers: 1, AverageViews: 75},
		{Tag: "javascript", AverageAnswers: 0, AverageViews: 50},
		{Tag: "reactjs", AverageAnswers: 0, AverageViews: 50},
	}
}

func ExpectedAliasEngagementByTech() []ExpectedEngagement {
	return []ExpectedEngagement{
		{Tag: "javascript", AverageAnswers: 2, AverageViews: 40},
		{Tag: "go", AverageAnswers: 1, AverageViews: 60},
		{Tag: "reactjs", AverageAnswers: 3, AverageViews: 90},
		{Tag: "typescript", AverageAnswers: 3, AverageViews: 90},
	}
}

type ExpectedPopularity struct {
	Tag    string
	Points map[string]int64
}

func ExpectedPopularityByTech() []ExpectedPopularity {
	return []ExpectedPopularity{
		{Tag: "python", Points: map[string]int64{"2020-01": 1, "2020-02": 1}},
		{Tag: "go", Points: map[string]int64{"2020-01": 1, "2020-02": 1}},
		{Tag: "javascript", Points: map[string]int64{"2020-02": 1}},
		{Tag: "reactjs", Points: map[string]int64{"2020-02": 1}},
	}
}

func ExpectedAliasPopularityByTech() []ExpectedPopularity {
	return []ExpectedPopularity{
		{Tag: "javascript", Points: map[string]int64{"2020-01": 1}},
		{Tag: "go", Points: map[string]int64{"2020-02": 1}},
		{Tag: "reactjs", Points: map[string]int64{"2020-02": 1}},
		{Tag: "typescript", Points: map[string]int64{"2020-02": 1}},
	}
}
