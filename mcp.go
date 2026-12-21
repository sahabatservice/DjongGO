package djonggo

import (
	"errors"
	"net/http"
	"strings"
)

// EnableMCP mounts the Model Context Protocol JSON-RPC 2.0 endpoint at
// POST /__djong/mcp and the machine-readable manifest at GET /__djong/llms.txt.
func (a *App) EnableMCP() *App {
	a.Get("/__djong/llms.txt", func(c *Context) {
		var b strings.Builder
		b.WriteString("# " + a.Name + "\n\n## RPC Actions\n")
		for _, name := range a.actionNames() {
			act, ok := a.lookupAction(name)
			if !ok {
				continue
			}
			desc := act.description
			if desc == "" {
				desc = "Registered RPC action"
			}
			b.WriteString("- `" + name + "`: " + desc + "\n")
		}
		c.Text(http.StatusOK, b.String())
	})

	a.Post("/__djong/mcp", func(c *Context) {
		id := c.Body["id"]
		method, _ := c.Body["method"].(string)
		params, _ := c.Body["params"].(map[string]any)

		switch method {
		case "initialize":
			c.JSON(http.StatusOK, map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"protocolVersion": "2024-11-05",
					"serverInfo": map[string]any{
						"name":    a.Name,
						"version": "0.1.0",
					},
					"capabilities": map[string]any{
						"tools": map[string]any{},
					},
				},
			})
			return

		case "tools/list":
			names := a.actionNames()
			tools := make([]map[string]any, 0, len(names))
			for _, name := range names {
				act, ok := a.lookupAction(name)
				if !ok {
					continue
				}
				tool := map[string]any{
					"name":        name,
					"description": act.description,
				}
				if act.schema != nil {
					tool["inputSchema"] = act.schema.ToJSONSchema()
				} else if len(act.required) > 0 {
					props := make(map[string]any, len(act.required))
					for _, req := range act.required {
						props[req] = map[string]any{}
					}
					tool["inputSchema"] = map[string]any{
						"type":       "object",
						"properties": props,
						"required":   act.required,
					}
				} else {
					tool["inputSchema"] = map[string]any{"type": "object"}
				}
				tools = append(tools, tool)
			}
			c.JSON(http.StatusOK, map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result":  map[string]any{"tools": tools},
			})
			return

		case "tools/call":
			toolName, _ := params["name"].(string)
			args, _ := params["arguments"].(map[string]any)
			if args == nil {
				args = map[string]any{}
			}
			act, ok := a.lookupAction(toolName)
			if !ok {
				c.JSON(http.StatusNotFound, map[string]any{
					"jsonrpc": "2.0",
					"id":      id,
					"error":   map[string]any{"code": -32601, "message": "Unknown tool"},
				})
				return
			}
			res, err := a.runAction(act, args, c)
			if err != nil {
				var verr *ValidationError
				if errors.As(err, &verr) {
					c.JSON(http.StatusBadRequest, map[string]any{
						"jsonrpc": "2.0",
						"id":      id,
						"error":   map[string]any{"code": -32602, "message": verr.Error(), "data": verr.Issues},
					})
					return
				}
				c.JSON(http.StatusBadRequest, map[string]any{
					"jsonrpc": "2.0",
					"id":      id,
					"error":   map[string]any{"code": -32000, "message": err.Error()},
				})
				return
			}
			c.JSON(http.StatusOK, map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result":  map[string]any{"structuredContent": res},
			})
			return
		}

		c.JSON(http.StatusNotFound, map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"error":   map[string]any{"code": -32601, "message": "Method not found"},
		})
	})
	return a
}
