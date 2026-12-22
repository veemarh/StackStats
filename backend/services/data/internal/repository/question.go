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
	if err != nil {
		return err
	}
	_, err = r.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tags", Value: 1}},
	})
	return err
}

func trackedAliasMatch() bson.M {
	return bson.M{"tags": bson.M{"$in": models.TrackedTechTags}}
}

func canonicalName(tag string) string {
	if name, ok := models.CanonicalTechTag(tag); ok {
		return name
	}
	return tag
}

func canonicalTechTagsExpr() bson.D {
	branches := bson.A{}
	for _, group := range models.TrackedTechGroups {
		branches = append(branches, bson.D{
			{Key: "case", Value: bson.D{{Key: "$in", Value: bson.A{"$$tag", group.Aliases}}}},
			{Key: "then", Value: group.Name},
		})
	}
	return bson.D{{Key: "$setUnion", Value: bson.A{
		bson.D{{Key: "$map", Value: bson.D{
			{Key: "input", Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: "$tags"},
				{Key: "as", Value: "tag"},
				{Key: "cond", Value: bson.D{{Key: "$in", Value: bson.A{"$$tag", models.TrackedTechTags}}}},
			}}}},
			{Key: "as", Value: "tag"},
			{Key: "in", Value: bson.D{{Key: "$switch", Value: bson.D{
				{Key: "branches", Value: branches},
				{Key: "default", Value: "$$tag"},
			}}}},
		}}},
		bson.A{},
	}}}
}

func aggregateOpts() *options.AggregateOptions {
	return options.Aggregate().SetAllowDiskUse(true)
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
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: trackedAliasMatch()}},
		{{Key: "$addFields", Value: bson.D{{Key: "tech_tags", Value: canonicalTechTagsExpr()}}}},
		{{Key: "$unwind", Value: "$tech_tags"}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tech_tags"},
			{Key: "total", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "answered", Value: bson.D{{Key: "$sum", Value: bson.D{
				{Key: "$cond", Value: bson.A{"$is_answered", 1, 0}},
			}}}},
		}}},
	}

	cur, err := r.coll.Aggregate(ctx, pipeline, aggregateOpts())
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var rows []struct {
		Tag      string `bson:"_id"`
		Total    int32  `bson:"total"`
		Answered int32  `bson:"answered"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}

	out := make([]models.SolvedByTech, 0, len(rows))
	for _, row := range rows {
		item := models.SolvedByTech{Tag: canonicalName(row.Tag), Total: row.Total, Answered: row.Answered}
		if item.Total > 0 {
			item.SolvedPercent = round2(float64(item.Answered) * 100 / float64(item.Total))
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Total > out[j].Total })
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
		{{Key: "$addFields", Value: bson.D{{Key: "tech_tags", Value: canonicalTechTagsExpr()}}}},
		{{Key: "$unwind", Value: "$tech_tags"}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "tag", Value: "$tech_tags"},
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
	}

	cur, err := r.coll.Aggregate(ctx, pipeline, aggregateOpts())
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

	merged := map[string]map[string]int64{}
	for _, row := range rows {
		name := canonicalName(row.ID.Tag)
		if merged[name] == nil {
			merged[name] = map[string]int64{}
		}
		merged[name][row.ID.Date] += row.Count
	}

	byTag := make(map[string][]models.PopularityPoint)
	for tag, dates := range merged {
		points := make([]models.PopularityPoint, 0, len(dates))
		for date, count := range dates {
			points = append(points, models.PopularityPoint{Date: date, Count: count})
		}
		sort.Slice(points, func(i, j int) bool { return points[i].Date < points[j].Date })
		byTag[tag] = points
	}

	out := make([]models.TechnologyPopularity, 0, len(byTag))
	for _, tag := range models.TrackedTechNames {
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
		{{Key: "$match", Value: trackedAliasMatch()}},
		{{Key: "$addFields", Value: bson.D{{Key: "tech_tags", Value: canonicalTechTagsExpr()}}}},
		{{Key: "$unwind", Value: "$tech_tags"}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tech_tags"},
			{Key: "question_count", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "answers", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$ifNull", Value: bson.A{"$answer_count", 0}}}}}},
			{Key: "views", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$ifNull", Value: bson.A{"$view_count", 0}}}}}},
		}}},
	}

	cur, err := r.coll.Aggregate(ctx, pipeline, aggregateOpts())
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var rows []struct {
		Tag           string `bson:"_id"`
		QuestionCount int64  `bson:"question_count"`
		Answers       int64  `bson:"answers"`
		Views         int64  `bson:"views"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}

	type agg struct{ count, answers, views int64 }
	merged := map[string]*agg{}
	for _, row := range rows {
		name := canonicalName(row.Tag)
		item := merged[name]
		if item == nil {
			item = &agg{}
			merged[name] = item
		}
		item.count += row.QuestionCount
		item.answers += row.Answers
		item.views += row.Views
	}

	out := make([]models.EngagementByTech, 0, len(merged))
	for tag, item := range merged {
		if item.count == 0 {
			continue
		}
		out = append(out, models.EngagementByTech{
			Tag:            tag,
			AverageAnswers: round2(float64(item.answers) / float64(item.count)),
			AverageViews:   round2(float64(item.views) / float64(item.count)),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AverageAnswers > out[j].AverageAnswers })
	return out, nil
}
