package storycard

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (a *App) userCards(u *User) []*Card {
	rows, err := a.db.Query(`SELECT `+cardCols+`,
		(SELECT COUNT(*) FROM rsvps WHERE card_id = cards.id AND attending = 1),
		(SELECT COUNT(*) FROM wishes WHERE card_id = cards.id)
		FROM cards WHERE user_id = ? ORDER BY updated_at DESC`, u.ID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []*Card
	for rows.Next() {
		var att, wi int
		c, err := scanCard(scanWith{rows, []any{&att, &wi}})
		if err == nil {
			c.Attending, c.Wish = att, wi
			out = append(out, c)
		}
	}
	return out
}

// scanWith lets scanCard read the standard columns plus a few extras.
type scanWith struct {
	row   interface{ Scan(...any) error }
	extra []any
}

func (s scanWith) Scan(dest ...any) error { return s.row.Scan(append(dest, s.extra...)...) }

type usage struct {
	Published, MaxImages, Views, StorageMB int
}

func (a *App) usage(u *User, cards []*Card) usage {
	var us usage
	for _, c := range cards {
		if c.Published {
			us.Published++
		}
		us.Views = max(us.Views, c.Views) // limits are per card, so show the busiest one
		n, _, _ := inspectDoc([]byte(c.Doc))
		us.MaxImages = max(us.MaxImages, n)
	}
	us.StorageMB = int(a.storageUsed(u.ID) >> 20)
	return us
}

func (a *App) dash(w http.ResponseWriter, r *http.Request, u *User, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["User"] = u
	data["Plan"] = findPlan(u.Plan)
	data["IsAdmin"] = a.admins[u.Email]
	a.render(w, r, name, data)
}

func (a *App) dashOverview(w http.ResponseWriter, r *http.Request, u *User) {
	cards := a.userCards(u)
	var wishes, rsvps int
	for _, c := range cards {
		wishes += c.Wish
		rsvps += c.Attending
	}
	a.dash(w, r, u, "overview", map[string]any{"Cards": cards, "Usage": a.usage(u, cards), "WishCount": wishes, "RSVPCount": rsvps})
}

func (a *App) dashPlan(w http.ResponseWriter, r *http.Request, u *User) {
	cards := a.userCards(u)
	a.dash(w, r, u, "plan", map[string]any{"Usage": a.usage(u, cards)})
}

func (a *App) dashCreate(w http.ResponseWriter, r *http.Request, u *User) {
	a.dash(w, r, u, "create", map[string]any{"Open": r.URL.Query().Get("template")})
}

func (a *App) dashInvitations(w http.ResponseWriter, r *http.Request, u *User) {
	cards := a.userCards(u)
	docs := map[int64]json.RawMessage{}
	for _, c := range cards {
		docs[c.ID] = json.RawMessage(c.Doc)
	}
	a.dash(w, r, u, "invitations", map[string]any{"Cards": cards, "Docs": docs})
}

type Guest struct {
	ID          int64
	Name, Token string
	Opened      bool
	RSVP        string // "", "yes", "no"
	People      int
}

type RSVP struct {
	Name, Message, Card string
	Attending           bool
	People              int
	CreatedAt           time.Time
}

var accountErrors = map[string]string{
	"invalid": "Thông tin không hợp lệ", "wrongpw": "Mật khẩu hiện tại không đúng", "shortpw": "Mật khẩu mới cần 8–72 ký tự",
}

// rsvps lists the latest answer per guest (guest link, else same name) so a changed answer isn't counted twice.
func (a *App) rsvps(where string, arg any) (list []RSVP, yes, no, people int) {
	rows, err := a.db.Query(`SELECT r.name, r.attending, r.people, r.message, r.created_at, c.title
		FROM rsvps r JOIN cards c ON c.id = r.card_id WHERE `+where+` AND r.id = (SELECT MAX(id) FROM rsvps x
			WHERE x.card_id = r.card_id AND COALESCE(CAST(x.guest_id AS TEXT), 'n:' || lower(trim(x.name))) = COALESCE(CAST(r.guest_id AS TEXT), 'n:' || lower(trim(r.name))))
		ORDER BY r.id DESC`, arg)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var x RSVP
		rows.Scan(&x.Name, &x.Attending, &x.People, &x.Message, &x.CreatedAt, &x.Card)
		if x.Attending {
			yes++
			people += x.People
		} else {
			no++
		}
		list = append(list, x)
	}
	return
}

func (a *App) dashInvitation(w http.ResponseWriter, r *http.Request, u *User) {
	c := a.ownCard(w, r, u)
	if c == nil {
		return
	}
	var guests []Guest
	rows, err := a.db.Query(`SELECT g.id, g.name, g.token, g.opened_at IS NOT NULL,
		COALESCE((SELECT CASE attending WHEN 1 THEN 'yes' ELSE 'no' END FROM rsvps WHERE guest_id = g.id ORDER BY id DESC LIMIT 1), ''),
		COALESCE((SELECT people FROM rsvps WHERE guest_id = g.id ORDER BY id DESC LIMIT 1), 0)
		FROM guests g WHERE g.card_id = ? ORDER BY g.id`, c.ID)
	if err != nil {
		http.Error(w, "lỗi máy chủ", 500)
		return
	}
	for rows.Next() {
		var g Guest
		rows.Scan(&g.ID, &g.Name, &g.Token, &g.Opened, &g.RSVP, &g.People)
		guests = append(guests, g)
	}
	rows.Close()
	list, yes, no, people := a.rsvps("r.card_id = ?", c.ID)
	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "overview"
	}
	a.dash(w, r, u, "invitation", map[string]any{
		"Card": c, "Doc": json.RawMessage(c.Doc), "Tab": tab, "Guests": guests,
		"RSVPs": list, "Yes": yes, "No": no, "People": people, "Wishes": a.wishes(c.ID, true),
		"Link": "//" + r.Host + "/c/" + c.Slug,
	})
}

func (a *App) dashWishes(w http.ResponseWriter, r *http.Request, u *User) {
	var list []Wish
	rows, err := a.db.Query(`SELECT w.id, w.name, w.message, w.hidden, w.created_at, c.title
		FROM wishes w JOIN cards c ON c.id = w.card_id WHERE c.user_id = ? ORDER BY w.id DESC LIMIT 500`, u.ID)
	if err == nil {
		for rows.Next() {
			var x Wish
			rows.Scan(&x.ID, &x.Name, &x.Message, &x.Hidden, &x.CreatedAt, &x.Card)
			list = append(list, x)
		}
		rows.Close()
	}
	a.dash(w, r, u, "wishes", map[string]any{"Wishes": list})
}

func (a *App) dashRSVPs(w http.ResponseWriter, r *http.Request, u *User) {
	list, yes, no, people := a.rsvps("c.user_id = ?", u.ID)
	a.dash(w, r, u, "rsvps", map[string]any{"RSVPs": list, "Yes": yes, "No": no, "People": people})
}

func (a *App) dashAccount(w http.ResponseWriter, r *http.Request, u *User) {
	a.dash(w, r, u, "account", map[string]any{"Saved": r.URL.Query().Get("saved"), "Error": accountErrors[r.URL.Query().Get("error")]})
}

func (a *App) saveAccount(w http.ResponseWriter, r *http.Request, u *User) {
	name := strings.TrimSpace(r.FormValue("name"))
	phone := strings.TrimSpace(r.FormValue("phone"))
	date := strings.TrimSpace(r.FormValue("wedding_date"))
	if name == "" || len(name) > 100 || len(phone) > 20 || len(date) > 10 {
		http.Redirect(w, r, "/dashboard/account?error=invalid", http.StatusSeeOther)
		return
	}
	a.db.Exec(`UPDATE users SET name = ?, phone = ?, wedding_date = ? WHERE id = ?`, name, phone, date, u.ID)
	http.Redirect(w, r, "/dashboard/account?saved=1", http.StatusSeeOther)
}

func (a *App) changePassword(w http.ResponseWriter, r *http.Request, u *User) {
	var hash string
	a.db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, u.ID).Scan(&hash)
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("current"))) != nil {
		http.Redirect(w, r, "/dashboard/account?error=wrongpw", http.StatusSeeOther)
		return
	}
	pw := r.FormValue("new")
	if len(pw) < 8 || len(pw) > 72 {
		http.Redirect(w, r, "/dashboard/account?error=shortpw", http.StatusSeeOther)
		return
	}
	h, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	a.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, string(h), u.ID)
	// sign out other sessions
	if c, err := r.Cookie(sessionCookie); err == nil {
		a.db.Exec(`DELETE FROM sessions WHERE user_id = ? AND token != ?`, u.ID, c.Value)
	}
	http.Redirect(w, r, "/dashboard/account?saved=1", http.StatusSeeOther)
}

func (a *App) dashFeedback(w http.ResponseWriter, r *http.Request, u *User) {
	a.dash(w, r, u, "feedback", map[string]any{"Sent": r.URL.Query().Get("sent")})
}

func (a *App) saveFeedback(w http.ResponseWriter, r *http.Request, u *User) {
	if msg := strings.TrimSpace(r.FormValue("message")); msg != "" && len(msg) <= 5000 {
		a.db.Exec(`INSERT INTO feedback(user_id, message) VALUES(?,?)`, u.ID, msg)
	}
	http.Redirect(w, r, "/dashboard/feedback?sent=1", http.StatusSeeOther)
}

func (a *App) editor(w http.ResponseWriter, r *http.Request, u *User) {
	if c := a.ownCard(w, r, u); c != nil {
		a.render(w, r, "editor", map[string]any{"User": u, "Card": c, "Doc": json.RawMessage(c.Doc), "Plan": findPlan(u.Plan)})
	}
}
