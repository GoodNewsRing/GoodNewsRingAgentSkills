package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerGitHubTools(s *server.MCPServer, client *APIClient) {
	fetchRepoTool := mcp.NewTool("fetch_github_repo",
		mcp.WithDescription("获取 GitHub 仓库的指标数据（Stars、Forks、Issues、PRs 数量）。首次查询从 GitHub 拉取最新数据"),
		mcp.WithString("repo_full_name", mcp.Required(), mcp.Description("仓库全名，格式: owner/repo")),
		mcp.WithBoolean("include_history", mcp.Description("是否包含历史趋势数据")),
	)
	s.AddTool(fetchRepoTool, makeFetchGitHubRepoHandler(client))

	listTokensTool := mcp.NewTool("list_github_tokens",
		mcp.WithDescription("查询 GoodNewsRing 中配置的 GitHub API Token 列表和 Rate Limit 状态"),
	)
	s.AddTool(listTokensTool, makeListGitHubTokensHandler(client))
}

func makeFetchGitHubRepoHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoFullName, err := request.RequireString("repo_full_name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		includeHistory := request.GetBool("include_history", false)

		payload := map[string]string{"full_name": repoFullName}
		body, status, err := client.Post("/api/github/fetch", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取仓库信息失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}

		result := string(body)
		if includeHistory {
			hPath := fmt.Sprintf("/api/github/repos/by-name/%s/history", repoFullName)
			hBody, hStatus, hErr := client.Get(hPath)
			if hErr == nil && hStatus == 200 {
				result = fmt.Sprintf("{\"repo\": %s, \"history\": %s}", result, string(hBody))
			}
		}
		return mcp.NewToolResultText(result), nil
	}
}

func makeListGitHubTokensHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/github-api-tokens")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询 GitHub Token 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}