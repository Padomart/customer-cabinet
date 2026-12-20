package httpapi

import (
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

var hashedAsset = regexp.MustCompile(`^assets/[^/]+-[A-Za-z0-9_-]{8,}\.[a-zA-Z0-9]+$`)

func serveSPA(files http.FileSystem) gin.HandlerFunc {
	return func(c *gin.Context) {
		r := c.Request
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, errorView{Code: "not_found", Message: "Маршрут не найден."})
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		name = strings.TrimSuffix(name, "/")
		if r.Method != http.MethodGet || strings.Contains(name, "\\") || (name != "" && !fs.ValidPath(name)) {
			http.NotFound(c.Writer, r)
			return
		}
		if path.Ext(name) == "" {
			name = "index.html"
		}
		file, err := files.Open("/" + name)
		if err != nil {
			http.NotFound(c.Writer, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(c.Writer, r)
			return
		}
		if hashedAsset.MatchString(name) {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "no-cache")
		}
		http.ServeContent(c.Writer, r, name, info.ModTime(), file)
	}
}
