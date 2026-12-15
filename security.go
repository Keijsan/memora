package storycard

import (
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// ---------- security headers ----------

// csp: scripts and styles only from this site (inline allowed: the pages use inline handlers),
// plus the few outside services the cards use: Google Fonts, YouTube, Google Maps, VietQR and owner image/music links.
const csp = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
	"font-src https://fonts.gstatic.com; img-src 'self' data: https:; media-src 'self' https:; " +
	"frame-src 'self' https://www.youtube-nocookie.com https://maps.google.com https://www.google.com; connect-src 'self'; " +
	"object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"

func secureHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "strict-origin-when-cross-origin") // guest ?g= tokens never leave in Referer
		hd.Set("X-Frame-Options", "SAMEORIGIN")                      // no clickjacking; demo previews frame same-origin
		hd.Set("Content-Security-Policy", csp)
		if isHTTPS(r) {
			hd.Set("Strict-Transport-Security", "max-age=31536000")
		}
		h.ServeHTTP(w, r)
	})
}

// isHTTPS: TLS here, or at the proxy in front (claiming https only makes us stricter, so the header is safe to believe).
func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" || os.Getenv("SECURE_COOKIE") == "1"
}

// ---------- client IP ----------

var trustProxy = os.Getenv("TRUST_PROXY") == "1"

// clientIP is the visitor's address. Behind a proxy (ngrok/nginx on this machine, or TRUST_PROXY=1) it is
// the last X-Forwarded-For hop, the one the proxy itself appended; earlier hops are client-controlled.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || trustProxy) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	return host
}

// ---------- rate limiting ----------

// limiter counts events per key in fixed windows, in the database so every serverless instance shares it.
type limiter struct{ db *DB }

// allow records one event for key and reports whether it is within n per window.
// A database error lets the request through (fail open): a broken counter must not lock everyone out.
func (l *limiter) allow(key string, n int, per time.Duration) bool {
	now := time.Now().UTC()
	var count int
	err := l.db.QueryRow(`INSERT INTO hits(key, n, reset_at) VALUES(?, 1, ?)
		ON CONFLICT(key) DO UPDATE SET
			n = CASE WHEN hits.reset_at < ? THEN 1 ELSE hits.n + 1 END,
			reset_at = CASE WHEN hits.reset_at < ? THEN excluded.reset_at ELSE hits.reset_at END
		RETURNING n`, key, now.Add(per), now, now).Scan(&count)
	if err != nil {
		log.Printf("rate limit: %v", err)
		return true
	}
	if rand.IntN(200) == 0 { // now and then, drop finished windows
		l.db.Exec(`DELETE FROM hits WHERE reset_at < ?`, now)
	}
	return count <= n
}

type rule struct {
	method, prefix string
	n              int
	per            time.Duration
}

// per-IP limits on everything that can be brute-forced or spammed
var rules = []rule{
	{"POST", "/login", 10, 5 * time.Minute},
	{"POST", "/register", 5, time.Hour},
	{"POST", "/dashboard/password", 10, 10 * time.Minute},
	{"POST", "/dashboard/feedback", 10, time.Hour},
	{"POST", "/api/c/", 30, 10 * time.Minute}, // rsvp, wishes, likes from guests
	{"POST", "/api/upload", 60, time.Hour},
}

func (a *App) rateLimit(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, ru := range rules {
			if r.Method == ru.method && strings.HasPrefix(r.URL.Path, ru.prefix) {
				if !a.limits.allow(ru.prefix+"|"+clientIP(r), ru.n, ru.per) {
					tooMany(w, r)
					return
				}
				break
			}
		}
		h.ServeHTTP(w, r)
	})
}

func tooMany(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Retry-After", "600")
	if strings.HasPrefix(r.URL.Path, "/api/") {
		jsonErr(w, http.StatusTooManyRequests, "thao tác quá nhanh, thử lại sau ít phút")
		return
	}
	http.Error(w, "Thao tác quá nhanh, thử lại sau ít phút.", http.StatusTooManyRequests)
}
