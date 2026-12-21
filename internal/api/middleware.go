package api

import (
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
)

// securityHeaders applies HSTS and browser hardening headers to every response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(self), microphone=(), geolocation=()") // camera: live barcode scanning
		if r.URL.Path == "/reader.html" {
			// The reader shows a book's own pages in frames made from the file (blob: addresses) with the book's
			// own styles and fonts. Scripts stay 'self' only, so a script inside a book never runs; the frames
			// inherit this policy.
			h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline' blob:; "+
				"font-src 'self' data: blob:; frame-src 'self' blob:; media-src 'self' blob:; script-src 'self'; connect-src 'self' blob:; base-uri 'self'")
		} else {
			h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; "+
				"style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'")
		}
		next.ServeHTTP(w, r)
	})
}

// noStore stops browsers, service workers and Cloudflare from caching API data.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Pragma", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// cors allows only explicitly configured origins; same-origin needs nothing.
func cors(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && slices.Contains(origins, origin) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
				h.Set("Access-Control-Allow-Headers", "Content-Type, X-NovelCheck")
				h.Add("Vary", "Origin")
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// csrfGuard requires a custom header on state-changing requests. Browsers
// cannot send custom headers cross-site without a CORS preflight, which the
// cors middleware only approves for configured origins.
func csrfGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			// A call with a key sends no cookie, so there is nothing for another site to ride on; tools that can't add a custom header (a ChatGPT action) need this.
			if r.Header.Get("X-NovelCheck") != "1" && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer "+auth.KeyPrefix) {
				writeErr(w, http.StatusForbidden, "missing X-NovelCheck header")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// realIP rewrites RemoteAddr from Cloudflare / reverse-proxy headers when the
// deployment trusts its proxy.
func realIP(trust bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only the built-in tunnel (on this machine) may say who the visitor is: anyone else could
			// write any address into these headers and dodge the sign-in limits.
			if host, _, err := net.SplitHostPort(r.RemoteAddr); trust && err == nil && net.ParseIP(host).IsLoopback() {
				if ip := clientIP(r); ip != "" {
					r.RemoteAddr = net.JoinHostPort(ip, "0")
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); net.ParseIP(ip) != nil {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if net.ParseIP(first) != nil {
			return first
		}
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(ip) != nil {
		return ip
	}
	return ""
}

func remoteHost(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// loginLimiter allows a fixed number of login attempts per IP per window.
type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	max      int
	window   time.Duration
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{attempts: map[string][]time.Time{}, max: 10, window: 5 * time.Minute}
}

func newGuessLimiter() *loginLimiter {
	return &loginLimiter{attempts: map[string][]time.Time{}, max: 20, window: 10 * time.Minute}
}

// blocked says whether ip has used up its tries; fail counts one more. Used
// for sync-code guesses, where only wrong answers count.
func (l *loginLimiter) blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, t := range l.attempts[ip] {
		if time.Since(t) < l.window {
			n++
		}
	}
	return n >= l.max
}

func (l *loginLimiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.attempts) > 10000 {
		l.attempts = map[string][]time.Time{}
	}
	kept := l.attempts[ip][:0]
	for _, t := range l.attempts[ip] {
		if time.Since(t) < l.window {
			kept = append(kept, t)
		}
	}
	l.attempts[ip] = append(kept, time.Now())
}

func (l *loginLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	kept := l.attempts[ip][:0]
	for _, t := range l.attempts[ip] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.attempts[ip] = kept
		return false
	}
	l.attempts[ip] = append(kept, now)
	if len(l.attempts) > 10000 { // bound memory under attack
		l.attempts = map[string][]time.Time{ip: l.attempts[ip]}
	}
	return true
}
