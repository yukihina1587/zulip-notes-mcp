// Command zulip-mcp is a minimal MCP server for keeping learning notes in Zulip.
//
// Credentials come from environment variables only:
//
//	ZULIP_SITE     e.g. https://example.zulipchat.com
//	ZULIP_EMAIL    bot email address
//	ZULIP_API_KEY  bot API key
package main

import (
	"context"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	serverName    = "zulip-notes"
	serverVersion = "0.1.0"
)

func main() {
	log.SetFlags(0) // stdout is the MCP channel; logs go to stderr

	handlers := &tools{}
	cfg, err := ConfigFromEnv(os.Getenv)
	if err != nil {
		log.Printf("warning: %v", err)
		handlers.initErr = err
	} else {
		handlers.client = NewClient(cfg)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: serverName, Version: serverVersion}, nil)
	handlers.register(server)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
