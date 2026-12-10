package models

type Question struct {
	Title        string   `json:"title"`
	Tags         []string `json:"tags"`
	Body         string   `json:"body"`
	Link         string   `json:"link"`
	QuestionID   int64    `json:"question_id"`
	CreationDate int64    `json:"creation_date"`
	Score        int32    `json:"score"`
	ViewCount    int32    `json:"view_count"`
	AnswerCount  int32    `json:"answer_count"`
	IsAnswered   bool     `json:"is_answered"`
}

type StackResponse struct {
	Items          []Question `json:"items"`
	HasMore        bool       `json:"has_more"`
	Total          int64      `json:"total"`
	QuotaRemaining int        `json:"quota_remaining"`
	QuotaMax       int        `json:"quota_max"`
	Backoff        int        `json:"backoff"`
}
