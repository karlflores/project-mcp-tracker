package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterUserStoryTools registers user story MCP tools.
func RegisterUserStoryTools(s *server.MCPServer, svcs Services) {
	// list_user_stories
	s.AddTool(
		mcp.NewTool("list_user_stories",
			mcp.WithDescription("List user stories for a feature, ordered by position"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			featureID, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_user_stories: %w", err)
			}
			stories, err := svcs.UserStory.ListByFeature(ctx, featureID)
			if err != nil {
				return nil, fmt.Errorf("tool/list_user_stories: %w", err)
			}
			return resultJSON(stories)
		},
	)

	// get_user_story
	s.AddTool(
		mcp.NewTool("get_user_story",
			mcp.WithDescription("Get the full details of a user story including acceptance criteria"),
			mcp.WithString("user_story_id",
				mcp.Required(),
				mcp.Description("User story UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "user_story_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_user_story: %w", err)
			}
			story, err := svcs.UserStory.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_user_story: %w", err)
			}
			return resultJSON(story)
		},
	)

	// add_user_story
	s.AddTool(
		mcp.NewTool("add_user_story",
			mcp.WithDescription("Add a user story to a feature"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithString("title",
				mcp.Required(),
				mcp.Description("User story title (e.g. 'As a user, I can reset my password')"),
			),
			mcp.WithString("description",
				mcp.Description("Extended description or context"),
			),
			mcp.WithString("acceptance_criteria",
				mcp.Description("Markdown checklist of testable conditions that define done"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			featureID, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/add_user_story: %w", err)
			}
			input := domain.CreateUserStoryInput{
				Title:              getString(req, "title"),
				Description:        getString(req, "description"),
				AcceptanceCriteria: getString(req, "acceptance_criteria"),
			}
			story, err := svcs.UserStory.Create(ctx, featureID, input)
			if err != nil {
				return nil, fmt.Errorf("tool/add_user_story: %w", err)
			}
			return resultJSON(story)
		},
	)

	// update_user_story
	s.AddTool(
		mcp.NewTool("update_user_story",
			mcp.WithDescription("Update a user story's title, description, or acceptance criteria"),
			mcp.WithString("user_story_id",
				mcp.Required(),
				mcp.Description("User story UUID"),
			),
			mcp.WithString("title",
				mcp.Required(),
				mcp.Description("Updated title"),
			),
			mcp.WithString("description",
				mcp.Description("Updated description"),
			),
			mcp.WithString("acceptance_criteria",
				mcp.Description("Updated acceptance criteria (markdown)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "user_story_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_user_story: %w", err)
			}
			input := domain.UpdateUserStoryInput{
				Title:              getString(req, "title"),
				Description:        getString(req, "description"),
				AcceptanceCriteria: getString(req, "acceptance_criteria"),
			}
			story, err := svcs.UserStory.Update(ctx, id, input)
			if err != nil {
				return nil, fmt.Errorf("tool/update_user_story: %w", err)
			}
			return resultJSON(story)
		},
	)

	// delete_user_story
	s.AddTool(
		mcp.NewTool("delete_user_story",
			mcp.WithDescription("Delete a user story (linked tasks become unlinked, not deleted)"),
			mcp.WithString("user_story_id",
				mcp.Required(),
				mcp.Description("User story UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "user_story_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_user_story: %w", err)
			}
			if err := svcs.UserStory.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_user_story: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)

	// batch_create_user_stories
	s.AddTool(
		mcp.NewTool("batch_create_user_stories",
			mcp.WithDescription("Create multiple user stories at once for a feature. Accepts a JSON array of user story objects."),
			mcp.WithString("feature_id", mcp.Required(), mcp.Description("Feature UUID")),
			mcp.WithString("stories_json", mcp.Required(), mcp.Description(`JSON array of user story objects, each with: title (required), description, acceptance_criteria`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			featureID, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/batch_create_user_stories: %w", err)
			}
			var inputs []domain.CreateUserStoryInput
			if err := json.Unmarshal([]byte(getString(req, "stories_json")), &inputs); err != nil {
				return nil, fmt.Errorf("tool/batch_create_user_stories: invalid stories_json: %w", err)
			}
			results := make([]*domain.UserStory, 0, len(inputs))
			for i, in := range inputs {
				s, err := svcs.UserStory.Create(ctx, featureID, in)
				if err != nil {
					return nil, fmt.Errorf("tool/batch_create_user_stories: item %d: %w", i, err)
				}
				results = append(results, s)
			}
			return resultJSON(results)
		},
	)
}
