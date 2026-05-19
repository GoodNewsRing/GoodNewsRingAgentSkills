package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerProductTools(s *server.MCPServer, client *APIClient) {
	listProductsTool := mcp.NewTool("list_products",
		mcp.WithDescription("查询当前用户在 GoodNewsRing 中的所有产品列表"),
	)
	s.AddTool(listProductsTool, makeListProductsHandler(client))

	getProductTool := mcp.NewTool("get_product",
		mcp.WithDescription("查询 GoodNewsRing 中单个产品的详细信息"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(getProductTool, makeGetProductHandler(client))

	createProductTool := mcp.NewTool("create_product",
		mcp.WithDescription("在 GoodNewsRing 中创建新产品"),
		mcp.WithString("name", mcp.Required(), mcp.Description("产品名称")),
		mcp.WithString("description", mcp.Description("产品描述")),
	)
	s.AddTool(createProductTool, makeCreateProductHandler(client))
}

func makeListProductsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/products")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询产品列表失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetProductHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/products/%s", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询产品详情失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeCreateProductHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{"name": name}
		if v := request.GetString("description", ""); v != "" {
			payload["description"] = v
		}

		body, status, err := client.Post("/api/products", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建产品失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}