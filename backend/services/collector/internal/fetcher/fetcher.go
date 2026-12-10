package fetcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"sync"
	"time"

	"StackStats/services/collector/internal/models"
)

// total & question fields without body
// created by /filters/create
const filterIncludesTotal = "!6VvPVt8J7h3nq"

var (
	ErrQuotaExhausted = errors.New("stack exchange quota exhausted")
	retryInRe         = regexp.MustCompile(`(?i)more requests available in (\d+) seconds`)
)

type Fetcher struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
	filterOnce sync.Once
	filter     string
}

func New(logger *slog.Logger, baseURL, apiKey string) *Fetcher {
	return &Fetcher{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     logger,
		filter:     filterIncludesTotal,
	}
}

func (f *Fetcher) withKey(q url.Values) {
	if f.apiKey != "" {
		q.Set("key", f.apiKey)
	}
}

func (f *Fetcher) ensureFilter(ctx context.Context) {
	f.filterOnce.Do(func() {
		created, err := f.createFilter(ctx)
		if err != nil {
			f.logger.Warn("filter create failed, using builtin", "err", err)
			return
		}
		if created != "" {
			f.filter = created
			f.logger.Info("using created stackexchange filter", "filter", created)
		}
	})
}

func (f *Fetcher) createFilter(ctx context.Context) (string, error) {
	u, err := url.Parse(f.baseURL + "/filters/create")
	if err != nil {
		return "", err
	}
	q := u.Query()
	// base=default keeps wrapper fields (quota_*, has_more). We only need question stats fields.
	q.Set("base", "default")
	q.Set("unsafe", "false")
	q.Set(
		"include",
		"question.question_id;question.title;question.tags;question.link;question.creation_date;question.score;question.view_count;question.answer_count;question.is_answered",
	)
	f.withKey(q)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	res, err := f.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		if wait := throttleWaitSeconds(res.StatusCode, body); wait > 0 {
			return "", fmt.Errorf("status %d: %s", res.StatusCode, string(body))
		}
		return "", fmt.Errorf("status %d: %s", res.StatusCode, string(body))
	}
	var parsed struct {
		Items []struct {
			Filter string `json:"filter"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Items) == 0 || parsed.Items[0].Filter == "" {
		return "", fmt.Errorf("empty filter response")
	}
	return parsed.Items[0].Filter, nil
}

func throttleWaitSeconds(status int, body []byte) int {
	var payload struct {
		ErrorID      int    `json:"error_id"`
		ErrorName    string `json:"error_name"`
		ErrorMessage string `json:"error_message"`
	}
	_ = json.Unmarshal(body, &payload)
	if payload.ErrorID == 502 || payload.ErrorName == "throttle_violation" {
		if m := retryInRe.FindStringSubmatch(payload.ErrorMessage); len(m) == 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
				return n
			}
		}
		return 60
	}
	if status == http.StatusTooManyRequests {
		return 60
	}
	return 0
}

func (f *Fetcher) GetQuestionsPage(
	ctx context.Context,
	page, pageSize int,
	from, to time.Time,
) (models.StackResponse, error) {
	f.ensureFilter(ctx)

	parsedURL, err := url.Parse(f.baseURL + "/questions")
	if err != nil {
		return models.StackResponse{}, err
	}

	query := parsedURL.Query()
	query.Set("order", "desc")
	query.Set("sort", "creation")
	query.Set("page", strconv.Itoa(page))
	query.Set("pagesize", strconv.Itoa(pageSize))
	query.Set("site", "stackoverflow")
	query.Set("filter", f.filter)
	f.withKey(query)
	if !from.IsZero() {
		query.Set("fromdate", strconv.FormatInt(from.Unix(), 10))
	}
	if !to.IsZero() {
		query.Set("todate", strconv.FormatInt(to.Unix(), 10))
	}
	parsedURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return models.StackResponse{}, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	logURL := *parsedURL
	logQuery := logURL.Query()
	if logQuery.Get("key") != "" {
		logQuery.Set("key", "***")
		logURL.RawQuery = logQuery.Encode()
	}
	f.logger.Info("Stack Exchange request",
		"url", logURL.String(),
		"page", page,
		"pageSize", pageSize,
	)

	for attempt := 0; attempt < 5; attempt++ {
		res, err := f.httpClient.Do(req)
		if err != nil {
			return models.StackResponse{}, fmt.Errorf("send request: %w", err)
		}

		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			return models.StackResponse{}, err
		}

		if wait := throttleWaitSeconds(res.StatusCode, body); wait > 0 {
			if h := res.Header.Get("Retry-After"); h != "" {
				if n, err := strconv.Atoi(h); err == nil && n > wait {
					wait = n
				}
			}
			f.logger.Warn("stack exchange throttled, waiting", "seconds", wait, "attempt", attempt+1)
			timer := time.NewTimer(time.Duration(wait) * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return models.StackResponse{}, ctx.Err()
			case <-timer.C:
			}
			continue
		}

		if res.StatusCode != http.StatusOK {
			return models.StackResponse{}, fmt.Errorf(
				"api status %d: %s",
				res.StatusCode,
				string(body),
			)
		}

		var result models.StackResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return models.StackResponse{}, fmt.Errorf("decode response: %w", err)
		}

		f.logger.Info(
			"stack exchange response",
			"items", len(result.Items),
			"hasMore", result.HasMore,
			"quotaRemaining", result.QuotaRemaining,
			"quotaMax", result.QuotaMax,
		)

		// Only treat as exhausted when SE explicitly reports a positive daily max
		// and zero remaining. Missing quota fields (bad filter) must not stop collection.
		if result.QuotaMax > 0 && result.QuotaRemaining == 0 && len(result.Items) == 0 {
			return result, ErrQuotaExhausted
		}

		return result, nil
	}

	return models.StackResponse{}, fmt.Errorf("too many requests: retry limit exceeded")
}
