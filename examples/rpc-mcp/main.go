// Example rpc-mcp demonstrates schema-validated Zero-API RPC actions exposed
// automatically over the built-in MCP JSON-RPC 2.0 endpoint.
package main

import (
	"log"
	"strings"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	app := djonggo.New("RPC & MCP Example").UseDefaults(djonggo.DefaultsOptions{
		EnableMCP: true,
	})

	addSchema := djonggo.S.Object(map[string]djonggo.Schema{
		"a": djonggo.S.Number(),
		"b": djonggo.S.Number(),
	})
	app.ActionSchema("math.add", "Add two numbers", addSchema, func(in map[string]any, _ *djonggo.Context) (any, error) {
		return map[string]any{"sum": in["a"].(float64) + in["b"].(float64)}, nil
	})

	slugSchema := djonggo.S.Object(map[string]djonggo.Schema{
		"title": djonggo.S.String().Min(1).Trim(),
	})
	app.ActionSchema("text.slugify", "Convert title to URL slug", slugSchema, func(in map[string]any, _ *djonggo.Context) (any, error) {
		slug := strings.ToLower(strings.ReplaceAll(in["title"].(string), " ", "-"))
		return map[string]any{"slug": slug}, nil
	})

	if err := app.Listen("127.0.0.1", djonggo.EnvInt("PORT", 3001)); err != nil {
		log.Fatal(err)
	}
}
