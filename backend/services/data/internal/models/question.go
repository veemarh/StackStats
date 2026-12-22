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

type TechGroup struct {
	Name    string
	Aliases []string
}

var TrackedTechGroups = []TechGroup{
	{Name: "javascript", Aliases: []string{"javascript", "js", "ecmascript-6", "es6", "vanilla-javascript"}},
	{Name: "python", Aliases: []string{"python", "py", "python-3.x", "python-2.7", "python-3.6", "python-3.7", "python-3.8", "python-3.9"}},
	{Name: "java", Aliases: []string{"java", "java-8", "java-11", "java-17"}},
	{Name: "c#", Aliases: []string{"c#", "csharp", "c#-4.0", "c#-5.0"}},
	{Name: "php", Aliases: []string{"php", "php-7", "php-8"}},
	{Name: "typescript", Aliases: []string{"typescript", "ts"}},
	{Name: "c++", Aliases: []string{"c++", "cpp", "c++11", "c++14", "c++17"}},
	{Name: "go", Aliases: []string{"go", "golang"}},
	{Name: "rust", Aliases: []string{"rust"}},
	{Name: "kotlin", Aliases: []string{"kotlin"}},
	{Name: "swift", Aliases: []string{"swift"}},
	{Name: "ruby", Aliases: []string{"ruby"}},
	{Name: "sql", Aliases: []string{"sql"}},
	{Name: "html", Aliases: []string{"html", "html5"}},
	{Name: "css", Aliases: []string{"css", "css3"}},
	{Name: "reactjs", Aliases: []string{"reactjs", "react", "react-hooks"}},
	{Name: "node.js", Aliases: []string{"node.js", "nodejs", "node"}},
	{Name: "android", Aliases: []string{"android"}},
	{Name: "ios", Aliases: []string{"ios", "iphone", "ipad"}},
	{Name: "machine-learning", Aliases: []string{"machine-learning", "ml"}},
	{Name: "deep-learning", Aliases: []string{"deep-learning"}},
}

var TrackedTechTags []string

var TrackedTechNames []string

var aliasToCanonical map[string]string

func init() {
	aliasToCanonical = make(map[string]string)
	seenAlias := make(map[string]struct{})
	for _, group := range TrackedTechGroups {
		TrackedTechNames = append(TrackedTechNames, group.Name)
		for _, alias := range group.Aliases {
			aliasToCanonical[alias] = group.Name
			if _, ok := seenAlias[alias]; ok {
				continue
			}
			seenAlias[alias] = struct{}{}
			TrackedTechTags = append(TrackedTechTags, alias)
		}
	}
}

func CanonicalTechTag(tag string) (string, bool) {
	name, ok := aliasToCanonical[tag]
	return name, ok
}
