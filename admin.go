package storycard

import (
	"net/http"
	"strings"
	"time"
)

// adminOnly: signed in and listed in ADMIN_EMAILS; everyone else gets a 404 (the page doesn't exist for them).
func (a *App) adminOnly(h authedHandler) http.HandlerFunc {
	return a.auth(func(w http.ResponseWriter, r *http.Request, u *User) {
		if !a.admins[u.Email] {
			http.NotFound(w, r)
			return
		}
		h(w, r, u)
	})
}

type AdminUser struct {
	ID                int64
	Email, Name, Plan string
	Cards, Published  int
	IsAdmin           bool
	CreatedAt         time.Time
}

// ponytail: first 200 matches, no paging; add OFFSET paging when the user list outgrows a screen.
func (a *App) adminUsers(w http.ResponseWriter, r *http.Request, u *User) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	like := "%" + strings.ToLower(q) + "%"
	rows, err := a.db.Query(`SELECT u.id, u.email, u.name, u.plan, u.created_at,
		(SELECT COUNT(*) FROM cards c WHERE c.user_id = u.id),
		(SELECT COUNT(*) FROM cards c WHERE c.user_id = u.id AND c.published = 1)
		FROM users u WHERE lower(u.email) LIKE ? OR lower(u.name) LIKE ? ORDER BY u.id DESC LIMIT 200`, like, like)
	if err != nil {
		http.Error(w, "lỗi máy chủ", 500)
		return
	}
	defer rows.Close()
	var list []AdminUser
	count := map[string]int{}
	for rows.Next() {
		var x AdminUser
		rows.Scan(&x.ID, &x.Email, &x.Name, &x.Plan, &x.CreatedAt, &x.Cards, &x.Published)
		x.IsAdmin = a.admins[strings.ToLower(x.Email)]
		list = append(list, x)
		count[x.Plan]++
	}
	a.dash(w, r, u, "admin", map[string]any{"Users": list, "Q": q, "Count": count, "Plans": plans})
}

func (a *App) adminSetPlan(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Plan string `json:"plan"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	if _, ok := tierRank[in.Plan]; !ok {
		jsonErr(w, 400, "gói không tồn tại")
		return
	}
	res, err := a.db.Exec(`UPDATE users SET plan = ? WHERE id = ?`, in.Plan, r.PathValue("id"))
	if err != nil {
		serverErr(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		jsonErr(w, 404, "không tìm thấy tài khoản")
		return
	}
	writeJSON(w, 200, map[string]string{"plan": in.Plan})
}
