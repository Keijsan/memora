package main

import "fmt"

// ---------- plans ----------

type Plan struct {
	ID, Name, Tagline string
	Months            int // how long a published card stays online
	Cards             int // publishable cards
	Images            int // uploaded images per card
	Views             int // views per card
	StorageMB         int
	Features          []string // shown on pricing
	Can               map[string]bool
}

var plans = []Plan{
	{ID: "free", Name: "Free", Tagline: "Dùng thử trước khi quyết định", Months: 6, Cards: 1, Images: 10, Views: 300, StorageMB: 100,
		Features: []string{"Tạo thử 1 thiệp", "Xem giao diện thật trước khi mua"},
		Can:      map[string]bool{}},
	{ID: "basic", Name: "Basic", Tagline: "Đủ cho một đám cưới trọn vẹn", Months: 24, Cards: 1, Images: 50, Views: 10000, StorageMB: 1024,
		Features: []string{"Bỏ logo trên thiệp", "Tự động điền tên từng khách mời", "Album ảnh cưới", "Dùng nhạc riêng", "Chèn video YouTube", "Gắn liên kết vào thiệp", "Xuất bản mẫu Basic"},
		Can:      map[string]bool{"nologo": true, "guestNames": true, "album": true, "music": true, "youtube": true, "links": true}},
	{ID: "premium", Name: "Premium", Tagline: "Khi bạn muốn thiệp thật sự khác biệt", Months: 60, Cards: 2, Images: 100, Views: 50000, StorageMB: 3072,
		Features: []string{"Toàn bộ tính năng Basic", "Link thiệp riêng theo tên hai bạn", "Mở khoá mẫu thiệp Premium"},
		Can:      map[string]bool{"nologo": true, "guestNames": true, "album": true, "music": true, "youtube": true, "links": true, "customSlug": true}},
}

var tierRank = map[string]int{"free": 0, "basic": 1, "premium": 2}

func findPlan(id string) Plan {
	for _, p := range plans {
		if p.ID == id {
			return p
		}
	}
	return plans[0]
}

// ---------- templates ----------

type Template struct {
	ID, Name, Category, Tier string
	Bg, Fg, Accent           string // page background, text, accent
	CoverBg, CoverFg         string
	CoverAccent              string // accent on cover sections; defaults to Accent
	Font, Font2              string // headings, body
	Cover                    string // cover layout: "" (names), arch, photo, polaroid, editorial
}

// placeholder photo shipped with the photo-led templates; the couple swaps in their own
const tplPhoto = "/static/tpl/couple.svg"

// ponytail: templates are theme presets turned into documents by buildDoc; move to DB + an admin editor when designers need to ship them without deploys.
var templates = []Template{
	{ID: "ivory", Name: "Ivory Classic", Category: "wedding", Tier: "free", Bg: "#fbf7f0", Fg: "#3b2f2a", Accent: "#a8834b", CoverBg: "#efe4d3", CoverFg: "#3b2f2a", Font: "Playfair Display"},
	{ID: "mist", Name: "Xanh Sương Tối Giản", Category: "wedding", Tier: "free", Bg: "#f3f7fa", Fg: "#24323f", Accent: "#5b7c99", CoverBg: "#d9e5ee", CoverFg: "#24323f", Font: "Cormorant Garamond"},
	{ID: "crimson", Name: "Hỷ Đỏ Truyền Thống", Category: "wedding", Tier: "basic", Bg: "#fff8ef", Fg: "#5a1a1a", Accent: "#b3202a", CoverBg: "#8e1b22", CoverFg: "#fff1dc", CoverAccent: "#f2c46d", Font: "Playfair Display"},
	{ID: "sage", Name: "Garden Sage", Category: "wedding", Tier: "basic", Bg: "#f3f5ef", Fg: "#2d3a2e", Accent: "#6f8f63", CoverBg: "#dce5d2", CoverFg: "#2d3a2e", Font: "Cormorant Garamond"},
	{ID: "blush", Name: "Blush Script", Category: "wedding", Tier: "premium", Bg: "#fff6f7", Fg: "#4a2a33", Accent: "#c96f84", CoverBg: "#f5dde2", CoverFg: "#4a2a33", Font: "Great Vibes"},
	{ID: "night", Name: "Midnight Gold", Category: "wedding", Tier: "premium", Bg: "#15171f", Fg: "#ece6d6", Accent: "#d4af6a", CoverBg: "#0c0d13", CoverFg: "#ece6d6", Font: "Playfair Display"},
	// photo-led layouts (Basic)
	{ID: "ruby-arch", Name: "Vòm Đỏ Rượu", Category: "wedding", Tier: "basic", Bg: "#fbf4ef", Fg: "#4a1a20", Accent: "#8c1d2a", CoverBg: "#7a1622", CoverFg: "#fbeee4", CoverAccent: "#e9c58a", Font: "Playfair Display", Cover: "arch"},
	{ID: "pearl-arch", Name: "Vòm Ngọc Trai", Category: "wedding", Tier: "basic", Bg: "#faf8f6", Fg: "#3a3335", Accent: "#9c2f3c", CoverBg: "#f1ece8", CoverFg: "#3a3335", Font: "Cormorant Garamond", Cover: "arch"},
	{ID: "olive-arch", Name: "Vòm Ô Liu", Category: "wedding", Tier: "basic", Bg: "#f5f4ee", Fg: "#2f3527", Accent: "#5f6f45", CoverBg: "#46523a", CoverFg: "#f1efe4", CoverAccent: "#e3d3a6", Font: "Lora", Cover: "arch"},
	{ID: "golden-hour", Name: "Hoàng Hôn Vàng", Category: "wedding", Tier: "basic", Bg: "#15130f", Fg: "#efe6d4", Accent: "#d8b16a", CoverBg: "#0e0c0a", CoverFg: "#f6eedf", Font: "Great Vibes", Cover: "photo"},
	{ID: "sea-breeze", Name: "Gió Biển", Category: "wedding", Tier: "basic", Bg: "#f2f6f9", Fg: "#21384a", Accent: "#4f7fa6", CoverBg: "#21384a", CoverFg: "#ffffff", CoverAccent: "#ffffff", Font: "Great Vibes", Cover: "photo"},
	{ID: "rose-film", Name: "Thước Phim Hồng", Category: "wedding", Tier: "basic", Bg: "#fff7f4", Fg: "#4b2a2e", Accent: "#b0546a", CoverBg: "#3b2226", CoverFg: "#fff3ef", CoverAccent: "#f4c6cf", Font: "Pinyon Script", Cover: "photo"},
	{ID: "forest-letter", Name: "Thư Xanh Rêu", Category: "wedding", Tier: "basic", Bg: "#f4f3ec", Fg: "#2c3a2e", Accent: "#3f5e45", CoverBg: "#2f4a35", CoverFg: "#f3efe2", CoverAccent: "#b8443a", Font: "Great Vibes", Cover: "polaroid"},
	{ID: "rose-letter", Name: "Thư Hồng Phấn", Category: "wedding", Tier: "basic", Bg: "#fff7f5", Fg: "#4b2a2e", Accent: "#a33b4a", CoverBg: "#f6e3e0", CoverFg: "#4b2a2e", CoverAccent: "#8c1d2a", Font: "Dancing Script", Cover: "polaroid"},
	{ID: "linen-editorial", Name: "Tạp Chí Vải Lanh", Category: "wedding", Tier: "basic", Bg: "#f6f1ea", Fg: "#3b332c", Accent: "#9a7b5b", CoverBg: "#ece4d8", CoverFg: "#3b332c", Font: "Cormorant Garamond", Cover: "editorial"},
	{ID: "noir-editorial", Name: "Đen Trắng Thanh Lịch", Category: "wedding", Tier: "basic", Bg: "#ffffff", Fg: "#1c1c1c", Accent: "#1c1c1c", CoverBg: "#f2f2f0", CoverFg: "#1c1c1c", CoverAccent: "#8a8a86", Font: "Playfair Display", Cover: "editorial"},
	{ID: "candy", Name: "Candy Birthday", Category: "birthday", Tier: "free", Bg: "#fff2f7", Fg: "#4a2340", Accent: "#e5679b", CoverBg: "#ffd6e6", CoverFg: "#4a2340", Font: "Quicksand"},
}

var categories = []struct{ ID, Name string }{{"wedding", "Thiệp cưới"}, {"birthday", "Thiệp sinh nhật"}}

func findTemplate(id string) (Template, bool) {
	for _, t := range templates {
		if t.ID == id {
			return t, true
		}
	}
	return Template{}, false
}

// ---------- document ----------
// A card is a JSON document rendered by web/static/render.js (shared by editor and public page):
//   {info, theme, settings, share, banks, sections:[{id,name,h,bg,blocks:[{id,type,x,y,w,h,...}]}]}
// The server treats it as opaque except for the few fields in docMeta.

type docMeta struct {
	Info struct {
		Groom, Bride string
	} `json:"info"`
	Share struct {
		Title, Desc, Image string
	} `json:"share"`
}

type M = map[string]any

func buildDoc(t Template) M {
	n := 0
	id := func() string { n++; return fmt.Sprintf("b%d", n) }
	font2 := t.Font2
	if font2 == "" {
		font2 = "Be Vietnam Pro"
	}
	text := func(x, y, w int, s string, size int, extra M) M {
		b := M{"id": id(), "type": "text", "x": x, "y": y, "w": w, "h": 0, "text": s, "size": size,
			"font": font2, "color": t.Fg, "align": "center", "weight": 400, "anim": M{"in": "up", "d": 0}}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	head := func(y int, s string) M {
		return text(20, y, 350, s, 40, M{"font": t.Font, "color": t.Accent, "italic": t.Font != "Great Vibes"})
	}
	box := func(typ string, x, y, w, h int, extra M) M {
		b := M{"id": id(), "type": typ, "x": x, "y": y, "w": w, "h": h, "anim": M{"in": "fade", "d": 200}}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	sec := func(name string, h int, bg string, blocks ...M) M {
		return M{"id": id(), "name": name, "h": h, "bg": M{"color": bg}, "blocks": blocks}
	}
	big := func(y int, s string) M {
		m := M{"font": t.Font, "color": t.CoverFg, "anim": M{"in": "zoom", "d": 300}}
		return text(10, y, 370, s, 58, m)
	}
	ca := t.CoverAccent
	if ca == "" {
		ca = t.Accent
	}
	opening := "envelope"
	if t.Category == "birthday" {
		opening = "none"
	}
	if t.Cover == "photo" {
		opening = "circle"
	}
	photo := func(x, y, w, h int, extra M) M {
		m := M{"src": tplPhoto, "fit": "cover"}
		for k, v := range extra {
			m[k] = v
		}
		return box("image", x, y, w, h, m)
	}
	script := t.Font // the template's display face; photo-led layouts pair it with a serif for caps
	caps := "Playfair Display"
	if t.Font == "Cormorant Garamond" || t.Font == "Lora" {
		caps = t.Font
	}
	cover := sec("Bìa thiệp", 740, t.CoverBg,
		text(20, 110, 350, "SAVE THE DATE", 13, M{"color": ca, "ls": 6, "weight": 600}),
		big(230, "{{groom}}"),
		text(20, 318, 350, "&", 40, M{"font": t.Font, "color": ca, "anim": M{"in": "fade", "d": 500}}),
		big(370, "{{bride}}"),
		box("shape", 155, 480, 80, 1, M{"shape": "rect", "fill": ca}),
		text(20, 500, 350, "{{date}}", 18, M{"color": t.CoverFg, "ls": 4, "anim": M{"in": "up", "d": 600}}),
		text(20, 610, 350, "Trân trọng kính mời\n{{guestName}}", 16, M{"color": t.CoverFg, "lh": 1.8, "anim": M{"in": "up", "d": 800}}))
	switch t.Cover {
	case "arch": // photo in an arch, a vertical script line, details in a side column, big WEDDING caps
		cover = sec("Bìa thiệp", 740, t.CoverBg,
			text(20, 34, 350, "SAVE THE DATE", 14, M{"color": t.CoverFg, "ls": 6, "weight": 600, "anim": M{"in": "fade", "d": 0}}),
			photo(52, 80, 220, 330, M{"arch": true, "anim": M{"in": "zoom", "d": 100, "s": "slow"}}),
			text(-88, 228, 220, "I love you", 30, M{"font": "Great Vibes", "color": ca, "r": -90, "anim": M{"in": "draw", "d": 700, "s": "slow"}}),
			text(282, 150, 100, "THƯ MỜI\nTIỆC CƯỚI", 12, M{"color": ca, "weight": 600, "ls": 2, "lh": 1.5, "anim": M{"in": "left", "d": 400}}),
			text(282, 215, 100, "{{weekday}}\n{{time}}\n{{dateDot}}", 13, M{"color": t.CoverFg, "lh": 1.8, "anim": M{"in": "left", "d": 600}}),
			box("shape", 312, 302, 40, 1, M{"shape": "rect", "fill": ca}),
			text(282, 318, 100, "LỄ THÀNH HÔN", 11, M{"color": ca, "weight": 600, "ls": 1, "anim": M{"in": "left", "d": 800}}),
			text(10, 440, 370, "WEDDING", 58, M{"font": caps, "color": t.CoverFg, "ls": 8, "anim": M{"in": "pop", "d": 300}}),
			text(20, 530, 350, "{{groom}}  ·  {{bride}}", 34, M{"font": "Great Vibes", "color": ca, "anim": M{"in": "up", "d": 900}}),
			text(20, 625, 350, "Trân trọng kính mời\n{{guestName}}", 15, M{"color": t.CoverFg, "lh": 1.8, "anim": M{"in": "up", "d": 1100}}))
	case "photo": // full-bleed photo, dimmed, with a big three-line script title
		cover = sec("Bìa thiệp", 740, t.CoverBg,
			photo(0, 0, 390, 740, M{"anim": M{"in": "blur", "d": 0, "s": "slow"}}),
			box("shape", 0, 0, 390, 740, M{"shape": "rect", "fill": "#000000", "o": 0.28, "z": 2}),
			text(20, 60, 350, "SAVE THE DATE", 13, M{"color": t.CoverFg, "ls": 6, "weight": 600, "z": 3}),
			text(30, 330, 330, "Our", 48, M{"font": script, "color": ca, "align": "left", "z": 3, "anim": M{"in": "pop", "d": 400}}),
			text(30, 385, 330, "Love", 104, M{"font": script, "color": ca, "z": 3, "lh": 1, "anim": M{"in": "pop", "d": 700}}),
			text(30, 495, 330, "Begins", 72, M{"font": script, "color": ca, "align": "right", "z": 3, "lh": 1, "anim": M{"in": "pop", "d": 1000}}),
			text(20, 625, 350, "{{groom}} & {{bride}}", 16, M{"color": t.CoverFg, "ls": 4, "upper": true, "weight": 600, "z": 3, "anim": M{"in": "up", "d": 1300}}),
			text(20, 660, 350, "{{dateDot}}", 15, M{"color": t.CoverFg, "ls": 4, "z": 3, "anim": M{"in": "up", "d": 1450}}))
	case "polaroid": // script headline, a tilted framed photo stamped with a wax seal
		cover = sec("Bìa thiệp", 740, t.CoverBg,
			text(20, 50, 350, "We got married", 48, M{"font": script, "color": t.CoverFg, "anim": M{"in": "pop", "d": 0}}),
			photo(70, 150, 250, 300, M{"anim": M{"in": "card", "d": 400}}),
			box("shape", 165, 418, 60, 60, M{"shape": "circle", "fill": ca, "z": 3, "anim": M{"in": "stamp", "d": 1100}}),
			text(165, 432, 60, "♥", 22, M{"color": "#ffffff", "z": 4, "anim": M{"in": "stamp", "d": 1100}}),
			text(20, 520, 350, "{{groom}} & {{bride}}", 36, M{"font": script, "color": t.CoverFg, "anim": M{"in": "up", "d": 1300}}),
			text(20, 590, 350, "{{weekday}} · {{dateDot}}", 15, M{"color": t.CoverFg, "ls": 3, "anim": M{"in": "up", "d": 1450}}),
			text(20, 650, 350, "Trân trọng kính mời {{guestName}}", 14, M{"color": t.CoverFg, "anim": M{"in": "fade", "d": 1600}}))
	case "editorial": // magazine cover: left-set caps, wide photo, right-set caps
		cover = sec("Bìa thiệp", 740, t.CoverBg,
			text(28, 40, 300, "WELCOME\nTO", 30, M{"font": caps, "color": t.CoverFg, "align": "left", "ls": 6, "lh": 1.25, "anim": M{"in": "left", "d": 0}}),
			text(150, 128, 212, "OUR WEDDING", 22, M{"font": caps, "color": t.CoverFg, "align": "right", "ls": 5, "anim": M{"in": "right", "d": 300}}),
			text(28, 170, 334, "Chúng mình kết hôn rồi", 14, M{"color": ca, "align": "right", "italic": true, "anim": M{"in": "fade", "d": 500}}),
			photo(28, 210, 334, 360, M{"anim": M{"in": "up", "d": 200, "s": "slow"}}),
			text(28, 595, 334, "{{groom}} & {{bride}}", 30, M{"font": caps, "color": t.CoverFg, "align": "left", "italic": true, "anim": M{"in": "draw", "d": 800}}),
			box("shape", 28, 648, 60, 1, M{"shape": "rect", "fill": ca}),
			text(28, 662, 334, "{{weekday}}, {{dateDot}} · {{time}}", 13, M{"color": t.CoverFg, "align": "left", "ls": 2, "anim": M{"in": "fade", "d": 1000}}))
	}

	return M{
		"v": 1,
		"info": M{"groom": "Gia Huy", "bride": "Minh Anh", "groomFull": "Trần Gia Huy", "brideFull": "Nguyễn Minh Anh",
			"groomFather": "Ông Trần Văn A", "groomMother": "Bà Lê Thị B", "brideFather": "Ông Nguyễn Văn C", "brideMother": "Bà Phạm Thị D",
			"date": "2027-03-14T18:00", "venue": "Trung tâm tiệc cưới", "address": "123 Đường ABC, Quận 1, TP. Hồ Chí Minh", "mapUrl": ""},
		"theme":    M{"bg": t.Bg, "text": t.Fg, "accent": t.Accent, "font": t.Font, "font2": font2},
		"settings": M{"view": "scroll", "opening": opening, "falling": "petals", "music": "", "floatWishes": true, "wishBar": true, "heart": true},
		"share":    M{"title": "", "desc": "Trân trọng kính mời bạn đến chung vui cùng chúng tôi.", "image": ""},
		"banks":    []any{},
		"sections": []any{
			cover,
			sec("Thư mời", 560, t.Bg,
				head(70, "Thư mời"),
				text(30, 160, 330, "Trân trọng kính mời {{guestName}}\nđến dự lễ thành hôn của chúng mình", 16, M{"lh": 1.8}),
				text(30, 270, 330, "“Yêu nhau không phải là nhìn nhau, mà là cùng nhau nhìn về một hướng.”", 22, M{"font": t.Font, "italic": true, "lh": 1.5}),
				box("shape", 155, 440, 80, 1, M{"shape": "rect", "fill": t.Accent})),
			sec("Nhà trai · Nhà gái", 500, t.Bg,
				head(60, "Nhà trai · Nhà gái"),
				text(15, 160, 175, "NHÀ TRAI\n{{groomFather}}\n{{groomMother}}", 14, M{"lh": 1.8}),
				text(200, 160, 175, "NHÀ GÁI\n{{brideFather}}\n{{brideMother}}", 14, M{"lh": 1.8}),
				text(15, 300, 175, "Chú rể\n{{groomFull}}", 22, M{"font": t.Font, "color": t.Accent, "lh": 1.4}),
				text(200, 300, 175, "Cô dâu\n{{brideFull}}", 22, M{"font": t.Font, "color": t.Accent, "lh": 1.4})),
			sec("Sự kiện cưới", 660, t.Bg,
				head(60, "Sự kiện cưới"),
				text(20, 150, 350, "{{time}} · {{weekday}}", 18, M{"ls": 2}),
				text(20, 185, 350, "{{dateDot}}", 34, M{"font": t.Font, "color": t.Accent}),
				text(20, 250, 350, "{{venue}}", 24, M{"font": t.Font}),
				text(30, 290, 330, "{{address}}", 14, M{"lh": 1.6}),
				box("map", 20, 370, 350, 240, nil)),
			sec("Lịch cưới", 560, t.Bg,
				head(50, "Lịch cưới"),
				box("calendar", 30, 130, 330, 380, M{"color": t.Fg, "accent": t.Accent})),
			sec("Đếm ngược", 320, t.CoverBg,
				text(20, 60, 350, "Đếm ngược đến ngày vui", 30, M{"font": t.Font, "color": t.CoverFg, "italic": true}),
				box("countdown", 20, 140, 350, 110, M{"color": t.CoverFg, "accent": ca})),
			sec("Album ảnh", 720, t.Bg,
				head(50, "Album of love"),
				box("album", 10, 130, 370, 550, M{"images": []any{}, "cols": 3, "gap": 4})),
			sec("Xác nhận tham dự", 720, t.Bg,
				head(50, "Xác nhận tham dự"),
				text(30, 120, 330, "Sự hiện diện của bạn là niềm vinh hạnh của chúng mình", 15, nil),
				box("rsvp", 25, 180, 340, 500, M{"color": t.Fg, "accent": t.Accent})),
			sec("Hộp mừng cưới", 560, t.Bg,
				head(50, "Hộp mừng cưới"),
				text(30, 120, 330, "Gửi quà mừng tới cô dâu & chú rể", 15, nil),
				box("qr", 45, 170, 300, 360, M{"color": t.Fg})),
			sec("Sổ lời chúc", 640, t.Bg,
				head(50, "Sổ lời chúc"),
				box("wishes", 25, 130, 340, 480, M{"color": t.Fg, "accent": t.Accent})),
			sec("Kết thúc", 460, t.CoverBg,
				text(20, 100, 350, "Thank you", 56, M{"font": t.Font, "color": t.CoverFg, "italic": true}),
				text(30, 210, 330, "Cảm ơn bạn đã là một phần trong hành trình của chúng mình. Hẹn gặp bạn trong ngày vui nhé!", 15, M{"color": t.CoverFg, "lh": 1.7}),
				text(20, 330, 350, "{{groom}} & {{bride}}", 28, M{"font": t.Font, "color": ca})),
		},
	}
}

type Review struct{ Name, Text, Date string }

// ponytail: placeholder reviews; replace with real customer reviews (or a reviews table) before going live.
var reviews = []Review{
	{"Khách hàng A", "Thiệp đẹp, sửa nội dung rất dễ, khách mời khen nhiều.", "01/12/2026"},
	{"Khách hàng B", "Gửi link riêng cho từng khách tiện lắm, biết ngay ai sẽ đến.", "24/11/2026"},
	{"Khách hàng C", "Có nhạc nền và album ảnh, đúng thứ mình cần.", "10/11/2026"},
	{"Khách hàng D", "Mừng cưới QR giúp khách ở xa gửi quà dễ dàng.", "02/11/2026"},
}
