package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	emptyResultText = "該当するメモはありません。"
	noTopicsText    = "トピックはありません。"
	messageDivider  = "\n\n---\n\n"
	unknownChannel  = "?"
)

// formatTimestamp renders unix seconds as UTC, e.g. 2026-12-18 09:30.
func formatTimestamp(unixSeconds int64) string {
	return time.Unix(unixSeconds, 0).UTC().Format("2006-01-02 15:04")
}

// truncate cuts text to maxRunes runes and marks the cut; maxRunes <= 0 keeps everything.
func truncate(text string, maxRunes int) string {
	if maxRunes <= 0 {
		return text
	}
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	return string(runes[:maxRunes]) + "…"
}

// channelName extracts the channel from display_recipient (a string for channel messages).
func channelName(raw json.RawMessage) string {
	var name string
	if err := json.Unmarshal(raw, &name); err != nil {
		return unknownChannel
	}
	return name
}

func formatMessage(m Message, maxRunes int) string {
	return fmt.Sprintf("[#%d] %s > %s (%s)\n%s",
		m.ID, channelName(m.Recipient), m.Topic,
		formatTimestamp(m.Timestamp), truncate(m.Content, maxRunes))
}

func formatMessages(messages []Message, maxRunes int) string {
	if len(messages) == 0 {
		return emptyResultText
	}
	blocks := make([]string, len(messages))
	for i, m := range messages {
		blocks[i] = formatMessage(m, maxRunes)
	}
	return strings.Join(blocks, messageDivider)
}

// formatTopics lists topic names, most recently active first, without mutating the input.
func formatTopics(topics []Topic) string {
	if len(topics) == 0 {
		return noTopicsText
	}
	sorted := append([]Topic(nil), topics...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].MaxID > sorted[j].MaxID })
	lines := make([]string, len(sorted))
	for i, t := range sorted {
		lines[i] = "- " + t.Name
	}
	return strings.Join(lines, "\n")
}
