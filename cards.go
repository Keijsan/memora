package storycard

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Card struct {
	ID, UserID      int64
	Slug, Title     string
	Template, Doc   string
	Published       bool
	ExpiresAt       *time.Time
	Views, Likes    int
	UpdatedAt       time.Time
	Attending, Wish int // filled by list queries
}

// Live: guests can open it right now.
func (c *Card) Live() bool { return c.Published && !c.Expired() }

func (c *Card) Expired() bool { return c.ExpiresAt != nil && c.ExpiresAt.Before(time.Now()) }

const cardCols = `id, user_id, slug, title, template, doc, published, expires_at, views, likes, updated_at`

func scanCard(row interface{ Scan(...any) error }) (*Card, error) {
	c := &Card{}
	var exp sql.NullTime
	err := row.Scan(&c.ID, &c.UserID, &c.Slug, &c.Title, &c.Template, &c.Doc, &c.Published, &exp, &c.Views, &c.Likes, &c.UpdatedAt)
	if exp.Valid {
		c.ExpiresAt = &exp.Time
	}
	return c, err
}

func (a *App) loadCard(where string, arg any) (*Card, error) {
	return scanCard(a.db.QueryRow(`SELECT `+cardCols+` FROM cards WHERE `+where, arg))
}

// ownCard loads card {id} from the path and checks it belongs to u.
func (a *App) ownCard(w http.ResponseWriter, r *http.Request, u *User) *Card {
	c, err := a.loadCard("id = ?", r.PathValue("id"))
	if err != nil || c.UserID != u.ID {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			jsonErr(w, http.StatusNotFound, "không tìm thấy thiệp")
		} else {
			http.NotFound(w, r)
		}
		return nil
	}
	return c
}

func templateDoc(t Template) json.RawMessage {
	b, _ := json.Marshal(buildDoc(t))
	return b
}

// inspectDoc parses a card document: images it uses and the paid features (Plan.Can key → label) it needs.
func inspectDoc(doc []byte) (images int, paid map[string]string, ok bool) {
	var d struct {
		Settings struct{ Music string }
		Sections []struct {
			Bg     struct{ Image string }
			Blocks []struct {
				Type, Src, URL, Href, Link string
				Images                     []string
			}
		}
	}
	if len(doc) > 2<<20 || json.Unmarshal(doc, &d) != nil || d.Sections == nil {
		return 0, nil, false
	}
	paid = map[string]string{}
	if d.Settings.Music != "" {
		paid["music"] = "Nhạc nền riêng"
	}
	for _, s := range d.Sections {
		if s.Bg.Image != "" {
			images++
		}
		for _, b := range s.Blocks {
			if b.Src != "" {
				images++
			}
			images += len(b.Images)
			if b.Type == "album" && len(b.Images) > 0 {
				paid["album"] = "Album ảnh"
			}
			if b.Type == "video" && b.URL != "" {
				paid["youtube"] = "Video YouTube"
			}
			if b.Href != "" || b.Link != "" {
				paid["links"] = "Gắn liên kết"
			}
		}
	}
	return images, paid, true
}

// checkDoc validates a document against a plan. The editor hides paid tools too, but only this check is binding.
func checkDoc(doc []byte, p Plan) (status int, msg string) {
	images, paid, ok := inspectDoc(doc)
	if !ok {
		return 400, "dữ liệu thiệp không hợp lệ"
	}
	for feat, what := range paid {
		if !p.Can[feat] {
			return 403, what + " cần gói Basic trở lên"
		}
	}
	if images > p.Images {
		return 403, "gói " + p.Name + " cho tối đa " + strconv.Itoa(p.Images) + " ảnh mỗi thiệp (đang có " + strconv.Itoa(images) + ")"
	}
	return 0, ""
}

// manageKeys are the doc parts edited on the card's manage page rather than in the editor.
// Each side saves only its own parts, so a stale copy open in one can't wipe the other's changes.
var manageKeys = []string{"share", "banks"}

// mergeDoc returns base with keys replaced by their values in from (removed if from lacks them).
func mergeDoc(base, from []byte, keys []string) ([]byte, error) {
	var b, f map[string]json.RawMessage
	if err := json.Unmarshal(base, &b); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(from, &f); err != nil {
		return nil, err
	}
	for _, k := range keys {
		if v, ok := f[k]; ok {
			b[k] = v
		} else {
			delete(b, k)
		}
	}
	return json.Marshal(b)
}

// serverErr logs the cause and tells the client only that something failed.
func serverErr(w http.ResponseWriter, err error) {
	log.Printf("server error: %v", err)
	jsonErr(w, 500, "lỗi máy chủ, thử lại sau")
}

// ---------- templates ----------

func (a *App) listTemplates(w http.ResponseWriter, r *http.Request) {
	type tpl struct {
		ID       string          `json:"id"`
		Name     string          `json:"name"`
		Category string          `json:"category"`
		Tier     string          `json:"tier"`
		Doc      json.RawMessage `json:"doc"`
	}
	out := make([]tpl, len(templates))
	for i, t := range templates {
		out[i] = tpl{t.ID, t.Name, t.Category, t.Tier, templateDoc(t)}
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, 200, out)
}

func (a *App) templateDemo(w http.ResponseWriter, r *http.Request) {
	t, ok := findTemplate(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.render(w, r, "card", map[string]any{"Doc": templateDoc(t), "Title": t.Name, "Guest": "Quý khách", "Demo": true, "TemplateID": t.ID})
}

// ---------- owner API ----------

func (a *App) createCard(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Template string `json:"template"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	t, ok := findTemplate(in.Template)
	if !ok {
		jsonErr(w, 400, "mẫu không tồn tại")
		return
	}
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM cards WHERE user_id = ?`, u.ID).Scan(&n)
	if n >= 10 {
		jsonErr(w, 403, "tối đa 10 thiệp mỗi tài khoản — xoá bớt bản nháp cũ nhé")
		return
	}
	var id int64
	err := a.db.QueryRow(`INSERT INTO cards(user_id, slug, title, template, doc) VALUES(?,?,?,?,?) RETURNING id`,
		u.ID, randToken(5), "Thiệp từ mẫu "+t.Name, t.ID, string(templateDoc(t))).Scan(&id)
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]int64{"id": id})
}

func (a *App) saveDoc(w http.ResponseWriter, r *http.Request, u *User) {
	c := a.ownCard(w, r, u)
	if c == nil {
		return
	}
	var in struct {
		Doc json.RawMessage `json:"doc"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, "dữ liệu thiệp không hợp lệ")
		return
	}
	if st, msg := checkDoc(in.Doc, findPlan(u.Plan)); st != 0 {
		jsonErr(w, st, msg)
		return
	}
	doc, err := mergeDoc(in.Doc, []byte(c.Doc), manageKeys) // keep what the manage page saved
	if err != nil {
		serverErr(w, err)
		return
	}
	if _, err := a.db.Exec(`UPDATE cards SET doc = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, string(doc), c.ID); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,49}$`)

func (a *App) patchCard(w http.ResponseWriter, r *http.Request, u *User) {
	c := a.ownCard(w, r, u)
	if c == nil {
		return
	}
	var in struct {
		Title *string         `json:"title"`
		Slug  *string         `json:"slug"`
		Share json.RawMessage `json:"share"`
		Banks json.RawMessage `json:"banks"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" || len(t) > 200 {
			jsonErr(w, 400, "tên thiệp 1–200 ký tự")
			return
		}
		c.Title = t
	}
	if in.Slug != nil {
		s := strings.ToLower(strings.TrimSpace(*in.Slug))
		if s != c.Slug {
			if !findPlan(u.Plan).Can["customSlug"] {
				jsonErr(w, 403, "link riêng theo tên hai bạn cần gói Premium")
				return
			}
			if !slugRe.MatchString(s) {
				jsonErr(w, 400, "link chỉ gồm a-z, 0-9, dấu gạch ngang (3–50 ký tự)")
				return
			}
		}
		c.Slug = s
	}
	if in.Share != nil || in.Banks != nil {
		part := map[string]json.RawMessage{"share": in.Share, "banks": in.Banks}
		keys := []string{}
		for k, v := range part {
			if v != nil {
				keys = append(keys, k)
			}
		}
		b, _ := json.Marshal(part)
		doc, err := mergeDoc([]byte(c.Doc), b, keys)
		if err != nil || len(doc) > 2<<20 {
			jsonErr(w, 400, "dữ liệu không hợp lệ")
			return
		}
		c.Doc = string(doc)
	}
	if _, err := a.db.Exec(`UPDATE cards SET title = ?, slug = ?, doc = ? WHERE id = ?`, c.Title, c.Slug, c.Doc, c.ID); err != nil {
		jsonErr(w, 409, "link đã có người dùng")
		return
	}
	writeJSON(w, 200, map[string]string{"title": c.Title, "slug": c.Slug})
}

func (a *App) deleteCard(w http.ResponseWriter, r *http.Request, u *User) {
	if c := a.ownCard(w, r, u); c != nil {
		a.db.Exec(`DELETE FROM cards WHERE id = ?`, c.ID)
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *App) publish(w http.ResponseWriter, r *http.Request, u *User) {
	c := a.ownCard(w, r, u)
	if c == nil {
		return
	}
	p := findPlan(u.Plan)
	t, _ := findTemplate(c.Template)
	if tierRank[t.Tier] > tierRank[p.ID] {
		jsonErr(w, 403, "mẫu "+t.Name+" cần gói "+findPlan(t.Tier).Name+" để xuất bản")
		return
	}
	if st, msg := checkDoc([]byte(c.Doc), p); st != 0 {
		jsonErr(w, st, msg+" — gỡ ra khỏi thiệp hoặc nâng gói để xuất bản")
		return
	}
	start := a.firstPublished(c.ID)
	exp := start.AddDate(0, p.Months, 0)
	if time.Now().After(exp) {
		jsonErr(w, 403, "thiệp đã hết hạn gói "+p.Name+" — nâng gói để mở lại")
		return
	}
	// the limit check and the update are one statement, so parallel publishes can't both pass
	res, err := a.db.Exec(`UPDATE cards SET published = 1, published_at = ?, expires_at = ?
		WHERE id = ? AND (SELECT COUNT(*) FROM cards WHERE user_id = ? AND published = 1 AND id != ?) < ?`,
		start, exp, c.ID, u.ID, c.ID, p.Cards)
	if err != nil {
		serverErr(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		jsonErr(w, 403, "gói "+p.Name+" xuất bản được "+strconv.Itoa(p.Cards)+" thiệp — gỡ thiệp khác hoặc nâng gói")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "slug": c.Slug})
}

// firstPublished is when the card first went live (now if never); expiry counts from it.
func (a *App) firstPublished(id int64) time.Time {
	var t *time.Time
	a.db.QueryRow(`SELECT published_at FROM cards WHERE id = ?`, id).Scan(&t)
	if t == nil {
		return time.Now()
	}
	return *t
}

func (a *App) unpublish(w http.ResponseWriter, r *http.Request, u *User) {
	if c := a.ownCard(w, r, u); c != nil {
		a.db.Exec(`UPDATE cards SET published = 0 WHERE id = ?`, c.ID)
		writeJSON(w, 200, map[string]bool{"ok": true})
	}
}

func (a *App) addGuests(w http.ResponseWriter, r *http.Request, u *User) {
	c := a.ownCard(w, r, u)
	if c == nil {
		return
	}
	if !findPlan(u.Plan).Can["guestNames"] {
		jsonErr(w, 403, "link riêng từng khách cần gói Basic trở lên")
		return
	}
	var in struct {
		Names string `json:"names"` // one per line
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	n := 0
	for _, name := range strings.Split(in.Names, "\n") {
		if name = strings.TrimSpace(name); name != "" && len(name) <= 100 {
			if _, err := a.db.Exec(`INSERT INTO guests(card_id, name, token) VALUES(?,?,?)`, c.ID, name, randToken(6)); err != nil {
				serverErr(w, err)
				return
			}
			n++
		}
	}
	writeJSON(w, 200, map[string]int{"added": n})
}

func (a *App) deleteGuest(w http.ResponseWriter, r *http.Request, u *User) {
	if c := a.ownCard(w, r, u); c != nil {
		a.db.Exec(`DELETE FROM guests WHERE id = ? AND card_id = ?`, r.PathValue("gid"), c.ID)
		w.WriteHeader(http.StatusNoContent)
	}
}

// ownWish returns the wish id if it belongs to one of u's cards.
func (a *App) ownWish(w http.ResponseWriter, r *http.Request, u *User) (int64, bool) {
	var id int64
	err := a.db.QueryRow(`SELECT w.id FROM wishes w JOIN cards c ON c.id = w.card_id WHERE w.id = ? AND c.user_id = ?`,
		r.PathValue("wid"), u.ID).Scan(&id)
	if err != nil {
		jsonErr(w, 404, "không tìm thấy lời chúc")
		return 0, false
	}
	return id, true
}

func (a *App) moderateWish(w http.ResponseWriter, r *http.Request, u *User) {
	id, ok := a.ownWish(w, r, u)
	if !ok {
		return
	}
	var in struct {
		Hidden bool `json:"hidden"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	a.db.Exec(`UPDATE wishes SET hidden = ? WHERE id = ?`, in.Hidden, id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) deleteWish(w http.ResponseWriter, r *http.Request, u *User) {
	if id, ok := a.ownWish(w, r, u); ok {
		a.db.Exec(`DELETE FROM wishes WHERE id = ?`, id)
		w.WriteHeader(http.StatusNoContent)
	}
}

// ---------- upload ----------

var botUA = regexp.MustCompile(`(?i)bot|crawl|spider|facebookexternalhit|preview`)

var allowedUploads = map[string]string{
	"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif", "audio/mpeg": ".mp3",
}

// storageUsed counts files a card still uses, plus the last day's uploads (not saved into a card yet).
// ponytail: unused files stay in the uploads table; add a cleanup job when database size matters.
func (a *App) storageUsed(userID int64) int64 {
	var n int64
	a.db.QueryRow(`SELECT COALESCE(SUM(size), 0) FROM uploads u WHERE user_id = ? AND (created_at > ?
		OR EXISTS (SELECT 1 FROM cards c WHERE c.user_id = u.user_id AND c.doc LIKE '%' || u.path || '%'))`,
		userID, time.Now().UTC().Add(-24*time.Hour)).Scan(&n)
	return n
}

// sniffUpload is http.DetectContentType plus MP3s without an ID3 tag (raw MPEG frame sync).
func sniffUpload(head []byte) string {
	if len(head) > 1 && head[0] == 0xFF && head[1]&0xE0 == 0xE0 {
		return "audio/mpeg"
	}
	return http.DetectContentType(head)
}

// maxUpload stays under serverless request limits (Vercel: 4.5MB); the browser shrinks photos before sending.
const maxUpload = 4 << 20

// ponytail: files live in the database (no lasting disk on serverless); move to Vercel Blob/R2 when the DB grows.
func (a *App) upload(w http.ResponseWriter, r *http.Request, u *User) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+64<<10)
	f, _, err := r.FormFile("file")
	if err != nil {
		jsonErr(w, 400, "file quá lớn hoặc thiếu (tối đa 4MB)")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxUpload+1))
	if err != nil || len(data) > maxUpload {
		jsonErr(w, 400, "file quá lớn (tối đa 4MB)")
		return
	}
	ctype := sniffUpload(data[:min(len(data), 512)])
	ext, ok := allowedUploads[ctype]
	if !ok {
		jsonErr(w, 400, "chỉ nhận JPG, PNG, WEBP, GIF, MP3")
		return
	}
	p := findPlan(u.Plan)
	if a.storageUsed(u.ID)+int64(len(data)) > int64(p.StorageMB)<<20 {
		jsonErr(w, 403, "hết dung lượng gói "+p.Name+" ("+strconv.Itoa(p.StorageMB)+" MB)")
		return
	}
	name := randToken(12) + ext
	if _, err := a.db.Exec(`INSERT INTO uploads(user_id, path, size, ctype, data) VALUES(?,?,?,?,?)`, u.ID, name, len(data), ctype, data); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"url": "/uploads/" + name})
}

func (a *App) serveUpload(w http.ResponseWriter, r *http.Request) {
	var ctype string
	var data []byte
	if a.db.QueryRow(`SELECT ctype, data FROM uploads WHERE path = ?`, r.PathValue("name")).Scan(&ctype, &data) != nil || data == nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox") // an upload opened directly can't run anything
	h.Set("Cache-Control", "public, max-age=31536000, immutable")   // names are random and never reused: CDN keeps them
	w.Write(data)
}

// ---------- public card ----------

type Wish struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Message   string    `json:"message"`
	Hidden    bool      `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	Card      string    `json:"-"`
}

func (a *App) wishes(cardID int64, withHidden bool) []Wish {
	out := []Wish{}
	q := `SELECT id, name, message, hidden, created_at FROM wishes WHERE card_id = ?`
	if !withHidden {
		q += ` AND hidden = 0`
	}
	rows, err := a.db.Query(q+` ORDER BY id DESC LIMIT 300`, cardID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var x Wish
		rows.Scan(&x.ID, &x.Name, &x.Message, &x.Hidden, &x.CreatedAt)
		out = append(out, x)
	}
	return out
}

func (a *App) publicCard(w http.ResponseWriter, r *http.Request) {
	c, err := a.loadCard("slug = ?", r.PathValue("slug"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var plan, email string
	a.db.QueryRow(`SELECT plan, email FROM users WHERE id = ?`, c.UserID).Scan(&plan, &email)
	p := findPlan(a.planFor(email, plan))

	if c.Expired() { // upgraded since publishing? the longer plan extends the card
		if exp := a.firstPublished(c.ID).AddDate(0, p.Months, 0); exp.After(time.Now()) {
			a.db.Exec(`UPDATE cards SET expires_at = ? WHERE id = ?`, exp, c.ID)
			c.ExpiresAt = &exp
		}
	}
	t, _ := findTemplate(c.Template)
	u, _ := a.currentUser(r)
	isOwner := u != nil && u.ID == c.UserID // owner can always preview, even drafts
	if !isOwner {
		switch {
		case !c.Published:
			http.NotFound(w, r)
			return
		case c.Expired():
			http.Error(w, "Thiệp đã hết hạn hiển thị.", http.StatusGone)
			return
		case c.Views >= p.Views, tierRank[t.Tier] > tierRank[p.ID]: // over quota, or plan downgraded below the template
			http.Error(w, "Thiệp đang tạm khoá theo gói hiện tại của chủ thiệp.", http.StatusPaymentRequired)
			return
		}
		// link previews (Zalo/Facebook fetching og tags) and HEAD checks aren't guests
		// once per visitor per 6h, so reloading can't burn the owner's view quota
		if r.Method == http.MethodGet && !botUA.MatchString(r.UserAgent()) &&
			a.limits.allow("view|"+clientIP(r)+"|"+strconv.FormatInt(c.ID, 10), 1, 6*time.Hour) {
			a.db.Exec(`UPDATE cards SET views = views + 1 WHERE id = ?`, c.ID)
		}
	}
	guest, guestToken := "Quý khách", ""
	if t := r.URL.Query().Get("g"); t != "" && p.Can["guestNames"] {
		var name string
		if a.db.QueryRow(`SELECT name FROM guests WHERE token = ? AND card_id = ?`, t, c.ID).Scan(&name) == nil {
			guest, guestToken = name, t
			if !isOwner {
				a.db.Exec(`UPDATE guests SET opened_at = COALESCE(opened_at, CURRENT_TIMESTAMP) WHERE token = ?`, t)
			}
		}
	}
	var meta docMeta
	json.Unmarshal([]byte(c.Doc), &meta)
	title := meta.Share.Title
	if title == "" {
		title = c.Title
	}
	a.render(w, r, "card", map[string]any{
		"Doc": json.RawMessage(c.Doc), "Slug": c.Slug, "Title": title, "Desc": meta.Share.Desc, "Image": meta.Share.Image,
		"Guest": guest, "GuestToken": guestToken, "Watermark": !p.Can["nologo"],
		"Wishes": a.wishes(c.ID, false), "Likes": c.Likes, "Preview": isOwner && !c.Published,
	})
}

// liveCardID returns the id of a published, unexpired card.
func (a *App) liveCardID(w http.ResponseWriter, slug string) (int64, bool) {
	c, err := a.loadCard("slug = ?", slug)
	if err != nil {
		jsonErr(w, 404, "không tìm thấy thiệp")
		return 0, false
	}
	if !c.Published || c.Expired() {
		jsonErr(w, 404, "thiệp chưa được xuất bản — xuất bản để khách gửi phản hồi")
		return 0, false
	}
	return c.ID, true
}

func (a *App) rsvp(w http.ResponseWriter, r *http.Request) {
	id, ok := a.liveCardID(w, r.PathValue("slug"))
	if !ok {
		return
	}
	var in struct {
		Name      string `json:"name"`
		Attending bool   `json:"attending"`
		People    int    `json:"people"`
		Message   string `json:"message"`
		Guest     string `json:"guest"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 100 || len(in.Message) > 1000 || in.People < 0 || in.People > 20 {
		jsonErr(w, 400, "thông tin không hợp lệ")
		return
	}
	if !in.Attending {
		in.People = 0
	} else if in.People == 0 {
		in.People = 1
	}
	var guestID sql.NullInt64
	if in.Guest != "" {
		a.db.QueryRow(`SELECT id FROM guests WHERE token = ? AND card_id = ?`, in.Guest, id).Scan(&guestID)
	}
	a.db.Exec(`INSERT INTO rsvps(card_id, guest_id, name, attending, people, message) VALUES(?,?,?,?,?,?)`,
		id, guestID, in.Name, in.Attending, in.People, in.Message)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) addWish(w http.ResponseWriter, r *http.Request) {
	id, ok := a.liveCardID(w, r.PathValue("slug"))
	if !ok {
		return
	}
	var in Wish
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	in.Name, in.Message = strings.TrimSpace(in.Name), strings.TrimSpace(in.Message)
	if in.Name == "" || in.Message == "" || len(in.Name) > 100 || len(in.Message) > 1000 {
		jsonErr(w, 400, "vui lòng nhập tên và lời chúc")
		return
	}
	a.db.Exec(`INSERT INTO wishes(card_id, name, message) VALUES(?,?,?)`, id, in.Name, in.Message)
	writeJSON(w, 200, a.wishes(id, false))
}

func (a *App) listWishes(w http.ResponseWriter, r *http.Request) {
	if id, ok := a.liveCardID(w, r.PathValue("slug")); ok {
		writeJSON(w, 200, a.wishes(id, false))
	}
}

// ponytail: likes are not deduplicated server-side (the page remembers in localStorage); add per-IP limits if counts get gamed.
func (a *App) like(w http.ResponseWriter, r *http.Request) {
	id, ok := a.liveCardID(w, r.PathValue("slug"))
	if !ok {
		return
	}
	var likes int
	a.db.QueryRow(`UPDATE cards SET likes = likes + 1 WHERE id = ? RETURNING likes`, id).Scan(&likes)
	writeJSON(w, 200, map[string]int{"likes": likes})
}
