package main

import (
	"fmt"
	"os"

	"github.com/GoodNewsRing/GoodNewsRingAgentSkills/internal/config"
	"github.com/GoodNewsRing/GoodNewsRingAgentSkills/internal/tools"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	cfg := config.Load()

	s := server.NewMCPServer("GoodNewsRing", "1.0.0",
		server.WithToolCapabilities(false),
		server.WithRecovery(),
	)

	client := tools.NewAPIClient(cfg)
	tools.RegisterAll(s, client)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}