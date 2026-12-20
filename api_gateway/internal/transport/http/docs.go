package httptransport

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed openapi.yaml swagger.html swagger-assets web
var assets embed.FS

func registerAssets(mux *http.ServeMux) {
	serve := func(path, contentType string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			data, err := assets.ReadFile(path)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			_, _ = w.Write(data)
		}
	}
	mux.HandleFunc("GET /{$}", serve("web/index.html", "text/html; charset=utf-8"))
	mux.HandleFunc("GET /openapi.yaml", serve("openapi.yaml", "application/yaml; charset=utf-8"))
	mux.HandleFunc("GET /swagger/{$}", serve("swagger.html", "text/html; charset=utf-8"))
	for _, dir := range []string{"web", "swagger-assets"} {
		sub, err := fs.Sub(assets, dir)
		if err != nil {
			panic(err)
		}
		mux.Handle("GET /"+dir+"/", http.StripPrefix("/"+dir+"/", http.FileServerFS(sub)))
	}
}
