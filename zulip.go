package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	requestTimeout   = 15 * time.Second
	maxResponseBytes = 10 << 20 // 10 MiB
)

// Config holds the credentials needed to talk to one Zulip organization.
type Config struct {
	Site   string
	Email  string
	APIKey string
}

// ConfigFromEnv reads the config through getenv and reports every missing variable.
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	cfg := Config{
		Site:   getenv("ZULIP_SITE"),
		Email:  getenv("ZULIP_EMAIL"),
		APIKey: getenv("ZULIP_API_KEY"),
	}
	var missing []string
	if cfg.Site == "" {
		missing = append(missing, "ZULIP_SITE")
	}
	if cfg.Email == "" {
		missing = append(missing, "ZULIP_EMAIL")
	}
	if cfg.APIKey == "" {
		missing = append(missing, "ZULIP_API_KEY")
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("環境変数が未設定です: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

// Client is a minimal Zulip REST API client.
type Client struct {
	site   string
	email  string
	apiKey string
	http   *http.Client
}

// NewClient builds a client; a trailing slash on the site URL is ignored.
func NewClient(cfg Config) *Client {
	return &Client{
		site:   strings.TrimRight(cfg.Site, "/"),
		email:  cfg.Email,
		apiKey: cfg.APIKey,
		http:   &http.Client{Timeout: requestTimeout},
	}
}

// Message is the subset of a Zulip message this server uses.
type Message struct {
	ID        int             `json:"id"`
	Recipient json.RawMessage `json:"display_recipient"`
	Topic     string          `json:"subject"`
	Timestamp int64           `json:"timestamp"`
	Content   string          `json:"content"`
}

// Topic is one topic of a channel; MaxID orders topics by recency.
type Topic struct {
	Name  string `json:"name"`
	MaxID int    `json:"max_id"`
}

// NarrowTerm is one Zulip search filter such as {"channel", "python"}.
type NarrowTerm struct {
	Operator string `json:"operator"`
	Operand  string `json:"operand"`
}

type envelope struct {
	Result string `json:"result"`
	Msg    string `json:"msg"`
}

// do sends one request and decodes the JSON body into out after checking the result field.
func (c *Client) do(ctx context.Context, method, path string, query, form url.Values, out any) error {
	target := c.site + "/api/v1" + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.email, c.apiKey)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("Zulipに接続できません: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return err
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("Zulipの応答を読めません (HTTP %d)", resp.StatusCode)
	}
	if env.Result != "success" {
		return errors.New("Zulip APIエラー: " + env.Msg)
	}
	return json.Unmarshal(raw, out)
}

// PostMessage posts to a channel topic and returns the new message id.
func (c *Client) PostMessage(ctx context.Context, channel, topic, content string) (int, error) {
	form := url.Values{
		"type":    {"stream"},
		"to":      {channel},
		"topic":   {topic},
		"content": {content},
	}
	var out struct {
		ID int `json:"id"`
	}
	if err := c.do(ctx, http.MethodPost, "/messages", nil, form, &out); err != nil {
		return 0, err
	}
	return out.ID, nil
}

// GetMessages returns the newest `limit` messages matching the narrow, oldest first.
func (c *Client) GetMessages(ctx context.Context, narrow []NarrowTerm, limit int) ([]Message, error) {
	narrowJSON, err := json.Marshal(narrow)
	if err != nil {
		return nil, err
	}
	query := url.Values{
		"anchor":         {"newest"},
		"num_before":     {strconv.Itoa(limit)},
		"num_after":      {"0"},
		"narrow":         {string(narrowJSON)},
		"apply_markdown": {"false"},
	}
	var out struct {
		Messages []Message `json:"messages"`
	}
	if err := c.do(ctx, http.MethodGet, "/messages", query, nil, &out); err != nil {
		return nil, err
	}
	return out.Messages, nil
}

// StreamID resolves a channel name to its numeric id.
func (c *Client) StreamID(ctx context.Context, name string) (int, error) {
	var out struct {
		StreamID int `json:"stream_id"`
	}
	query := url.Values{"stream": {name}}
	if err := c.do(ctx, http.MethodGet, "/get_stream_id", query, nil, &out); err != nil {
		return 0, err
	}
	return out.StreamID, nil
}

// Topics lists the topics of a channel.
func (c *Client) Topics(ctx context.Context, streamID int) ([]Topic, error) {
	var out struct {
		Topics []Topic `json:"topics"`
	}
	path := "/users/me/" + strconv.Itoa(streamID) + "/topics"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Topics, nil
}
