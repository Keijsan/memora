package storycard

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

//go:embed web
var webFS embed.FS

const brand = "Memora"

// contactURL: nút "Liên hệ" cho các gói trả phí — điền link Facebook/Messenger vào đây.
const contactURL = "#"

type App struct {
	db     *DB
	pages  map[string]*template.Template
	entry  map[string]string // page name -> top-level template to execute
	admins map[string]bool   // emails from ADMIN_EMAILS; set at startup only, never through the web
	limits *limiter
}

type User struct {
	ID                 int64
	Email, Name, Plan  string
	Phone, WeddingDate string
}

// Run is the local/VPS server (cmd/server). Database: DATABASE_URL (Postgres) if set, else data/app.db (SQLite).
func Run() {
	def := ":8080"
	if p := os.Getenv("PORT"); p != "" { // hosts that pick the port (Render, Railway, Vercel's Go framework mode)
		def = ":" + p
	}
	addr := flag.String("addr", def, "listen address")
	dataDir := flag.String("data", "data", "data dir for the SQLite file (when DATABASE_URL is unset)")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		if err := os.MkdirAll(*dataDir, 0o750); err != nil { // unreadable to other OS users
			log.Fatal(err)
		}
		dsn = filepath.Join(*dataDir, "app.db")
	}
	app, err := newApp(dsn)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", *addr)
	srv := &http.Server{
		Addr: *addr, Handler: app.routes(),
		// slow or stalled clients can't hold connections open forever (Slowloris)
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 2 * time.Minute, WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute,
	}
	log.Fatal(srv.ListenAndServe())
}

// Handler is the whole app as one http.Handler, for serverless hosts (api/index.go on Vercel).
// It connects on the first request, so a cold start reads DATABASE_URL from the host's environment.
func Handler() http.Handler {
	var once sync.Once
	var h http.Handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() {
			app, err := newApp(os.Getenv("DATABASE_URL"))
			if err != nil {
				log.Printf("startup: %v", err)
				h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "Hệ thống đang bảo trì.", 503) })
				return
			}
			h = app.routes()
		})
		h.ServeHTTP(w, r)
	})
}

func newApp(dsn string) (*App, error) {
	if dsn == "" {
		return nil, errors.New("DATABASE_URL chưa được đặt")
	}
	db, err := openDB(dsn)
	if err != nil {
		return nil, err
	}
	app := &App{db: db, pages: map[string]*template.Template{}, entry: map[string]string{}, admins: map[string]bool{}, limits: &limiter{db}}
	for _, e := range strings.Split(os.Getenv("ADMIN_EMAILS"), ",") {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			app.admins[e] = true
		}
	}
	funcs := template.FuncMap{
		"brand":   func() string { return brand },
		"contact": func() string { return contactURL },
		"vnd":     formatVND,
		"json":    func(v any) template.JS { b, _ := json.Marshal(v); return template.JS(b) },
		"css":     func(s string) template.CSS { return template.CSS(s) },
		"prefix":  strings.HasPrefix,
		"dict": func(kv ...string) map[string]string {
			m := map[string]string{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i]] = kv[i+1]
			}
			return m
		},
		"initial": func(s string) string {
			for _, r := range s {
				return strings.ToUpper(string(r))
			}
			return "?"
		},
		"pct": func(a, b int) int {
			if b <= 0 {
				return 0
			}
			return min(100, a*100/b)
		},
		"date": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Format("02/01/2006")
		},
	}
	groups := []struct{ layout, glob, entry string }{
		{"web/layout.html", "web/pages/*.html", "layout"},
		{"web/app.html", "web/dash/*.html", "app"},
	}
	for _, g := range groups {
		files, _ := fs.Glob(webFS, g.glob)
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".html")
			t, err := template.New("").Funcs(funcs).ParseFS(webFS, g.layout, f)
			if err != nil {
				return nil, err
			}
			app.pages[name], app.entry[name] = t, g.entry
		}
	}
	for _, name := range []string{"card", "editor"} {
		t, err := template.New("").Funcs(funcs).ParseFS(webFS, "web/"+name+".html")
		if err != nil {
			return nil, err
		}
		app.pages[name], app.entry[name] = t, name
	}
	return app, nil
}

func (a *App) routes() http.Handler {
	m := http.NewServeMux()
	static, _ := fs.Sub(webFS, "web/static")
	m.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	m.HandleFunc("GET /uploads/{name}", a.serveUpload)

	// marketing
	m.HandleFunc("GET /{$}", a.page("home"))
	m.HandleFunc("GET /mau-thiep", a.page("templates"))
	m.HandleFunc("GET /mau-thiep/{id}", a.templateDemo)
	m.HandleFunc("GET /pricing", a.page("pricing"))
	m.HandleFunc("GET /api/templates", a.listTemplates)

	// auth
	m.HandleFunc("GET /login", a.guestOnly("login"))
	m.HandleFunc("POST /login", a.login)
	m.HandleFunc("GET /register", a.guestOnly("register"))
	m.HandleFunc("POST /register", a.register)
	m.HandleFunc("POST /logout", a.logout)

	// dashboard (dash.go)
	m.HandleFunc("GET /dashboard", a.auth(a.dashOverview))
	m.HandleFunc("GET /dashboard/plan", a.auth(a.dashPlan))
	m.HandleFunc("GET /dashboard/create", a.auth(a.dashCreate))
	m.HandleFunc("GET /dashboard/invitations", a.auth(a.dashInvitations))
	m.HandleFunc("GET /dashboard/invitations/{id}", a.auth(a.dashInvitation))
	m.HandleFunc("GET /dashboard/wishes", a.auth(a.dashWishes))
	m.HandleFunc("GET /dashboard/rsvps", a.auth(a.dashRSVPs))
	m.HandleFunc("GET /dashboard/account", a.auth(a.dashAccount))
	m.HandleFunc("POST /dashboard/account", a.auth(a.saveAccount))
	m.HandleFunc("POST /dashboard/password", a.auth(a.changePassword))
	m.HandleFunc("GET /dashboard/feedback", a.auth(a.dashFeedback))
	m.HandleFunc("POST /dashboard/feedback", a.auth(a.saveFeedback))
	m.HandleFunc("GET /editor/{id}", a.auth(a.editor))

	// owner API (cards.go)
	m.HandleFunc("POST /api/cards", a.auth(a.createCard))
	m.HandleFunc("PUT /api/cards/{id}", a.auth(a.saveDoc))
	m.HandleFunc("PATCH /api/cards/{id}", a.auth(a.patchCard))
	m.HandleFunc("DELETE /api/cards/{id}", a.auth(a.deleteCard))
	m.HandleFunc("POST /api/cards/{id}/publish", a.auth(a.publish))
	m.HandleFunc("POST /api/cards/{id}/unpublish", a.auth(a.unpublish))
	m.HandleFunc("POST /api/cards/{id}/guests", a.auth(a.addGuests))
	m.HandleFunc("DELETE /api/cards/{id}/guests/{gid}", a.auth(a.deleteGuest))
	m.HandleFunc("GET /admin", a.adminOnly(a.adminUsers))
	m.HandleFunc("PATCH /api/admin/users/{id}", a.adminOnly(a.adminSetPlan))
	m.HandleFunc("PATCH /api/wishes/{wid}", a.auth(a.moderateWish))
	m.HandleFunc("DELETE /api/wishes/{wid}", a.auth(a.deleteWish))
	m.HandleFunc("POST /api/upload", a.auth(a.upload))

	// public card (cards.go)
	m.HandleFunc("GET /c/{slug}", a.publicCard)
	m.HandleFunc("POST /api/c/{slug}/rsvp", a.rsvp)
	m.HandleFunc("GET /api/c/{slug}/wishes", a.listWishes)
	m.HandleFunc("POST /api/c/{slug}/wishes", a.addWish)
	m.HandleFunc("POST /api/c/{slug}/like", a.like)
	// rejects cross-site POST/PUT/DELETE (forms and fetch) via Sec-Fetch-Site/Origin
	return logRequests(secureHeaders(a.rateLimit(http.NewCrossOriginProtection().Handler(m))))
}

// ---------- helpers ----------

func (a *App) render(w http.ResponseWriter, r *http.Request, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	if _, ok := data["User"]; !ok {
		data["User"], _ = a.currentUser(r)
	}
	data["Templates"] = templates
	data["Categories"] = categories
	data["Plans"] = plans
	data["Reviews"] = reviews
	data["Path"] = r.URL.Path
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.pages[name].ExecuteTemplate(w, a.entry[name], data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func (a *App) page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { a.render(w, r, name, nil) }
}

// safeNext allows only same-site paths (no open redirect); defaults to the dashboard.
func safeNext(next string) string {
	// browsers drop tabs/newlines and treat \ as /, so "/\t/evil.com" would become "//evil.com"
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.ContainsAny(next, "\\\t\r\n") {
		return "/dashboard"
	}
	return next
}

// guestOnly renders an auth page, or sends logged-in users on to where they were going.
func (a *App) guestOnly(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if u, _ := a.currentUser(r); u != nil {
			http.Redirect(w, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
			return
		}
		a.render(w, r, name, nil)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return errors.New("content-type must be application/json") // also blocks cross-site form CSRF
	}
	return json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(v)
}

func formatVND(n int) string {
	s := strconv.Itoa(n)
	var out []byte
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, s[i])
	}
	return string(out)
}

func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// ---------- auth ----------

const sessionCookie = "sid"

func (a *App) currentUser(r *http.Request) (*User, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, err
	}
	u := &User{}
	err = a.db.QueryRow(`SELECT u.id, u.email, u.name, u.plan, u.phone, u.wedding_date FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > ?`, c.Value, time.Now()).Scan(&u.ID, &u.Email, &u.Name, &u.Plan, &u.Phone, &u.WeddingDate)
	if err != nil {
		return nil, err
	}
	u.Plan = a.planFor(u.Email, u.Plan)
	return u, nil
}

// planFor is the plan an account really gets: admins always have the top plan, whatever is stored.
func (a *App) planFor(email, stored string) string {
	if a.admins[strings.ToLower(email)] {
		return plans[len(plans)-1].ID
	}
	return stored
}

type authedHandler func(http.ResponseWriter, *http.Request, *User)

func (a *App) auth(h authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := a.currentUser(r)
		if err != nil {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				jsonErr(w, http.StatusUnauthorized, "chưa đăng nhập")
				return
			}
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		h(w, r, u)
	}
}

func (a *App) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token := randToken(32)
	exp := time.Now().Add(30 * 24 * time.Hour)
	if _, err := a.db.Exec(`INSERT INTO sessions(token, user_id, expires_at) VALUES(?,?,?)`, token, userID, exp); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", Expires: exp,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r)})
	return nil
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func (a *App) register(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	name := strings.TrimSpace(r.FormValue("name"))
	pw := r.FormValue("password")
	fail := func(msg string) {
		a.render(w, r, "register", map[string]any{"Error": msg, "Email": email, "Name": name})
	}
	if !emailRe.MatchString(email) || name == "" || len(name) > 100 {
		fail("Email hoặc tên không hợp lệ")
		return
	}
	if len(pw) < 8 || len(pw) > 72 {
		fail("Mật khẩu cần 8–72 ký tự")
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	var id int64
	if err := a.db.QueryRow(`INSERT INTO users(email, name, password_hash) VALUES(?,?,?) RETURNING id`, email, name, string(hash)).Scan(&id); err != nil {
		fail("Email đã được sử dụng")
		return
	}
	a.startSession(w, r, id)
	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	// per account too, so guessing one password from many IPs is still slow (per-IP limit is in rateLimit)
	if !a.limits.allow("login-email|"+email, 20, time.Hour) {
		tooMany(w, r)
		return
	}
	var id int64
	var hash string
	err := a.db.QueryRow(`SELECT id, password_hash FROM users WHERE email = ?`, email).Scan(&id, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("password"))) != nil {
		a.render(w, r, "login", map[string]any{"Error": "Sai email hoặc mật khẩu", "Email": email})
		return
	}
	a.startSession(w, r, id)
	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		a.db.Exec(`DELETE FROM sessions WHERE token = ?`, c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
