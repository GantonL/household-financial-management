// Package web serves the HTML UI.
package web

import (
	"embed"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"household-financial-management/internal/i18n"
	"household-financial-management/internal/service"
	"household-financial-management/internal/store"
	"household-financial-management/internal/web/components"
)

//go:embed static
var static embed.FS

type server struct{ svc *service.Service }

// NewHandler returns the UI and the given API wrapped in security and preference middleware.
func NewHandler(svc *service.Service, api http.Handler) http.Handler {
	s := &server{svc}
	mux := http.NewServeMux()
	assets, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(assets)))
	mux.Handle("/api/", api)
	mux.HandleFunc("GET /{$}", s.page(s.month))
	mux.HandleFunc("GET /year", s.page(s.year))
	mux.HandleFunc("GET /forecast", s.page(s.forecast))
	mux.HandleFunc("GET /recurring", s.page(s.recurring))
	mux.HandleFunc("GET /settings", s.page(s.settings))
	mux.HandleFunc("GET /form/{resource}", s.form)
	mux.HandleFunc("POST /form/{resource}", s.create)
	mux.HandleFunc("PUT /form/{resource}/{id}", s.update)
	mux.HandleFunc("DELETE /form/{resource}/{id}", s.remove)
	mux.HandleFunc("PUT /preferences", s.preferences)
	mux.HandleFunc("POST /confirm/{id}", s.confirm)
	return secure(http.NewCrossOriginProtection().Handler(preferences(mux)))
}

// secure rejects foreign Host headers (DNS rebinding) and restricts content sources.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "127.0.0.1" && !strings.EqualFold(host, "localhost") {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		next.ServeHTTP(w, r)
	})
}

func preferences(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie := func(name string) string {
			if c, err := r.Cookie(name); err == nil {
				return c.Value
			}
			return ""
		}
		ctx := i18n.With(r.Context(), i18n.Parse(cookie("lang")))
		ctx = components.WithTheme(ctx, components.ParseTheme(cookie("theme")))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	templ.Handler(c).ServeHTTP(w, r)
}

// fail writes a translated message the UI shows as a toast.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *service.Invalid
	switch {
	case errors.As(err, &invalid):
		http.Error(w, i18n.T(r.Context(), "field."+invalid.Field)+": "+i18n.T(r.Context(), invalid.Code), http.StatusUnprocessableEntity)
	case errors.Is(err, store.ErrNotFound):
		http.Error(w, i18n.T(r.Context(), "error.notFound"), http.StatusNotFound)
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		http.Error(w, i18n.T(r.Context(), "error.internal"), http.StatusInternalServerError)
	}
}
