// Package aiclient calls the internal FastAPI service. The browser never talks to it.
package aiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	base  string
	token string
	http  *http.Client
}

func New(base, token string) *Client {
	return &Client{base: base, token: token, http: &http.Client{Timeout: 60 * time.Second}}
}

type Usage struct {
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	Operation      string `json:"operation"`
	InputTokens    int32  `json:"input_tokens"`
	OutputTokens   int32  `json:"output_tokens"`
	CostMicrocents int64  `json:"cost_microcents"`
	LatencyMS      int32  `json:"latency_ms"`
}

type EmbedResponse struct {
	Embedder string      `json:"embedder"`
	Vectors  [][]float32 `json:"vectors"`
	Usage    *Usage      `json:"usage,omitempty"`
}

type AnswerChunk struct {
	Ref     int    `json:"ref"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type AnswerRequest struct {
	Question   string        `json:"question"`
	ClientName string        `json:"client_name"`
	Chunks     []AnswerChunk `json:"chunks"`
	AllowLLM   bool          `json:"allow_llm"`
}

type AnswerResponse struct {
	Answer string `json:"answer"`
	Used   []int  `json:"used"`
	Usage  *Usage `json:"usage,omitempty"`
}

type DraftRequest struct {
	Kind     string            `json:"kind"`
	Subject  string            `json:"subject"`
	Body     string            `json:"body"`
	Facts    map[string]string `json:"facts"`
	AllowLLM bool              `json:"allow_llm"`
}

type DraftResponse struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Usage   *Usage `json:"usage,omitempty"`
}

func (c *Client) post(ctx context.Context, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("ai service: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ai service %s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 8<<20)).Decode(out)
}

func (c *Client) Embed(ctx context.Context, texts []string) (*EmbedResponse, error) {
	var out EmbedResponse
	return &out, c.post(ctx, "/v1/embed", map[string]any{"texts": texts}, &out)
}

func (c *Client) Answer(ctx context.Context, req AnswerRequest) (*AnswerResponse, error) {
	var out AnswerResponse
	return &out, c.post(ctx, "/v1/answer", req, &out)
}

func (c *Client) Draft(ctx context.Context, req DraftRequest) (*DraftResponse, error) {
	var out DraftResponse
	return &out, c.post(ctx, "/v1/draft", req, &out)
}

func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
