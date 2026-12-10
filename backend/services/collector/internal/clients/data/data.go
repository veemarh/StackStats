package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	questionv1 "StackStats/gen/go/question/v1"
	"StackStats/services/collector/internal/models"

	grpclog "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	grpcretry "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/retry"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn       *grpc.ClientConn
	grpcClient questionv1.QuestionServiceClient
	httpClient *http.Client
	httpBase   string
	log        *slog.Logger
}

func New(
	log *slog.Logger,
	grpcAddr string,
	httpBase string,
	timeout time.Duration,
	retriesCount int,
) (*Client, error) {
	retryOpts := []grpcretry.CallOption{
		grpcretry.WithCodes(codes.Unavailable, codes.Aborted, codes.DeadlineExceeded),
		grpcretry.WithMax(uint(retriesCount)),
		grpcretry.WithPerRetryTimeout(timeout),
	}
	logOpts := []grpclog.Option{
		grpclog.WithLogOnEvents(grpclog.PayloadReceived, grpclog.PayloadSent),
	}

	conn, err := grpc.NewClient(
		grpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			grpclog.UnaryClientInterceptor(InterceptorLogger(log), logOpts...),
			grpcretry.UnaryClientInterceptor(retryOpts...),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}

	log.Info("connected to data-service", "grpc", grpcAddr, "http", httpBase)

	return &Client{
		conn:       conn,
		grpcClient: questionv1.NewQuestionServiceClient(conn),
		httpClient: &http.Client{Timeout: 60 * time.Second},
		httpBase:   httpBase,
		log:        log,
	}, nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) CountQuestions(ctx context.Context, fromUnix, toUnix int64) (int64, error) {
	u := fmt.Sprintf("%s/api/questions/count?from=%d&to=%d", c.httpBase, fromUnix, toUnix)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		return 0, fmt.Errorf("data http status %d: %s", res.StatusCode, string(body))
	}
	var out struct {
		Count int64 `json:"count"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return 0, err
	}
	return out.Count, nil
}

func (c *Client) SaveQuestionsHTTP(ctx context.Context, items []models.Question) (saved int32, duplicates int32, err error) {
	payload, err := json.Marshal(map[string]any{"questions": items})
	if err != nil {
		return 0, 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.httpBase+"/api/questions", bytes.NewReader(payload))
	if err != nil {
		return 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		return 0, 0, fmt.Errorf("data http status %d: %s", res.StatusCode, string(body))
	}

	var out struct {
		Saved      int32 `json:"saved"`
		Duplicates int32 `json:"duplicates"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return 0, 0, err
	}
	return out.Saved, out.Duplicates, nil
}

func (c *Client) SaveQuestionsGRPC(ctx context.Context, items []models.Question) (*questionv1.SaveQuestionsResponse, error) {
	protoItems := make([]*questionv1.Question, 0, len(items))
	for _, q := range items {
		protoItems = append(protoItems, &questionv1.Question{
			Title: q.Title,
			Tags:  q.Tags,
			Link:  q.Link,
		})
	}
	return c.grpcClient.SaveQuestions(ctx, &questionv1.SaveQuestionsRequest{Questions: protoItems})
}

func InterceptorLogger(l *slog.Logger) grpclog.Logger {
	return grpclog.LoggerFunc(func(ctx context.Context, lvl grpclog.Level, msg string, fields ...any) {
		l.Log(ctx, slog.Level(lvl), msg, fields...)
	})
}
