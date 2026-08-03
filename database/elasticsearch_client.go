package database

import (
	"analytics-backend/models"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var bufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}
func (c *ElasticsearchClient) ping(ctx context.Context) error {
	resp, err := c.doRequest(ctx, http.MethodGet, "/", nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("elasticsearch ping failed: %s", strings.TrimSpace(string(body)))
	}
	return nil
}

func (c *ElasticsearchClient) ensureIndex(ctx context.Context) error {
	resp, err := c.doRequest(ctx, http.MethodHead, "/"+c.index, nil, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("failed to check index %s: %s", c.index, resp.Status)
	}

	mapping := map[string]any{
		"mappings": map[string]any{
			"properties": map[string]any{
				"id": map[string]any{
					"type": "long",
				},
				"user_id": map[string]any{
					"type": "text",
					"fields": map[string]any{
						"keyword": map[string]any{"type": "keyword"},
					},
				},
				"action": map[string]any{
					"type": "text",
					"fields": map[string]any{
						"keyword": map[string]any{"type": "keyword"},
					},
				},
				"element": map[string]any{
					"type": "text",
					"fields": map[string]any{
						"keyword": map[string]any{"type": "keyword"},
					},
				},
				"duration": map[string]any{
					"type": "float",
				},
				"timestamp": map[string]any{
					"type": "date",
				},
			},
		},
	}

	payload, err := json.Marshal(mapping)
	if err != nil {
		return err
	}

	createResp, err := c.doRequest(ctx, http.MethodPut, "/"+c.index, bytes.NewReader(payload), map[string]string{
		"Content-Type": "application/json",
	})
	if err != nil {
		return err
	}
	defer createResp.Body.Close()

	if createResp.StatusCode >= 300 {
		body, _ := io.ReadAll(createResp.Body)
		return fmt.Errorf("failed to create elasticsearch index: %s", strings.TrimSpace(string(body)))
	}

	return nil
}

func (c *ElasticsearchClient) bulkIndexEvents(ctx context.Context, events []models.Event) (err error) {
	started := time.Now()
	defer func() {
		observeDBOperation("elasticsearch", "bulk_index", c.index, started, err)
	}()

	payload := bufferPool.Get().(*bytes.Buffer)
	defer func() {
		payload.Reset()
		bufferPool.Put(payload)
	}()

	for _, event := range events {
		actionMeta := map[string]any{
			"index": map[string]any{
				"_index": c.index,
				"_id":    strconv.FormatInt(event.ID, 10),
			},
		}
		metaBytes, err := json.Marshal(actionMeta)
		if err != nil {
			return err
		}

		doc := map[string]any{
			"id":        event.ID,
			"user_id":   event.UserId,
			"action":    event.Action,
			"element":   event.Element,
			"duration":  event.Duration,
			"timestamp": event.Timestamp.UTC().Format(time.RFC3339Nano),
		}
		docBytes, err := json.Marshal(doc)
		if err != nil {
			return err
		}

		payload.Write(metaBytes)
		payload.WriteByte('\n')
		payload.Write(docBytes)
		payload.WriteByte('\n')
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/_bulk", payload, map[string]string{
		"Content-Type": "application/x-ndjson",
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		err = fmt.Errorf("bulk index request failed: %s", strings.TrimSpace(string(body)))
		return err
	}

	var result struct {
		Errors bool `json:"errors"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}
	if result.Errors {
		err = fmt.Errorf("bulk index completed with item errors")
		return err
	}

	return nil
}

func (c *ElasticsearchClient) searchEvents(ctx context.Context, params SearchEventsParams) (response *SearchEventsResponse, err error) {
	started := time.Now()
	defer func() {
		observeDBOperation("elasticsearch", "search", c.index, started, err)
	}()

	requestedSize := params.Size
	if requestedSize <= 0 {
		requestedSize = 20
	}
	if requestedSize > 100 {
		requestedSize = 100
	}

	requestBody, err := buildSearchEventsRequest(params)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/"+c.index+"/_search", bytes.NewReader(payload), map[string]string{
		"Content-Type": "application/json",
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		err = fmt.Errorf("search request failed: %s", strings.TrimSpace(string(body)))
		return nil, err
	}

	var result struct {
		Took int `json:"took"`
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source models.Event `json:"_source"`
				Sort   []any        `json:"sort"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	items := make([]models.Event, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		items = append(items, hit.Source)
	}

	nextCursor := ""
	if len(result.Hits.Hits) == requestedSize {
		last := result.Hits.Hits[len(result.Hits.Hits)-1]
		if len(last.Sort) >= 2 {
			sortTimestamp, ok := last.Sort[0].(string)
			if ok {
				idValue, err := anyToInt64(last.Sort[1])
				if err == nil {
					timestamp, err := time.Parse(time.RFC3339Nano, sortTimestamp)
					if err == nil {
						nextCursor, _ = encodeSearchCursor(timestamp, idValue)
					}
				}
			}
		}
	}

	response = &SearchEventsResponse{
		Items:      items,
		NextCursor: nextCursor,
		Total:      result.Hits.Total.Value,
		TookMS:     result.Took,
		Source:     "elasticsearch",
	}
	return response, nil
}

func (c *ElasticsearchClient) doRequest(ctx context.Context, method, path string, body io.Reader, headers map[string]string) (*http.Response, error) {
	requestURL, err := url.JoinPath(c.baseURL, path)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return nil, err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}
	if c.username != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	return c.httpClient.Do(req)
}
