package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTruncateIsRuneSafe(t *testing.T) {
	got := truncate("あいうえお", 3)
	if got != "あいう…" {
		t.Fatalf("got %q", got)
	}
	if truncate("abc", 3) != "abc" {
		t.Fatal("text at the limit must stay unchanged")
	}
	if truncate("abc", 0) != "abc" {
		t.Fatal("non-positive limit must keep everything")
	}
}

func TestFormatMessagesEmpty(t *testing.T) {
	if formatMessages(nil, 0) != emptyResultText {
		t.Fatal("empty list must give the empty text")
	}
}

func TestFormatMessage(t *testing.T) {
	m := Message{
		ID:        7,
		Recipient: json.RawMessage(`"python"`),
		Topic:     "decorators",
		Timestamp: 0,
		Content:   "note body",
	}
	got := formatMessage(m, 0)
	want := "[#7] python > decorators (1970-01-01 00:00)\nnote body"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestChannelNameFallsBackForDirectMessages(t *testing.T) {
	if channelName(json.RawMessage(`[{"id":1}]`)) != unknownChannel {
		t.Fatal("non-string recipient must fall back")
	}
}

func TestFormatTopicsNewestFirstWithoutMutation(t *testing.T) {
	input := []Topic{{Name: "old", MaxID: 1}, {Name: "new", MaxID: 9}}
	got := formatTopics(input)
	if !strings.HasPrefix(got, "- new") {
		t.Fatalf("got %q", got)
	}
	if input[0].Name != "old" {
		t.Fatal("input slice must not be reordered")
	}
}
