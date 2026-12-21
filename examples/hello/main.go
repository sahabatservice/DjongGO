// Example hello demonstrates minimal routing, groups, and UseDefaults.
package main

import (
	"log"
	"net/http"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	app := djonggo.New("Hello Example").UseDefaults()

	app.Get("/", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{
			"ok":      true,
			"message": "Hello from DjongGO",
		})
	})

	app.Get("/greet/:name", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{
			"greeting": "Hello, " + c.Params["name"],
		})
	})

	if err := app.Listen("127.0.0.1", djonggo.EnvInt("PORT", 3000)); err != nil {
		log.Fatal(err)
	}
}
