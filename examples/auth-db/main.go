// Example auth-db demonstrates PBKDF2 password hashing, HMAC tokens, RBAC,
// and DjongDB CRUD operations with zero external dependencies.
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	app := djonggo.New("Auth & DB Example").UseDefaults()
	rbac := djonggo.NewRBAC().
		DefineRole("admin", "*").
		DefineRole("editor", "notes:read", "notes:write")

	passHash, _ := app.Auth.HashPassword("secret123")
	_, _ = app.DB.Insert("users", map[string]any{
		"id":       "u1",
		"email":    "admin@example.com",
		"role":     "admin",
		"passHash": passHash,
	})

	app.Post("/login", func(c *djonggo.Context) {
		email, _ := c.Body["email"].(string)
		password, _ := c.Body["password"].(string)
		users := app.DB.Find("users", func(doc map[string]any) bool {
			return doc["email"] == email
		})
		if len(users) == 0 || !app.Auth.VerifyPassword(password, users[0]["passHash"].(string)) {
			c.JSON(http.StatusUnauthorized, map[string]any{"ok": false, "error": "Invalid credentials"})
			return
		}
		tok, _ := app.Auth.SignToken(map[string]any{
			"sub":  users[0]["id"],
			"role": users[0]["role"],
		}, 24*time.Hour)
		c.JSON(http.StatusOK, map[string]any{"ok": true, "token": tok})
	})

	notes := app.Group("/notes", app.Auth.RequireAuth(), rbac.RequirePermission("notes:write"))
	notes.Post("/", func(c *djonggo.Context) {
		rec, err := app.DB.Insert("notes", c.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, map[string]any{"ok": true, "data": rec})
	})

	if err := app.Listen("127.0.0.1", djonggo.EnvInt("PORT", 3002)); err != nil {
		log.Fatal(err)
	}
}
