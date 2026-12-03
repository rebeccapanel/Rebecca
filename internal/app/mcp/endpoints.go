package mcp

import (
	"encoding/json"
	"sort"
	"strings"
)

type Endpoint struct {
	Method   string `json:"method"`
	Path     string `json:"path"`
	Summary  string `json:"summary,omitempty"`
	Category string `json:"category"`
	Action   Action `json:"action"`
	spec     any
}

type Catalog struct {
	endpoints  []Endpoint
	components map[string]map[string]any
}

// NewCatalog merges the OpenAPI document with routes it does not describe yet.
// extra entries are "METHOD /api/path summary".
func NewCatalog(openAPI []byte, extra []string) (Catalog, error) {
	var doc struct {
		Paths      map[string]map[string]any `json:"paths"`
		Components map[string]map[string]any `json:"components"`
	}
	if err := json.Unmarshal(openAPI, &doc); err != nil {
		return Catalog{}, err
	}
	catalog := Catalog{components: doc.Components}
	seen := map[string]bool{}
	add := func(method, p, summary string, spec any) {
		concrete := strings.NewReplacer("{", "", "}", "").Replace(p)
		if seen[method+" "+p] || Blocked(concrete) {
			return
		}
		seen[method+" "+p] = true
		catalog.endpoints = append(catalog.endpoints, Endpoint{Method: method, Path: p, Summary: summary, Category: Categorize(p), Action: Classify(method, p), spec: spec})
	}
	for p, operations := range doc.Paths {
		for method, spec := range operations {
			method = strings.ToUpper(method)
			switch method {
			case "GET", "POST", "PUT", "PATCH", "DELETE":
			default:
				continue
			}
			operation, _ := spec.(map[string]any)
			summary, _ := operation["summary"].(string)
			add(method, p, summary, spec)
		}
	}
	for _, line := range extra {
		parts := strings.SplitN(line, " ", 3)
		if len(parts) == 3 {
			add(parts[0], parts[1], parts[2], nil)
		}
	}
	sort.Slice(catalog.endpoints, func(i, j int) bool {
		a, b := catalog.endpoints[i], catalog.endpoints[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Method < b.Method
	})
	return catalog, nil
}

func (c Catalog) List(category, search string, allowed func(Endpoint) bool) []Endpoint {
	search = strings.ToLower(strings.TrimSpace(search))
	out := []Endpoint{}
	for _, item := range c.endpoints {
		if category != "" && item.Category != category {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(item.Method+" "+item.Path+" "+item.Summary), search) {
			continue
		}
		if allowed(item) {
			out = append(out, item)
		}
	}
	return out
}

func (c Catalog) Describe(method, p string) (any, bool) {
	for _, item := range c.endpoints {
		if item.Method == method && item.Path == p {
			if item.spec == nil {
				return map[string]any{"summary": item.Summary, "note": "No schema is documented. Read the matching GET endpoint to learn the payload shape."}, true
			}
			return c.resolve(item.spec, 0), true
		}
	}
	return nil, false
}

func (c Catalog) resolve(value any, depth int) any {
	switch typed := value.(type) {
	case map[string]any:
		if ref, ok := typed["$ref"].(string); ok && depth < 5 {
			group, name, _ := strings.Cut(strings.TrimPrefix(ref, "#/components/"), "/")
			if target, found := c.components[group][name]; found {
				return c.resolve(target, depth+1)
			}
		}
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[key] = c.resolve(item, depth)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = c.resolve(item, depth)
		}
		return out
	}
	return value
}
