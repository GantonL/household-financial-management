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

var crossOrigin = http.NewCrossOriginProtection()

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
	// The API has no CSRF tokens, so browsers on other sites are refused here.
	if err := crossOrigin.Check(r.Request); err != nil {
		return web.Abort(http.StatusForbidden)
	}
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<16)
	nonce := rand.Text()
	return next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce))).
		WithHeader("Content-Security-Policy", "script-src 'nonce-"+nonce+"' 'strict-dynamic'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'").
		WithHeader("X-Content-Type-Options", "nosniff")
}
