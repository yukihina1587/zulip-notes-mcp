package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewClient(Config{Site: server.URL + "/", Email: "bot@example.com", APIKey: "secret"})
}

func TestConfigFromEnvReportsAllMissing(t *testing.T) {
	_, err := ConfigFromEnv(func(string) string { return "" })
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"ZULIP_SITE", "ZULIP_EMAIL", "ZULIP_API_KEY"} {
		if !strings.Contains(err.Error(), name) {
			t.Fatalf("error should mention %s: %v", name, err)
		}
	}
}

func TestPostMessageSendsAuthAndForm(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		if user != "bot@example.com" || pass != "secret" {
			t.Errorf("bad basic auth: %q %q", user, pass)
		}
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/messages" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		_ = r.ParseForm()
		if r.Form.Get("to") != "python" || r.Form.Get("topic") != "decorators" || r.Form.Get("content") != "hello" {
			t.Errorf("unexpected form: %v", r.Form)
		}
		_, _ = w.Write([]byte(`{"result":"success","id":42}`))
	})
	id, err := client.PostMessage(context.Background(), "python", "decorators", "hello")
	if err != nil || id != 42 {
		t.Fatalf("id=%d err=%v", id, err)
	}
}

func TestGetMessagesSendsNarrow(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("anchor") != "newest" || query.Get("num_before") != "5" {
			t.Errorf("unexpected query: %v", query)
		}
		if !strings.Contains(query.Get("narrow"), `"operator":"search"`) {
			t.Errorf("narrow missing search term: %s", query.Get("narrow"))
		}
		_, _ = w.Write([]byte(`{"result":"success","messages":[{"id":1,"display_recipient":"python","subject":"t","timestamp":0,"content":"c"}]}`))
	})
	narrow := []NarrowTerm{{Operator: "search", Operand: "go"}}
	messages, err := client.GetMessages(context.Background(), narrow, 5)
	if err != nil || len(messages) != 1 || messages[0].ID != 1 {
		t.Fatalf("messages=%v err=%v", messages, err)
	}
}

func TestAPIErrorIsSurfaced(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"result":"error","msg":"Channel does not exist"}`))
	})
	_, err := client.PostMessage(context.Background(), "nope", "t", "c")
	if err == nil || !strings.Contains(err.Error(), "Channel does not exist") {
		t.Fatalf("err=%v", err)
	}
}

func TestStreamIDAndTopics(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/get_stream_id":
			_, _ = w.Write([]byte(`{"result":"success","stream_id":9}`))
		case "/api/v1/users/me/9/topics":
			_, _ = w.Write([]byte(`{"result":"success","topics":[{"name":"a","max_id":3}]}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	id, err := client.StreamID(context.Background(), "python")
	if err != nil || id != 9 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	topics, err := client.Topics(context.Background(), id)
	if err != nil || len(topics) != 1 || topics[0].Name != "a" {
		t.Fatalf("topics=%v err=%v", topics, err)
	}
}
