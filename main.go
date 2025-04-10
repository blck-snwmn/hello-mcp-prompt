package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Create a new MCP server
	s := server.NewMCPServer(
		"Designdoc Helper",
		"1.0.0",
		server.WithResourceCapabilities(true, true),
		server.WithLogging(),
	)

	// Add designdoc prompt
	designdocPrompt := mcp.NewPrompt("designdoc",
		mcp.WithPromptDescription("Generate a design document template for your project"),
		mcp.WithArgument("project_name",
			mcp.ArgumentDescription("Name of the project"),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("project_type",
			mcp.ArgumentDescription("Type of the project (e.g. web, mobile, library)"),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("description",
			mcp.ArgumentDescription("Brief description of the project"),
			mcp.RequiredArgument(),
		),
	)

	// Add prompt handler
	s.AddPrompt(designdocPrompt, server.PromptHandlerFunc(func(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		projectName := request.Params.Arguments["project_name"]
		if projectName == "" {
			return nil, errors.New("project_name must not be empty")
		}

		projectType := request.Params.Arguments["project_type"]
		if projectType == "" {
			return nil, errors.New("project_type must not be empty")
		}

		description := request.Params.Arguments["description"]
		if description == "" {
			return nil, errors.New("description must not be empty")
		}

		// Create messages for the design document template
		messages := []mcp.PromptMessage{
			mcp.NewPromptMessage(mcp.RoleAssistant, mcp.NewTextContent(
				"You are a helpful assistant that generates software design documents.")),
			mcp.NewPromptMessage(mcp.RoleUser, mcp.NewTextContent(
				fmt.Sprintf("Please create a design document template for my project with the following details:\n\n"+
					"Project Name: %s\n"+
					"Project Type: %s\n"+
					"Description: %s\n\n"+
					"Include sections for:\n"+
					"1. Overview\n"+
					"2. Goals and Non-Goals\n"+
					"3. Architecture\n"+
					"4. API Design (if applicable)\n"+
					"5. Data Model\n"+
					"6. Security Considerations\n"+
					"7. Privacy Considerations\n"+
					"8. Scalability Considerations\n"+
					"9. Testing Plan\n"+
					"10. Deployment Strategy\n"+
					"11. Monitoring and Alerting\n"+
					"12. Open Questions\n",
					projectName, projectType, description))),
		}

		return mcp.NewGetPromptResult("Design Document Template", messages), nil
	}))

	// Start the server
	if err := server.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
