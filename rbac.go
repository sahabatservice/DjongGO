package djonggo

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"sync"
)

// RBAC implements Role-Based Access Control with wildcard permission matching.
type RBAC struct {
	roles map[string]map[string]bool
	mu    sync.RWMutex
}

// NewRBAC creates a new RBAC registry.
func NewRBAC() *RBAC {
	return &RBAC{roles: make(map[string]map[string]bool)}
}

// DefineRole registers or appends permissions (e.g., "posts:read", "posts:*", "*")
// for a role name.
func (r *RBAC) DefineRole(role string, permissions ...string) *RBAC {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.roles[role] == nil {
		r.roles[role] = make(map[string]bool, len(permissions))
	}
	for _, p := range permissions {
		r.roles[role][p] = true
	}
	return r
}

// Can reports whether role is granted permission.
func (r *RBAC) Can(role, permission string) bool {
	r.mu.RLock()
	perms := r.roles[role]
	r.mu.RUnlock()
	if len(perms) == 0 {
		return false
	}
	if perms["*"] || perms[permission] {
		return true
	}
	if prefix, _, ok := strings.Cut(permission, ":"); ok {
		if perms[prefix+":*"] {
			return true
		}
	}
	return false
}

// RequirePermission returns middleware that checks c.User["role"] (string) or
// c.User["roles"] ([]string / []any) against the required permission.
func (r *RBAC) RequirePermission(permission string) Middleware {
	return func(c *Context, next func()) {
		if c.User == nil {
			c.JSON(http.StatusUnauthorized, map[string]any{"ok": false, "error": "Authentication required"})
			return
		}
		allowed := false
		if role, ok := c.User["role"].(string); ok && r.Can(role, permission) {
			allowed = true
		}
		if !allowed {
			switch roles := c.User["roles"].(type) {
			case []string:
				for _, role := range roles {
					if r.Can(role, permission) {
						allowed = true
						break
					}
				}
			case []any:
				for _, item := range roles {
					if role, ok := item.(string); ok && r.Can(role, permission) {
						allowed = true
						break
					}
				}
			}
		}
		if !allowed {
			c.JSON(http.StatusForbidden, map[string]any{"ok": false, "error": "Insufficient permissions"})
			return
		}
		next()
	}
}

// APIKeyAuth returns middleware that authenticates requests using a constant-time
// check against validKeys (mapping raw key -> principal claims). headerName
// defaults to "X-API-Key".
func APIKeyAuth(validKeys map[string]map[string]any, headerName string) Middleware {
	if headerName == "" {
		headerName = "X-API-Key"
	}
	return func(c *Context, next func()) {
		provided := strings.TrimSpace(c.Header(headerName))
		if provided == "" {
			c.JSON(http.StatusUnauthorized, map[string]any{"ok": false, "error": "Missing API key"})
			return
		}
		var matched map[string]any
		found := false
		for k, claims := range validKeys {
			if len(k) == len(provided) && subtle.ConstantTimeCompare([]byte(k), []byte(provided)) == 1 {
				matched = claims
				found = true
			}
		}
		if !found {
			c.JSON(http.StatusUnauthorized, map[string]any{"ok": false, "error": "Invalid API key"})
			return
		}
		cp := make(map[string]any, len(matched))
		for k, v := range matched {
			cp[k] = v
		}
		c.User = cp
		next()
	}
}
