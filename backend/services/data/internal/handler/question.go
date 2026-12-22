package handler

import (
	"context"

	questionv1 "StackStats/gen/go/question/v1"
	"StackStats/services/data/internal/cache"
	"StackStats/services/data/internal/models"
	"StackStats/services/data/internal/repository"
)

type QuestionHandler struct {
	questionv1.UnimplementedQuestionServiceServer
	repo  *repository.QuestionRepo
	cache *cache.Store
}

func NewQuestionHandler(repo *repository.QuestionRepo, store *cache.Store) *QuestionHandler {
	return &QuestionHandler{repo: repo, cache: store}
}

func (h *QuestionHandler) SaveQuestions(
	ctx context.Context,
	req *questionv1.SaveQuestionsRequest,
) (*questionv1.SaveQuestionsResponse, error) {
	items := make([]models.Question, 0, len(req.GetQuestions()))
	for _, q := range req.GetQuestions() {
		items = append(items, models.Question{
			Title: q.GetTitle(),
			Tags:  q.GetTags(),
			Link:  q.GetLink(),
		})
	}

	saved, duplicates, err := h.repo.SaveMany(ctx, items)
	if err != nil {
		return nil, err
	}
	if saved > 0 {
		h.cache.Clear()
	}
	return &questionv1.SaveQuestionsResponse{
		Saved:      saved,
		Duplicates: duplicates,
	}, nil
}
