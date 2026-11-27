package web

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
)

var hashedBundle = regexp.MustCompile(`^js/shadcn-templ-[0-9a-f]+\.js$`)

// cacheAssets lets the browser keep files. Embedded files have no modification time, so only an ETag shows a change.
func cacheAssets(files fs.FS, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		content, err := fs.ReadFile(files, name)
		if err == nil {
			// Weak, because the same file also goes out compressed.
			w.Header().Set("ETag", fmt.Sprintf(`W/"%x"`, sha256.Sum256(content)))
			w.Header().Set("Cache-Control", cachePolicy(name))
		}
		next.ServeHTTP(w, r)
	})
}

// cachePolicy keeps a file for good only if a new version would get a new name. Fonts never change.
func cachePolicy(name string) string {
	if hashedBundle.MatchString(name) || path.Ext(name) == ".woff2" {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache"
}
