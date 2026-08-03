package database

import (
	"analytics-backend/models"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type SearchEventsParams struct {
	Query  string
	Action string
	UserID string
	From   *time.Time
	To     *time.Time
	Size   int
	Cursor string
}

type SearchEventsResponse struct {
	Items      []models.Event `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
	Total      int64          `json:"total"`
	TookMS     int            `json:"took_ms"`
	Source     string         `json:"source"`
}

type searchCursor struct {
	Timestamp string `json:"timestamp"`
	ID        int64  `json:"id"`
}

func encodeSearchCursor(timestamp time.Time, id int64) (string, error) {
	payload, err := json.Marshal(searchCursor{
		Timestamp: timestamp.UTC().Format(time.RFC3339Nano),
		ID:        id,
	})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func decodeSearchCursor(cursor string) (*searchCursor, error) {
	if strings.TrimSpace(cursor) == "" {
		return nil, nil
	}

	data, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}

	var decoded searchCursor
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, err
	}

	if decoded.Timestamp == "" {
		return nil, fmt.Errorf("cursor timestamp is required")
	}

	return &decoded, nil
}

func buildSearchEventsRequest(params SearchEventsParams) (map[string]any, error) {
	size := params.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}

	filterClauses := make([]any, 0, 4)
	if params.Action != "" {
		filterClauses = append(filterClauses, map[string]any{
			"term": map[string]any{
				"action.keyword": params.Action,
			},
		})
	}
	if params.UserID != "" {
		filterClauses = append(filterClauses, map[string]any{
			"term": map[string]any{
				"user_id.keyword": params.UserID,
			},
		})
	}
	if params.From != nil || params.To != nil {
		rangeQuery := map[string]any{}
		if params.From != nil {
			rangeQuery["gte"] = params.From.UTC().Format(time.RFC3339Nano)
		}
		if params.To != nil {
			rangeQuery["lte"] = params.To.UTC().Format(time.RFC3339Nano)
		}
		filterClauses = append(filterClauses, map[string]any{
			"range": map[string]any{
				"timestamp": rangeQuery,
			},
		})
	}

	var query any = map[string]any{"match_all": map[string]any{}}
	if params.Query != "" || len(filterClauses) > 0 {
		boolQuery := map[string]any{}

		if params.Query != "" {
			textSearch := map[string]any{
				"multi_match": map[string]any{
					"query":  params.Query,
					"fields": []string{"user_id", "action", "element"},
				},
			}

			if idValue, err := strconv.ParseInt(params.Query, 10, 64); err == nil {
				boolQuery["should"] = []any{
					textSearch,
					map[string]any{
						"term": map[string]any{
							"id": idValue,
						},
					},
				}
				boolQuery["minimum_should_match"] = 1
			} else {
				boolQuery["must"] = []any{textSearch}
			}
		}

		if len(filterClauses) > 0 {
			boolQuery["filter"] = filterClauses
		}

		query = map[string]any{"bool": boolQuery}
	}

	request := map[string]any{
		"size":             size,
		"track_total_hits": true,
		"query":            query,
		"sort": []any{
			map[string]any{"timestamp": map[string]any{"order": "desc"}},
			map[string]any{"id": map[string]any{"order": "desc"}},
		},
	}

	cursor, err := decodeSearchCursor(params.Cursor)
	if err != nil {
		return nil, err
	}
	if cursor != nil {
		request["search_after"] = []any{cursor.Timestamp, cursor.ID}
	}

	return request, nil
}

func anyToInt64(value any) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case json.Number:
		return v.Int64()
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("unsupported numeric sort value %T", value)
	}
}
