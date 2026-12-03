package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxResult = 100_000

var protocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type Server struct {
	Store   Store
	Catalog Catalog
	// Call runs a panel API request as the token's admin.
	Call func(ctx context.Context, method, path string, query url.Values, body []byte) (int, []byte, error)
}

func ErrorResponse(id json.RawMessage, code int, message string) *Response {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return &Response{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message}}
}

// Handle returns nil for notifications, which get no response body.
func (s Server) Handle(ctx context.Context, settings Settings, req Request) *Response {
	if len(req.ID) == 0 {
		return nil
	}
	ok := func(result any) *Response { return &Response{JSONRPC: "2.0", ID: req.ID, Result: result} }
	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		version := protocolVersions[0]
		if slices.Contains(protocolVersions, params.ProtocolVersion) {
			version = params.ProtocolVersion
		}
		guide, err := s.guide(ctx, settings)
		if err != nil {
			return ErrorResponse(req.ID, -32603, "failed to load the guide")
		}
		return ok(map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "rebecca", "title": "Rebecca Panel", "version": "1.0.0"},
			"instructions":    guide,
		})
	case "ping":
		return ok(map[string]any{})
	case "tools/list":
		return ok(map[string]any{"tools": tools(settings)})
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return ErrorResponse(req.ID, -32602, "invalid params")
		}
		text, err := s.tool(ctx, settings, params.Name, params.Arguments)
		if err != nil {
			text = strings.TrimSpace(text + "\n" + err.Error())
		}
		return ok(map[string]any{"content": []any{map[string]any{"type": "text", "text": truncate(text)}}, "isError": err != nil})
	}
	return ErrorResponse(req.ID, -32601, "method not found")
}

func truncate(text string) string {
	if len(text) <= maxResult {
		return text
	}
	cut := maxResult
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n[truncated: narrow the request with filters or pagination]"
}

func (s Server) guide(ctx context.Context, settings Settings) (string, error) {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(settings.Instructions))
	b.WriteString("\n\nRules set by the panel owner:\n")
	for _, rule := range settings.Rules {
		if rule.Enabled {
			b.WriteString("- " + rule.Text + "\n")
		}
	}
	b.WriteString("\nAccess by category:\n")
	for _, category := range settings.Categories {
		var granted []string
		for _, action := range []Action{ActionRead, ActionWrite, ActionDestructive} {
			if settings.Allows(category.Key, action) {
				granted = append(granted, string(action))
			}
		}
		if len(granted) == 0 {
			granted = []string{"no access"}
		}
		fmt.Fprintf(&b, "- %s (%s): %s\n", category.Key, strings.Join(granted, ", "), category.Description)
	}
	if settings.ConfirmDestructive {
		b.WriteString("\nDestructive calls need confirm=true, and only after the user agreed to that exact action.\n")
	}
	memories, err := s.Store.Memories(ctx)
	if err != nil {
		return "", err
	}
	if len(memories) > 0 {
		b.WriteString("\nMemory:\n")
		for _, item := range memories {
			fmt.Fprintf(&b, "- [%d] %s: %s\n", item.ID, item.Title, item.Content)
		}
	}
	return b.String(), nil
}

func tools(settings Settings) []any {
	str := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	number := map[string]any{"type": "integer", "description": "Memory id"}
	tool := func(name, description string, readOnly bool, properties map[string]any, required ...string) any {
		if required == nil {
			required = []string{}
		}
		return map[string]any{
			"name":        name,
			"description": description,
			"inputSchema": map[string]any{"type": "object", "properties": properties, "required": required},
			"annotations": map[string]any{"readOnlyHint": readOnly},
		}
	}
	out := []any{
		tool("get_guide", "Instructions, owner rules, your permissions and saved memory. Call this first.", true, map[string]any{}),
		tool("list_endpoints", "Panel API endpoints you may call.", true, map[string]any{"category": str("Category key from the guide"), "search": str("Text to look for in method, path or summary")}),
		tool("describe_endpoint", "Parameters and body schema of one endpoint.", true, map[string]any{"method": str("HTTP method"), "path": str("Path as listed, with {placeholders}")}, "method", "path"),
		tool("call_api", "Call a panel API endpoint. Replace {placeholders} in the path with real values.", false, map[string]any{
			"method":  str("GET, POST, PUT, PATCH or DELETE"),
			"path":    str("Path starting with /api/, without a query string"),
			"query":   map[string]any{"type": "object", "description": "Query parameters; an array value repeats the key"},
			"body":    map[string]any{"description": "JSON request body"},
			"confirm": map[string]any{"type": "boolean", "description": "Set only after the user approved this destructive call"},
		}, "method", "path"),
		tool("memory_list", "Saved notes about this panel and its owner's preferences.", true, map[string]any{}),
	}
	if settings.MemoryWrite {
		out = append(out,
			tool("memory_save", "Save a durable note. Pass id to replace an existing one.", false, map[string]any{"id": number, "title": str("Short title"), "content": str("The note")}, "title", "content"),
			tool("memory_delete", "Delete a saved note.", false, map[string]any{"id": number}, "id"),
		)
	}
	return out
}

type arguments struct {
	Category string          `json:"category"`
	Search   string          `json:"search"`
	Method   string          `json:"method"`
	Path     string          `json:"path"`
	Query    map[string]any  `json:"query"`
	Body     json.RawMessage `json:"body"`
	Confirm  bool            `json:"confirm"`
	ID       int64           `json:"id"`
	Title    string          `json:"title"`
	Content  string          `json:"content"`
}

func encode(value any) (string, error) {
	raw, err := json.Marshal(value)
	return string(raw), err
}

func (s Server) tool(ctx context.Context, settings Settings, name string, raw json.RawMessage) (string, error) {
	var args arguments
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", errors.New("invalid arguments")
		}
	}
	args.Method = strings.ToUpper(strings.TrimSpace(args.Method))
	switch name {
	case "get_guide":
		return s.guide(ctx, settings)
	case "list_endpoints":
		return encode(s.Catalog.List(args.Category, args.Search, func(item Endpoint) bool { return settings.Allows(item.Category, item.Action) }))
	case "describe_endpoint":
		spec, found := s.Catalog.Describe(args.Method, args.Path)
		if !found {
			return "", errors.New("unknown endpoint; use list_endpoints")
		}
		return encode(spec)
	case "call_api":
		return s.callAPI(ctx, settings, args)
	case "memory_list":
		memories, err := s.Store.Memories(ctx)
		if err != nil {
			return "", err
		}
		return encode(memories)
	case "memory_save", "memory_delete":
		if !settings.MemoryWrite {
			return "", errors.New("the panel owner disabled memory changes")
		}
		if name == "memory_delete" {
			if err := s.Store.DeleteMemory(ctx, args.ID); err != nil {
				return "", err
			}
			return "deleted", nil
		}
		item, err := s.Store.SaveMemory(ctx, args.ID, args.Title, args.Content)
		if err != nil {
			return "", err
		}
		return encode(item)
	}
	return "", errors.New("unknown tool")
}

func (s Server) callAPI(ctx context.Context, settings Settings, args arguments) (string, error) {
	switch args.Method {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
	default:
		return "", errors.New("unsupported method")
	}
	if Blocked(args.Path) {
		return "", errors.New("this path is not available through MCP")
	}
	category, action := Categorize(args.Path), Classify(args.Method, args.Path)
	if !settings.Allows(category, action) {
		return "", fmt.Errorf("permission denied: %s access to %q is off; the panel owner can change it on the MCP page", action, category)
	}
	if action == ActionDestructive && settings.ConfirmDestructive && !args.Confirm {
		return "", errors.New("this call is destructive: ask the user, then repeat it with confirm=true")
	}
	query := url.Values{}
	for key, value := range args.Query {
		items, isList := value.([]any)
		if !isList {
			items = []any{value}
		}
		for _, item := range items {
			if number, isNumber := item.(float64); isNumber && number == float64(int64(number)) {
				item = int64(number)
			}
			query.Add(key, fmt.Sprint(item))
		}
	}
	status, body, err := s.Call(ctx, args.Method, args.Path, query, args.Body)
	if err != nil {
		return "", err
	}
	text := fmt.Sprintf("HTTP %d\n%s", status, body)
	if status >= 400 {
		return text, errors.New("request failed")
	}
	return text, nil
}
