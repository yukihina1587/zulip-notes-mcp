package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	searchPreviewRunes = 300
	defaultSearchLimit = 10
	defaultTopicLimit  = 30
	maxMessageLimit    = 50
	maxNoteRunes       = 10000 // Zulip's own per-message limit
)

// tools holds the Zulip client, or the reason it could not be built.
// A missing config is reported on each call so the server still starts.
type tools struct {
	client  *Client
	initErr error
}

type PostNoteInput struct {
	Channel string `json:"channel" jsonschema:"channel name to post to"`
	Topic   string `json:"topic" jsonschema:"topic name inside the channel"`
	Content string `json:"content" jsonschema:"note body in Markdown (max 10000 characters)"`
}

type SearchNotesInput struct {
	Query   string `json:"query" jsonschema:"keyword to search for"`
	Channel string `json:"channel,omitempty" jsonschema:"limit the search to this channel"`
	Limit   int    `json:"limit,omitempty" jsonschema:"number of newest results (default 10, max 50)"`
}

type ListTopicsInput struct {
	Channel string `json:"channel" jsonschema:"channel name"`
}

type GetTopicInput struct {
	Channel string `json:"channel" jsonschema:"channel name"`
	Topic   string `json:"topic" jsonschema:"topic name"`
	Limit   int    `json:"limit,omitempty" jsonschema:"number of newest notes (default 30, max 50)"`
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func (t *tools) ready() (*Client, error) {
	if t.initErr != nil {
		return nil, t.initErr
	}
	return t.client, nil
}

// clampLimit applies the default for non-positive values and caps at maxMessageLimit.
func clampLimit(limit, fallback int) int {
	if limit <= 0 {
		return fallback
	}
	return min(limit, maxMessageLimit)
}

func requireText(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s を指定してください", name)
	}
	return nil
}

func (t *tools) postNote(ctx context.Context, _ *mcp.CallToolRequest, in PostNoteInput) (*mcp.CallToolResult, any, error) {
	client, err := t.ready()
	if err != nil {
		return nil, nil, err
	}
	for name, value := range map[string]string{"channel": in.Channel, "topic": in.Topic, "content": in.Content} {
		if err := requireText(name, value); err != nil {
			return nil, nil, err
		}
	}
	if utf8.RuneCountInString(in.Content) > maxNoteRunes {
		return nil, nil, errors.New("本文が10000文字を超えています。分割して投稿してください")
	}
	id, err := client.PostMessage(ctx, in.Channel, in.Topic, in.Content)
	if err != nil {
		return nil, nil, err
	}
	return textResult(fmt.Sprintf("投稿しました: %s > %s (#%d)", in.Channel, in.Topic, id)), nil, nil
}

func (t *tools) searchNotes(ctx context.Context, _ *mcp.CallToolRequest, in SearchNotesInput) (*mcp.CallToolResult, any, error) {
	client, err := t.ready()
	if err != nil {
		return nil, nil, err
	}
	if err := requireText("query", in.Query); err != nil {
		return nil, nil, err
	}
	narrow := []NarrowTerm{{Operator: "search", Operand: in.Query}}
	if in.Channel != "" {
		narrow = append(narrow, NarrowTerm{Operator: "channel", Operand: in.Channel})
	}
	messages, err := client.GetMessages(ctx, narrow, clampLimit(in.Limit, defaultSearchLimit))
	if err != nil {
		return nil, nil, err
	}
	return textResult(formatMessages(messages, searchPreviewRunes)), nil, nil
}

func (t *tools) listTopics(ctx context.Context, _ *mcp.CallToolRequest, in ListTopicsInput) (*mcp.CallToolResult, any, error) {
	client, err := t.ready()
	if err != nil {
		return nil, nil, err
	}
	if err := requireText("channel", in.Channel); err != nil {
		return nil, nil, err
	}
	streamID, err := client.StreamID(ctx, in.Channel)
	if err != nil {
		return nil, nil, err
	}
	topics, err := client.Topics(ctx, streamID)
	if err != nil {
		return nil, nil, err
	}
	return textResult(formatTopics(topics)), nil, nil
}

func (t *tools) getTopic(ctx context.Context, _ *mcp.CallToolRequest, in GetTopicInput) (*mcp.CallToolResult, any, error) {
	client, err := t.ready()
	if err != nil {
		return nil, nil, err
	}
	for name, value := range map[string]string{"channel": in.Channel, "topic": in.Topic} {
		if err := requireText(name, value); err != nil {
			return nil, nil, err
		}
	}
	narrow := []NarrowTerm{
		{Operator: "channel", Operand: in.Channel},
		{Operator: "topic", Operand: in.Topic},
	}
	messages, err := client.GetMessages(ctx, narrow, clampLimit(in.Limit, defaultTopicLimit))
	if err != nil {
		return nil, nil, err
	}
	return textResult(formatMessages(messages, 0)), nil, nil
}

// register adds the four note tools. There is deliberately no edit or delete tool.
func (t *tools) register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "post_note",
		Description: "Post a learning note to a Zulip channel/topic (Markdown).",
	}, t.postNote)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_notes",
		Description: "Search notes by keyword, optionally inside one channel. Oldest first.",
	}, t.searchNotes)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_topics",
		Description: "List the topics of a channel, most recently active first.",
	}, t.listTopics)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_topic",
		Description: "Read the newest notes of one topic in full. Oldest first.",
	}, t.getTopic)
}
