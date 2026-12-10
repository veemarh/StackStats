package models

type Question struct {
	Title        string   `bson:"title" json:"title"`
	Tags         []string `bson:"tags" json:"tags"`
	Link         string   `bson:"link" json:"link"`
	QuestionID   int64    `bson:"question_id,omitempty" json:"question_id,omitempty"`
	CreationDate int64    `bson:"creation_date,omitempty" json:"creation_date,omitempty"`
	Score        int32    `bson:"score,omitempty" json:"score,omitempty"`
	ViewCount    int32    `bson:"view_count,omitempty" json:"view_count,omitempty"`
	AnswerCount  int32    `bson:"answer_count,omitempty" json:"answer_count,omitempty"`
	IsAnswered   bool     `bson:"is_answered,omitempty" json:"is_answered,omitempty"`
}

type SolvedByTech struct {
	Tag           string  `json:"tag" bson:"tag"`
	Total         int32   `json:"total" bson:"total"`
	Answered      int32   `json:"answered" bson:"answered"`
	SolvedPercent float64 `json:"solved_percent" bson:"solved_percent"`
}

type SolvedAnalysis struct {
	ByTech []SolvedByTech `json:"by_tech"`
}

type Analysis struct {
	TotalQuestions int64          `json:"total_questions"`
	Solved         SolvedAnalysis `json:"solved"`
}

type PopularityPoint struct {
	Date  string `json:"date" bson:"date"`
	Count int64  `json:"count" bson:"count"`
}

type TechnologyPopularity struct {
	Tag    string            `json:"tag" bson:"tag"`
	Points []PopularityPoint `json:"points" bson:"points"`
}

type EngagementByTech struct {
	Tag            string  `json:"tag" bson:"tag"`
	AverageAnswers float64 `json:"average_answers" bson:"average_answers"`
	AverageViews   float64 `json:"average_views" bson:"average_views"`
}

// languages & tools for solved percents
var TrackedTechTags = []string{
	"javascript", "python", "java", "c#", "php", "typescript",
	"c++", "go", "rust", "kotlin", "swift", "ruby",
	"sql", "html", "css", "reactjs", "node.js",
	"android", "ios", "machine-learning", "deep-learning",
}
