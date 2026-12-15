package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type client struct {
	t   *testing.T
	srv *httptest.Server
	c   *http.Client
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t, srv, &http.Client{Jar: jar}}
}

// get returns status, final path and body.
func (c *client) get(path string) (int, string, string) {
	r, err := c.c.Get(c.srv.URL + path)
	if err != nil {
		c.t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	return r.StatusCode, r.Request.URL.Path, string(b)
}

func (c *client) api(method, path string, body any) (int, map[string]any) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = strings.NewReader(string(b))
	}
	req, _ := http.NewRequest(method, c.srv.URL+path, rd)
	req.Header.Set("Content-Type", "application/json")
	r, err := c.c.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	var out map[string]any
	json.NewDecoder(r.Body).Decode(&out)
	return r.StatusCode, out
}

func (c *client) register(email string) {
	r, _ := c.c.PostForm(c.srv.URL+"/register", url.Values{"email": {email}, "name": {"Ánh"}, "password": {"secret123"}})
	if r.Request.URL.Path != "/dashboard" {
		c.t.Fatalf("register landed on %s", r.Request.URL.Path)
	}
}

// setup uses a fresh SQLite file, or with TEST_DATABASE_URL a Postgres database wiped clean first.
func setup(t *testing.T) (*App, *httptest.Server) {
	dsn := filepath.Join(t.TempDir(), "app.db")
	if pg := os.Getenv("TEST_DATABASE_URL"); pg != "" {
		db, err := sql.Open("pgx", pg)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
			t.Fatal(err)
		}
		db.Close()
		dsn = pg
	}
	app, err := newApp(dsn)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.routes())
	t.Cleanup(srv.Close)
	return app, srv
}

// Every page must render to the end: a template error mid-page still returns 200.
func mustRender(t *testing.T, c *client, path string) {
	t.Helper()
	code, _, body := c.get(path)
	if code != 200 || !strings.Contains(body, "</html>") {
		t.Fatalf("%s: %d, complete=%v", path, code, strings.Contains(body, "</html>"))
	}
}

func TestFlow(t *testing.T) {
	app, srv := setup(t)
	owner, guest := newClient(t, srv), newClient(t, srv)

	for _, p := range []string{"/", "/mau-thiep", "/mau-thiep/ivory", "/mau-thiep/night", "/pricing", "/login", "/register"} {
		mustRender(t, guest, p)
	}
	owner.register("a@b.co")
	if _, path, _ := owner.get("/register"); path != "/dashboard" {
		t.Fatalf("logged-in /register landed on %s", path)
	}

	code, j := owner.api("POST", "/api/cards", map[string]string{"template": "ivory"})
	if code != 200 {
		t.Fatalf("create: %d %v", code, j)
	}
	id := strconv.Itoa(int(j["id"].(float64)))
	c, _ := app.loadCard("id = ?", id)

	for _, p := range []string{"/dashboard", "/dashboard/plan", "/dashboard/create", "/dashboard/invitations", "/dashboard/wishes",
		"/dashboard/rsvps", "/dashboard/account", "/dashboard/feedback", "/editor/" + id} {
		mustRender(t, owner, p)
	}
	for _, tab := range []string{"overview", "send", "qr", "rsvp", "wishes", "settings"} {
		mustRender(t, owner, "/dashboard/invitations/"+id+"?tab="+tab)
	}

	// drafts: owner previews, guests get 404, nobody can RSVP
	if code, _, _ := guest.get("/c/" + c.Slug); code != 404 {
		t.Fatalf("draft visible to guest: %d", code)
	}
	mustRender(t, owner, "/c/"+c.Slug)
	if code, _ := guest.api("POST", "/api/c/"+c.Slug+"/rsvp", map[string]any{"name": "Lan", "attending": true}); code != 404 {
		t.Fatalf("rsvp on draft: %d", code)
	}

	// save a document carrying a script-injection attempt
	var doc map[string]any
	json.Unmarshal([]byte(c.Doc), &doc)
	doc["info"].(map[string]any)["groom"] = "</script><script>alert(1)</script>"
	if code, j := owner.api("PUT", "/api/cards/"+id, map[string]any{"doc": doc}); code != 200 {
		t.Fatalf("save: %d %v", code, j)
	}
	if code, _ := owner.api("PUT", "/api/cards/"+id, map[string]any{"doc": map[string]any{"nope": 1}}); code != 400 {
		t.Fatalf("invalid doc accepted: %d", code)
	}
	if code, _ := guest.api("PUT", "/api/cards/"+id, map[string]any{"doc": doc}); code != 401 {
		t.Fatalf("anon save: %d", code)
	}

	if code, j := owner.api("POST", "/api/cards/"+id+"/publish", nil); code != 200 {
		t.Fatalf("publish: %d %v", code, j)
	}
	_, _, body := guest.get("/c/" + c.Slug)
	if strings.Contains(body, "</script><script>alert(1)") {
		t.Fatal("script injection reached the page")
	}

	// guest interactions
	post := func(path string, body any) int {
		code, _ := guest.api("POST", "/api/c/"+c.Slug+path, body)
		return code
	}
	if post("/rsvp", map[string]any{"name": "Lan", "attending": true, "people": 3}) != 200 ||
		post("/wishes", map[string]any{"name": "Lan", "message": "Chúc mừng!"}) != 200 ||
		post("/like", nil) != 200 {
		t.Fatal("guest interaction failed")
	}
	// changing an RSVP replaces the earlier answer instead of adding to it
	if post("/rsvp", map[string]any{"name": "lan ", "attending": false}) != 200 {
		t.Fatal("second rsvp failed")
	}
	if _, yes, no, _ := app.rsvps("r.card_id = ?", id); yes != 0 || no != 1 {
		t.Fatalf("rsvp dedupe: yes=%d no=%d", yes, no)
	}
	post("/rsvp", map[string]any{"name": "Lan", "attending": true, "people": 3})
	if post("/wishes", map[string]any{"name": "", "message": ""}) != 400 {
		t.Fatal("empty wish accepted")
	}
	var people, views, likes int
	_, _, _, people = app.rsvps("r.card_id = ?", id)
	app.db.QueryRow(`SELECT views, likes FROM cards WHERE id = ?`, id).Scan(&views, &likes)
	if people != 3 || views != 1 || likes != 1 {
		t.Fatalf("people=%d views=%d likes=%d", people, views, likes)
	}

	// moderation: hidden wishes leave the public list; other users can't touch them
	var wid int
	app.db.QueryRow(`SELECT id FROM wishes`).Scan(&wid)
	other := newClient(t, srv)
	other.register("x@y.co")
	if code, _ := other.api("PATCH", "/api/wishes/"+strconv.Itoa(wid), map[string]bool{"hidden": true}); code != 404 {
		t.Fatalf("other user moderated wish: %d", code)
	}
	if code, _ := other.api("PUT", "/api/cards/"+id, map[string]any{"doc": doc}); code != 404 {
		t.Fatalf("other user saved card: %d", code)
	}
	owner.api("PATCH", "/api/wishes/"+strconv.Itoa(wid), map[string]bool{"hidden": true})
	if _, _, body := guest.get("/api/c/" + c.Slug + "/wishes"); strings.Contains(body, "Chúc mừng") {
		t.Fatal("hidden wish still public")
	}

	// plan limits (free): one published card, no premium templates, 10 images
	_, j = owner.api("POST", "/api/cards", map[string]string{"template": "mist"})
	id2 := strconv.Itoa(int(j["id"].(float64)))
	if code, _ := owner.api("POST", "/api/cards/"+id2+"/publish", nil); code != 403 {
		t.Fatalf("second publish on free: %d", code)
	}
	_, j = owner.api("POST", "/api/cards", map[string]string{"template": "night"})
	id3 := strconv.Itoa(int(j["id"].(float64)))
	owner.api("POST", "/api/cards/"+id+"/unpublish", nil)
	if code, _ := owner.api("POST", "/api/cards/"+id3+"/publish", nil); code != 403 {
		t.Fatalf("premium template published on free: %d", code)
	}
	album := make([]string, 11)
	for i := range album {
		album[i] = "/uploads/x" + strconv.Itoa(i) + ".jpg"
	}
	doc["sections"] = []any{map[string]any{"blocks": []any{map[string]any{"type": "album", "images": album}}}}
	if code, _ := owner.api("PUT", "/api/cards/"+id, map[string]any{"doc": doc}); code != 403 {
		t.Fatalf("11 images on free: %d", code)
	}
	// paid features are refused by the server, not just hidden in the editor
	doc["sections"] = []any{map[string]any{"blocks": []any{}}}
	doc["settings"] = map[string]any{"music": "/uploads/a.mp3"}
	if code, _ := owner.api("PUT", "/api/cards/"+id, map[string]any{"doc": doc}); code != 403 {
		t.Fatalf("music on free: %d", code)
	}
	doc["settings"] = map[string]any{}
	doc["sections"] = []any{map[string]any{"blocks": []any{map[string]any{"type": "button", "href": "https://x.co"}}}}
	if code, _ := owner.api("PUT", "/api/cards/"+id, map[string]any{"doc": doc}); code != 403 {
		t.Fatalf("link on free: %d", code)
	}
	// cross-site form posts are rejected
	req, _ := http.NewRequest("POST", srv.URL+"/api/cards/"+id+"/unpublish", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if r, _ := owner.c.Do(req); r.StatusCode != 403 {
		t.Fatalf("cross-site post: %d", r.StatusCode)
	}
	if code, _ := owner.api("POST", "/api/cards/"+id+"/guests", map[string]string{"names": "Nam"}); code != 403 {
		t.Fatalf("guest links on free: %d", code)
	}
	if code, _ := owner.api("PATCH", "/api/cards/"+id, map[string]string{"slug": "huy-anh"}); code != 403 {
		t.Fatalf("custom slug on free: %d", code)
	}
}

func TestPremiumGuestLinks(t *testing.T) {
	app, srv := setup(t)
	owner, guest := newClient(t, srv), newClient(t, srv)
	owner.register("p@b.co")
	app.db.Exec(`UPDATE users SET plan = 'premium'`)
	_, j := owner.api("POST", "/api/cards", map[string]string{"template": "night"})
	id := strconv.Itoa(int(j["id"].(float64)))
	if code, j := owner.api("PATCH", "/api/cards/"+id, map[string]string{"slug": "huy-anh"}); code != 200 {
		t.Fatalf("slug: %d %v", code, j)
	}
	if code, j := owner.api("POST", "/api/cards/"+id+"/publish", nil); code != 200 {
		t.Fatalf("publish: %d %v", code, j)
	}
	owner.api("POST", "/api/cards/"+id+"/guests", map[string]string{"names": "Chị Lan\n\nAnh Nam"})
	var token string
	app.db.QueryRow(`SELECT token FROM guests WHERE name = 'Chị Lan'`).Scan(&token)
	if _, _, body := guest.get("/c/huy-anh?g=" + token); !strings.Contains(body, "Chị Lan") {
		t.Fatal("guest name not on card")
	}
	var opened bool
	app.db.QueryRow(`SELECT opened_at IS NOT NULL FROM guests WHERE token = ?`, token).Scan(&opened)
	if !opened {
		t.Fatal("open not tracked")
	}
	mustRender(t, owner, "/dashboard/invitations/"+id+"?tab=send")
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"": "/dashboard", "https://evil.com": "/dashboard", "//evil.com": "/dashboard", "/\\evil.com": "/dashboard",
		"/\t/evil.com": "/dashboard", "/a\\b": "/dashboard",
		"/dashboard/create?template=sage": "/dashboard/create?template=sage",
	} {
		if got := safeNext(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestLoginKeepsNext(t *testing.T) {
	_, srv := setup(t)
	c := newClient(t, srv)
	c.register("x@y.co")
	c.c.PostForm(srv.URL+"/logout", nil)
	r, _ := c.c.Get(srv.URL + "/dashboard/create?template=sage")
	next := r.Request.URL.Query().Get("next")
	if r.Request.URL.Path != "/login" || next != "/dashboard/create?template=sage" {
		t.Fatalf("got %s next=%q", r.Request.URL, next)
	}
	r, _ = c.c.PostForm(srv.URL+"/login", url.Values{"email": {"x@y.co"}, "password": {"secret123"}, "next": {next}})
	if r.Request.URL.RequestURI() != "/dashboard/create?template=sage" {
		t.Fatalf("after login: %s", r.Request.URL.RequestURI())
	}
}

func TestFormatVND(t *testing.T) {
	for in, want := range map[int]string{0: "0", 999: "999", 149000: "149.000", 1234567: "1.234.567"} {
		if got := formatVND(in); got != want {
			t.Errorf("%d: %s", in, got)
		}
	}
}

func TestAdmin(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", " Boss@x.co ")
	app, srv := setup(t)
	boss, user := newClient(t, srv), newClient(t, srv)
	boss.register("boss@x.co")
	user.register("u@x.co")
	var uid string
	app.db.QueryRow(`SELECT id FROM users WHERE email = 'u@x.co'`).Scan(&uid)

	// regular users can't see or use the admin screen
	if code, _, _ := user.get("/admin"); code != 404 {
		t.Fatalf("user saw admin: %d", code)
	}
	if code, _ := user.api("PATCH", "/api/admin/users/"+uid, map[string]string{"plan": "premium"}); code != 404 {
		t.Fatalf("user granted plan: %d", code)
	}

	mustRender(t, boss, "/admin")
	if code, _ := boss.api("PATCH", "/api/admin/users/"+uid, map[string]string{"plan": "gold"}); code != 400 {
		t.Fatalf("unknown plan: %d", code)
	}
	if code, _ := boss.api("PATCH", "/api/admin/users/"+uid, map[string]string{"plan": "basic"}); code != 200 {
		t.Fatalf("grant: %d", code)
	}
	if _, _, body := user.get("/dashboard/plan"); !strings.Contains(body, "<b>Basic</b>") {
		t.Fatal("grant not applied")
	}

	// the admin works at the top plan: premium template + custom slug, though stored plan is free
	_, j := boss.api("POST", "/api/cards", map[string]string{"template": "night"})
	id := strconv.Itoa(int(j["id"].(float64)))
	if code, j := boss.api("PATCH", "/api/cards/"+id, map[string]string{"slug": "boss-card"}); code != 200 {
		t.Fatalf("admin slug: %d %v", code, j)
	}
	if code, j := boss.api("POST", "/api/cards/"+id+"/publish", nil); code != 200 {
		t.Fatalf("admin publish premium: %d %v", code, j)
	}
	if code, _, _ := user.get("/c/boss-card"); code != 200 { // premium template stays open for guests
		t.Fatalf("admin card for guests: %d", code)
	}
}

func TestSecurity(t *testing.T) {
	_, srv := setup(t)
	c := newClient(t, srv)
	r, _ := c.c.Get(srv.URL + "/")
	for _, h := range []string{"Content-Security-Policy", "X-Frame-Options", "Referrer-Policy", "X-Content-Type-Options"} {
		if r.Header.Get(h) == "" {
			t.Errorf("missing %s", h)
		}
	}
	// password guessing is cut off
	code := 0
	for i := 0; i < 12; i++ {
		r, _ := c.c.PostForm(srv.URL+"/login", url.Values{"email": {"a@b.co"}, "password": {"guess" + strconv.Itoa(i)}})
		code = r.StatusCode
	}
	if code != 429 {
		t.Fatalf("12th login attempt: %d", code)
	}
}

func TestUpload(t *testing.T) {
	_, srv := setup(t)
	c := newClient(t, srv)
	c.register("up@x.co")
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 100)...)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "a.png")
	fw.Write(png)
	mw.Close()
	req, _ := http.NewRequest("POST", srv.URL+"/api/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	r, err := c.c.Do(req)
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("upload: %v %v", err, r.Status)
	}
	var j map[string]string
	json.NewDecoder(r.Body).Decode(&j)
	r, _ = http.Get(srv.URL + j["url"]) // anyone can fetch it, like an <img>
	got, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "image/png" || !bytes.Equal(got, png) {
		t.Fatalf("serve: %d %s %d bytes", r.StatusCode, r.Header.Get("Content-Type"), len(got))
	}
	if r, _ := http.Get(srv.URL + "/uploads/nope.png"); r.StatusCode != 404 {
		t.Fatalf("missing upload: %d", r.StatusCode)
	}
}

// every template builds a valid document whose pictures are served
func TestTemplates(t *testing.T) {
	_, srv := setup(t)
	for _, tp := range templates {
		doc, _ := json.Marshal(buildDoc(tp))
		n, _, ok := inspectDoc(doc)
		if !ok || n > findPlan(tp.Tier).Images {
			t.Fatalf("%s: ok=%v images=%d", tp.ID, ok, n)
		}
		if tp.Cover != "" && !bytes.Contains(doc, []byte(tplPhoto)) {
			t.Fatalf("%s: cover %q has no photo", tp.ID, tp.Cover)
		}
	}
	res, err := http.Get(srv.URL + tplPhoto)
	if err != nil || res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("placeholder photo: %v %v", err, res)
	}
}
