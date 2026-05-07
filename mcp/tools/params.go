package tools

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
)

// resultJSON marshals v to a JSON string and returns a text tool result.
func resultJSON(v any) (*mcp.CallToolResult, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("tools: marshal result: %w", err)
	}
	return mcp.NewToolResultText(string(b)), nil
}

// getString returns a string argument, falling back to "".
func getString(req mcp.CallToolRequest, key string) string {
	return req.GetString(key, "")
}

// getOptionalString returns a *string if the argument is non-empty, else nil.
func getOptionalString(req mcp.CallToolRequest, key string) *string {
	v := req.GetString(key, "")
	if v == "" {
		return nil
	}
	return &v
}

// getUUID parses a required UUID argument.
func getUUID(req mcp.CallToolRequest, key string) (uuid.UUID, error) {
	s, err := req.RequireString(key)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("tools: param %q: %w", key, err)
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("tools: param %q: invalid UUID %q: %w", key, s, err)
	}
	return id, nil
}

// getOptionalUUID parses an optional UUID argument. Returns nil if absent or empty.
func getOptionalUUID(req mcp.CallToolRequest, key string) (*uuid.UUID, error) {
	s := req.GetString(key, "")
	if s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("tools: param %q: invalid UUID %q: %w", key, s, err)
	}
	return &id, nil
}

// getInt returns an int argument, falling back to 0.
func getInt(req mcp.CallToolRequest, key string) int {
	return req.GetInt(key, 0)
}

// getBool returns a bool argument, falling back to false.
func getBool(req mcp.CallToolRequest, key string) bool {
	return req.GetBool(key, false)
}

// getStringSlice returns a string slice argument, falling back to nil.
func getStringSlice(req mcp.CallToolRequest, key string) []string {
	return req.GetStringSlice(key, nil)
}

// parseUUIDs converts a slice of string UUIDs into []uuid.UUID.
func parseUUIDs(ss []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(ss))
	for _, s := range ss {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, fmt.Errorf("invalid UUID %q: %w", s, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
