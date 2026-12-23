package djonggo

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ServeStatic serves static files from rootDir under urlPrefix with strict
// path-traversal protection. Non-matching paths fall through to next().
func ServeStatic(urlPrefix, rootDir string) Middleware {
	prefix := "/" + strings.Trim(urlPrefix, "/")
	if prefix == "/" {
		prefix = ""
	}
	absRoot, _ := filepath.Abs(rootDir)

	return func(c *Context, next func()) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			next()
			return
		}
		reqPath := c.Request.URL.Path
		if prefix != "" {
			if reqPath != prefix && !strings.HasPrefix(reqPath, prefix+"/") {
				next()
				return
			}
			reqPath = strings.TrimPrefix(reqPath, prefix)
		}

		// Reject explicit traversal, backslash, or null-byte attempts before cleaning.
		if strings.Contains(reqPath, "..") || strings.ContainsAny(reqPath, "\\\x00") {
			c.JSON(http.StatusForbidden, map[string]any{"ok": false, "error": "Forbidden path"})
			return
		}

		rel := strings.TrimPrefix(filepath.Clean("/"+reqPath), string(filepath.Separator))
		rel = strings.TrimPrefix(rel, "/")
		target := filepath.Join(absRoot, rel)
		absTarget, err := filepath.Abs(target)
		if err != nil {
			c.JSON(http.StatusForbidden, map[string]any{"ok": false, "error": "Forbidden path"})
			return
		}
		if absTarget != absRoot && !strings.HasPrefix(absTarget, absRoot+string(filepath.Separator)) {
			c.JSON(http.StatusForbidden, map[string]any{"ok": false, "error": "Forbidden path"})
			return
		}

		info, err := os.Stat(absTarget)
		if err != nil {
			next()
			return
		}
		if info.IsDir() {
			indexPath := filepath.Join(absTarget, "index.html")
			idxInfo, idxErr := os.Stat(indexPath)
			if idxErr != nil || idxInfo.IsDir() {
				next()
				return
			}
			absTarget = indexPath
		}

		if evalRoot, rootErr := filepath.EvalSymlinks(absRoot); rootErr == nil {
			if evalTarget, targetErr := filepath.EvalSymlinks(absTarget); targetErr == nil {
				if evalTarget != evalRoot && !strings.HasPrefix(evalTarget, evalRoot+string(filepath.Separator)) {
					c.JSON(http.StatusForbidden, map[string]any{"ok": false, "error": "Forbidden path"})
					return
				}
				absTarget = evalTarget
			}
		}

		if ctype := mime.TypeByExtension(filepath.Ext(absTarget)); ctype != "" {
			c.SetHeader("Content-Type", ctype)
		}
		http.ServeFile(c.Writer, c.Request, absTarget)
	}
}
