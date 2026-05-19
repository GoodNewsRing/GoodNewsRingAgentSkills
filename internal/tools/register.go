package tools

import "github.com/mark3labs/mcp-go/server"

func RegisterAll(s *server.MCPServer, client *APIClient) {
	registerMetricTools(s, client)
	registerNotificationTools(s, client)
	registerGitHubTools(s, client)
	registerProductTools(s, client)
	registerScreenEventTools(s, client)
	registerApiTokenTools(s, client)
	registerAlertTools(s, client)
	registerTeamTools(s, client)
}