package demo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type RunnerStatus struct {
	Active      bool      `json:"active"`
	Preset      string    `json:"preset"`
	TargetURL   string    `json:"target_url"`
	Workers     int       `json:"workers"`
	DelayMS     int       `json:"delay_ms"`
	ApproxRPS   float64   `json:"approx_rps"`
	Requests    uint64    `json:"requests"`
	Errors      uint64    `json:"errors"`
	StartedAt   time.Time `json:"started_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	LastMessage string    `json:"last_message"`
}

type runnerCommand struct {
	Preset string `json:"preset"`
}

type RunnerClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewRunnerClient(baseURL string) *RunnerClient {
	return &RunnerClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *RunnerClient) Enabled() bool {
	return c != nil && c.baseURL != ""
}

func (c *RunnerClient) Start(ctx context.Context, preset string) (RunnerStatus, error) {
	if !c.Enabled() {
		return RunnerStatus{}, nil
	}

	body, err := json.Marshal(runnerCommand{Preset: preset})
	if err != nil {
		return RunnerStatus{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/start", bytes.NewReader(body))
	if err != nil {
		return RunnerStatus{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RunnerStatus{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return RunnerStatus{}, fmt.Errorf("runner start failed with status %s", resp.Status)
	}

	var status RunnerStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return RunnerStatus{}, err
	}
	return status, nil
}

func (c *RunnerClient) Stop(ctx context.Context) (RunnerStatus, error) {
	if !c.Enabled() {
		return RunnerStatus{}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/stop", nil)
	if err != nil {
		return RunnerStatus{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RunnerStatus{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return RunnerStatus{}, fmt.Errorf("runner stop failed with status %s", resp.Status)
	}

	var status RunnerStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return RunnerStatus{}, err
	}
	return status, nil
}

func (c *RunnerClient) Status(ctx context.Context) (RunnerStatus, error) {
	if !c.Enabled() {
		return RunnerStatus{}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/status", nil)
	if err != nil {
		return RunnerStatus{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RunnerStatus{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return RunnerStatus{}, fmt.Errorf("runner status failed with status %s", resp.Status)
	}

	var status RunnerStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return RunnerStatus{}, err
	}
	return status, nil
}
