package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The MCP server is a thin translator: JSON-RPC tools/call in, authenticated
// HTTP against the Warehouse BC out. Same server as Phase 11 (tools applied
// from the solutions), with one addition for Phase 12: a Streamable HTTP
// transport, so the chatbot backend can reach it container-to-container.
//
// MCP_TRANSPORT=stdio (default): one process per session, spawned by the
// client, JSON-RPC on stdin/stdout.
// MCP_TRANSPORT=http: a long-lived HTTP endpoint on MCP_HTTP_ADDR; any
// Streamable HTTP MCP client (here: the chatbot backend) connects to it.
func main() {
	log.SetFlags(0)

	bc := NewBCClient(
		envOr("BC_BASE_URL", "http://warehouse-bc:8081"),
		envOr("IAM_TOKEN_URL", "http://iam-mock:9001/oauth/token"),
		envOr("MCP_CLIENT_ID", "svc-warehouse-agent"),
		envOr("MCP_CLIENT_SECRET", "demo"),
	)

	server := mcp.NewServer(&mcp.Implementation{Name: "warehouse-bc", Version: "0.2.0"}, nil)

	registerGetArticle(server, bc)
	registerListArticles(server, bc)
	registerCreateArticle(server, bc)
	registerAdjustInventory(server, bc)

	switch envOr("MCP_TRANSPORT", "stdio") {
	case "http":
		addr := envOr("MCP_HTTP_ADDR", ":8090")
		handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
			return server
		}, &mcp.StreamableHTTPOptions{
			// Container-to-container traffic: the Host header is the compose
			// service name, not localhost, so the rebinding guard must be off.
			DisableLocalhostProtection: true,
		})
		log.Printf("warehouse-bc MCP server: serving Streamable HTTP on %s, BC at %s", addr, envOr("BC_BASE_URL", "http://warehouse-bc:8081"))
		log.Fatal(http.ListenAndServe(addr, handler))
	default:
		log.Printf("warehouse-bc MCP server: serving on stdio, BC at %s", envOr("BC_BASE_URL", "http://warehouse-bc:8081"))
		if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatal(err)
		}
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
