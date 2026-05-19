package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerTeamTools(s *server.MCPServer, client *APIClient) {
	listMembersTool := mcp.NewTool("list_product_members",
		mcp.WithDescription("查询 GoodNewsRing 中指定产品的成员列表"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(listMembersTool, makeListMembersHandler(client))

	addMemberTool := mcp.NewTool("add_product_member",
		mcp.WithDescription("向 GoodNewsRing 产品添加成员（需要产品 Owner 权限）"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("user_id", mcp.Required(), mcp.Description("用户 ID")),
		mcp.WithString("role", mcp.Required(), mcp.Description("角色：owner / admin / member")),
	)
	s.AddTool(addMemberTool, makeAddMemberHandler(client))

	removeMemberTool := mcp.NewTool("remove_product_member",
		mcp.WithDescription("从 GoodNewsRing 产品中移除成员（需要产品 Owner 权限）"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("member_id", mcp.Required(), mcp.Description("成员 ID")),
	)
	s.AddTool(removeMemberTool, makeRemoveMemberHandler(client))

	getWebhookURLTool := mcp.NewTool("get_product_webhook_url",
		mcp.WithDescription("获取产品的 GitHub Webhook URL，用于配置 GitHub 仓库的 Webhook 推送"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(getWebhookURLTool, makeGetWebhookURLHandler(client))

	manageInvitationTool := mcp.NewTool("manage_invitation",
		mcp.WithDescription("管理产品邀请：create（创建邀请）/ list（查看邀请列表）/ get（查看邀请详情）/ accept（接受邀请）/ reject（拒绝邀请）/ cancel（取消邀请）"),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作类型：create / list / get / accept / reject / cancel")),
		mcp.WithString("product_id", mcp.Description("产品 ID（create/list 时必填）")),
		mcp.WithString("invitation_id", mcp.Description("邀请 ID（cancel 时使用）或 UUID（get/accept/reject 时使用）")),
		mcp.WithString("invitee_email", mcp.Description("被邀请人邮箱（create 时必填）")),
		mcp.WithString("role", mcp.Description("邀请角色（create 时使用）：owner / admin / member")),
		mcp.WithString("message", mcp.Description("邀请消息（create 时可选）")),
	)
	s.AddTool(manageInvitationTool, makeManageInvitationHandler(client))
}

func makeListMembersHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/members", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询成员列表失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeAddMemberHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		userID, err := request.RequireString("user_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		role, err := request.RequireString("role")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{"user_id": userID, "role": role}
		path := fmt.Sprintf("/api/products/%s/members", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("添加成员失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeRemoveMemberHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		memberID, err := request.RequireString("member_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/members/%s", productID, memberID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("移除成员失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetWebhookURLHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/products/%s/webhook-url", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取 Webhook URL 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageInvitationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "create":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			inviteeEmail, err := request.RequireString("invitee_email")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			role, err := request.RequireString("role")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			payload := map[string]any{"invitee_email": inviteeEmail, "role": role}
			if v := request.GetString("message", ""); v != "" {
				payload["message"] = v
			}
			path := fmt.Sprintf("/api/products/%s/invitations", productID)
			body, status, err = client.Post(path, payload)
		case "list":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/invitations", productID)
			body, status, err = client.Get(path)
		case "get":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s", invitationID)
			body, status, err = client.Get(path)
		case "accept":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s/accept", invitationID)
			body, status, err = client.Post(path, nil)
		case "reject":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s/reject", invitationID)
			body, status, err = client.Post(path, nil)
		case "cancel":
			invitationID, err := request.RequireString("invitation_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/invitations/%s", invitationID)
			body, status, err = client.Delete(path)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 create/list/get/accept/reject/cancel", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理邀请失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
