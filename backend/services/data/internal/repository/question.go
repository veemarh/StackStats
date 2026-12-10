package repository

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"StackStats/services/data/internal/models"
)

type QuestionRepo struct {
	coll   *mongo.Collection
	logger *slog.Logger
}

func NewQuestionRepo(questions *mongo.Collection, logger *slog.Logger) *QuestionRepo {
	return &QuestionRepo{coll: questions, logger: logger}
}

func (r *QuestionRepo) EnsureIndexes(ctx context.Context) error {
	_, err := r.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "link", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = r.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "creation_date", Value: 1}},
	})
	return err
}

func (r *QuestionRepo) SaveMany(ctx context.Context, items []models.Question) (int32, int32, error) {
	if len(items) == 0 {
		return 0, 0, nil
	}
	_ = r.EnsureIndexes(ctx)

	docs := make([]interface{}, 0, len(items))
	for _, q := range items {
		docs = append(docs, q)
	}

	res, err := r.coll.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	if err != nil {
		var bwe mongo.BulkWriteException
		if errors.As(err, &bwe) {
			saved := int32(len(docs) - len(bwe.WriteErrors))
			return saved, int32(len(bwe.WriteErrors)), nil
		}
		return 0, 0, err
	}
	return int32(len(res.InsertedIDs)), 0, nil
}

func (r *QuestionRepo) CountByCreationRange(ctx context.Context, fromUnix, toUnix int64) (int64, error) {
	filter := bson.M{}
	if fromUnix > 0 || toUnix > 0 {
		rangeQ := bson.M{}
		if fromUnix > 0 {
			rangeQ["$gte"] = fromUnix
		}
		if toUnix > 0 {
			rangeQ["$lt"] = toUnix
		}
		filter["creation_date"] = rangeQ
	}
	return r.coll.CountDocuments(ctx, filter)
}

func (r *QuestionRepo) List(ctx context.Context, limit int64) ([]models.Question, error) {
	if limit <= 0 {
		limit = 50
	}
	opts := options.Find().SetSort(bson.D{{Key: "creation_date", Value: -1}}).SetLimit(limit)
	cur, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.Question
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []models.Question{}
	}
	return out, nil
}

func (r *QuestionRepo) Analysis(ctx context.Context) (*models.Analysis, error) {
	total, err := r.coll.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	solved, err := r.buildSolvedByTech(ctx)
	if err != nil {
		return nil, err
	}

	return &models.Analysis{
		TotalQuestions: total,
		Solved:         *solved,
	}, nil
}

func (r *QuestionRepo) buildSolvedByTech(ctx context.Context) (*models.SolvedAnalysis, error) {
	tags := models.TrackedTechTags
	pipeline := mongo.Pipeline{
		{{Key: "$unwind", Value: "$tags"}},
		{{Key: "$match", Value: bson.M{"tags": bson.M{"$in": tags}}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tags"},
			{Key: "total", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "answered", Value: bson.D{{Key: "$sum", Value: bson.D{
				{Key: "$cond", Value: bson.A{"$is_answered", 1, 0}},
			}}}},
		}}},
		{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "tag", Value: "$_id"},
			{Key: "total", Value: 1},
			{Key: "answered", Value: 1},
			{Key: "solved_percent", Value: bson.D{
				{Key: "$cond", Value: bson.A{
					bson.D{{Key: "$gt", Value: bson.A{"$total", 0}}},
					bson.D{{Key: "$multiply", Value: bson.A{
						bson.D{{Key: "$divide", Value: bson.A{"$answered", "$total"}}},
						100,
					}}},
					0,
				}},
			}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "total", Value: -1}}}},
	}

	cur, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.SolvedByTech
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []models.SolvedByTech{}
	}
	for i := range out {
		out[i].SolvedPercent = round2(out[i].SolvedPercent)
	}
	return &models.SolvedAnalysis{ByTech: out}, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func (r *QuestionRepo) PopularityByMonth(ctx context.Context) ([]models.TechnologyPopularity, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"tags":          bson.M{"$in": models.TrackedTechTags},
			"creation_date": bson.M{"$gt": 0},
		}}},
		{{Key: "$unwind", Value: "$tags"}},
		{{Key: "$match", Value: bson.M{"tags": bson.M{"$in": models.TrackedTechTags}}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "tag", Value: "$tags"},
				{Key: "date", Value: bson.D{{Key: "$dateToString", Value: bson.D{
					{Key: "format", Value: "%Y-%m"},
					{Key: "date", Value: bson.D{{Key: "$toDate", Value: bson.D{
						{Key: "$multiply", Value: bson.A{"$creation_date", 1000}},
					}}}},
					{Key: "timezone", Value: "UTC"},
				}}}},
			}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		{{Key: "$sort", Value: bson.D{
			{Key: "_id.tag", Value: 1},
			{Key: "_id.date", Value: 1},
		}}},
	}

	cur, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var rows []struct {
		ID struct {
			Tag  string `bson:"tag"`
			Date string `bson:"date"`
		} `bson:"_id"`
		Count int64 `bson:"count"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}

	byTag := make(map[string][]models.PopularityPoint)
	for _, row := range rows {
		byTag[row.ID.Tag] = append(byTag[row.ID.Tag], models.PopularityPoint{
			Date: row.ID.Date, Count: row.Count,
		})
	}

	out := make([]models.TechnologyPopularity, 0, len(byTag))
	for _, tag := range models.TrackedTechTags {
		if points, ok := byTag[tag]; ok {
			out = append(out, models.TechnologyPopularity{Tag: tag, Points: points})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		var totalI, totalJ int64
		for _, point := range out[i].Points {
			totalI += point.Count
		}
		for _, point := range out[j].Points {
			totalJ += point.Count
		}
		return totalI > totalJ
	})
	return out, nil
}

func (r *QuestionRepo) EngagementByTechnology(ctx context.Context) ([]models.EngagementByTech, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"tags": bson.M{"$in": models.TrackedTechTags}}}},
		{{Key: "$unwind", Value: "$tags"}},
		{{Key: "$match", Value: bson.M{"tags": bson.M{"$in": models.TrackedTechTags}}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tags"},
			{Key: "question_count", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "answers", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$ifNull", Value: bson.A{"$answer_count", 0}}}}}},
			{Key: "views", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$ifNull", Value: bson.A{"$view_count", 0}}}}}},
		}}},
		{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "tag", Value: "$_id"},
			{Key: "average_answers", Value: bson.D{{Key: "$divide", Value: bson.A{"$answers", "$question_count"}}}},
			{Key: "average_views", Value: bson.D{{Key: "$divide", Value: bson.A{"$views", "$question_count"}}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "average_answers", Value: -1}}}},
	}

	cur, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.EngagementByTech
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []models.EngagementByTech{}
	}
	for i := range out {
		out[i].AverageAnswers = round2(out[i].AverageAnswers)
		out[i].AverageViews = round2(out[i].AverageViews)
	}
	return out, nil
}
