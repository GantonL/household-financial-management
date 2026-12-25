// Package middleware holds the app's own HTTP middleware.
package middleware

import (
	"crypto/rand"
	"net"
	"net/http"
	"strings"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// LocalOnly rejects foreign Host headers, which blocks DNS rebinding: there is
// no login, so only this computer may use the app.
func LocalOnly(r *web.Request, next web.Next) *web.Response {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host != "127.0.0.1" && !strings.EqualFold(host, "localhost") {
		return web.Abort(http.StatusForbidden)
	}
	nonce := rand.Text()
	return next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce))).
		WithHeader("Content-Security-Policy", "script-src 'nonce-"+nonce+"' 'strict-dynamic'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'").
		WithHeader("X-Content-Type-Options", "nosniff")
}
