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
	// hand-designed premium: every section has its own layout (decoDoc)
	{ID: "emerald-deco", Name: "Ngọc Lục Bảo Deco", Category: "wedding", Tier: "premium", Bg: "#f7f1e5", Fg: "#1c3a33", Accent: "#a07a36", CoverBg: "#0e2a24", CoverFg: "#efe0bf", CoverAccent: "#c9a45c", Font: "Cormorant Garamond", Cover: "deco"},
	{ID: "son-hy", Name: "Hỷ Sắc Son", Category: "wedding", Tier: "premium", Bg: "#fbf3e4", Fg: "#4a1210", Accent: "#9e1b1b", CoverBg: "#9e1b1b", CoverFg: "#fbf3e4", CoverAccent: "#d9b26a", Font: "Charm", Cover: "son"},
	{ID: "cinema-love", Name: "Rạp Chiếu Tình Yêu", Category: "wedding", Tier: "premium", Bg: "#0b0b0c", Fg: "#f2efe8", Accent: "#e0b354", CoverBg: "#0b0b0c", CoverFg: "#f2efe8", CoverAccent: "#e0b354", Font: "Playfair Display", Cover: "cinema"},
	{ID: "boarding-love", Name: "Chuyến Bay Hạnh Phúc", Category: "wedding", Tier: "premium", Bg: "#eaf2f7", Fg: "#1d3557", Accent: "#e76f51", CoverBg: "#1d3557", CoverFg: "#ffffff", CoverAccent: "#e76f51", Font: "Dancing Script", Cover: "boarding"},
	{ID: "tien-duyen", Name: "Tiên Duyên", Category: "wedding", Tier: "premium", Bg: "#eef1ee", Fg: "#2b3a38", Accent: "#4f8a7a", CoverBg: "#1d2b2a", CoverFg: "#eef1ee", CoverAccent: "#c8ad6e", Font: "Cormorant Garamond", Cover: "xianxia"},
	{ID: "royal-europe", Name: "Hoàng Gia Châu Âu", Category: "wedding", Tier: "premium", Bg: "#faf6ee", Fg: "#1f2a44", Accent: "#a8843e", CoverBg: "#1f2a44", CoverFg: "#faf6ee", CoverAccent: "#c9a45c", Font: "Cormorant Garamond", Cover: "europe"},
	{ID: "trong-dong", Name: "Trống Đồng", Category: "wedding", Tier: "premium", Bg: "#f4ead5", Fg: "#4a3320", Accent: "#9c6b2f", CoverBg: "#5a3d22", CoverFg: "#f4ead5", CoverAccent: "#d6a75a", Font: "Lora", Cover: "dongson"},
	{ID: "sakura-wa", Name: "Sakura Wa", Category: "wedding", Tier: "premium", Bg: "#f7f3ec", Fg: "#232323", Accent: "#c8402f", CoverBg: "#f7f3ec", CoverFg: "#232323", CoverAccent: "#c8402f", Font: "Lora", Cover: "wa"},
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

	d := M{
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
	if design, ok := designs[t.Cover]; ok {
		k := kit{text, box, sec, photo}
		d["sections"] = design.sections(t, k)
		for key, v := range design.settings {
			d["settings"].(M)[key] = v
		}
	}
	return d
}

type Review struct{ Name, Text, Date string }

// ponytail: placeholder reviews; replace with real customer reviews (or a reviews table) before going live.
var reviews = []Review{
	{"Khách hàng A", "Thiệp đẹp, sửa nội dung rất dễ, khách mời khen nhiều.", "01/12/2026"},
	{"Khách hàng B", "Gửi link riêng cho từng khách tiện lắm, biết ngay ai sẽ đến.", "24/11/2026"},
	{"Khách hàng C", "Có nhạc nền và album ảnh, đúng thứ mình cần.", "10/11/2026"},
	{"Khách hàng D", "Mừng cưới QR giúp khách ở xa gửi quà dễ dàng.", "02/11/2026"},
}

// decoSections is the hand-designed Art Deco premium layout: emerald + gold, double gold frames,
// a sunburst behind a monogram ring, arch photos in gold outlines. Coordinates are on the 390px canvas.
func decoSections(t Template, k kit) []any {
	text, box, sec, photo := k.text, k.box, k.sec, k.photo
	E, G, GL, IV, A := t.CoverBg, t.CoverAccent, t.CoverFg, t.Bg, t.Accent // emerald, gold, light gold, ivory, dark gold (on ivory)
	const script, serif = "Pinyon Script", "Cormorant Garamond"
	in := func(kind string, d int) M { return M{"in": kind, "d": d} }
	slow := func(kind string, d int) M { return M{"in": kind, "d": d, "s": "slow"} }
	frame := func(x, y, w, h int, c string, o float64, extra M) M {
		m := M{"shape": "rect", "fill": "transparent", "stroke": c, "strokeW": 1, "o": o, "anim": in("fade", 0)}
		for k, v := range extra {
			m[k] = v
		}
		return box("shape", x, y, w, h, m)
	}
	diamond := func(cx, cy, size int, c string, d int) M {
		return box("shape", cx-size/2, cy-size/2, size, size, M{"shape": "rect", "fill": c, "r": 45, "anim": in("zoom", d)})
	}
	ornament := func(y int, c string, d int) []M { // ——— ◆ ———
		return []M{
			box("shape", 85, y, 95, 1, M{"shape": "rect", "fill": c, "o": 0.7, "anim": in("right", d)}),
			diamond(195, y, 10, c, d+150),
			box("shape", 210, y, 95, 1, M{"shape": "rect", "fill": c, "o": 0.7, "anim": in("left", d)}),
		}
	}
	monogram := func(cy, d int) []M { // sunburst rays behind a gold ring holding an ampersand
		var bs []M
		for i := 0; i < 12; i++ {
			bs = append(bs, box("shape", 70, cy, 250, 1, M{"shape": "rect", "fill": G, "o": 0.4, "r": i * 15, "anim": in("fade", d+i*40)}))
		}
		return append(bs,
			box("shape", 135, cy-60, 120, 120, M{"shape": "circle", "fill": E, "stroke": G, "strokeW": 2, "z": 3, "anim": in("stamp", d+500)}),
			box("shape", 144, cy-51, 102, 102, M{"shape": "circle", "fill": "transparent", "stroke": G, "strokeW": 1, "o": 0.5, "z": 3, "anim": in("stamp", d+600)}),
			text(135, cy-46, 120, "&", 66, M{"font": script, "color": GL, "z": 4, "lh": 1.2, "anim": in("pop", d+900)}),
		)
	}
	join := func(groups ...[]M) []M {
		var all []M
		for _, g := range groups {
			all = append(all, g...)
		}
		return all
	}
	s := func(name string, h int, bg string, groups ...[]M) any { return sec(name, h, bg, join(groups...)...) }
	label := func(y int, s string, c string) M {
		return text(20, y, 350, s, 12, M{"color": c, "ls": 6, "weight": 600, "anim": in("fade", 0)})
	}
	title := func(y int, s string, c string) M {
		return text(20, y, 350, s, 44, M{"font": script, "color": c, "anim": in("draw", 100)})
	}

	return []any{
		s("Bìa thiệp", 780, E,
			[]M{frame(14, 14, 362, 752, G, 1, nil), frame(22, 22, 346, 736, G, 0.45, nil),
				diamond(14, 14, 10, G, 200), diamond(376, 14, 10, G, 200), diamond(14, 766, 10, G, 200), diamond(376, 766, 10, G, 200),
				text(20, 52, 350, "THE WEDDING OF", 11, M{"color": G, "ls": 7, "weight": 600, "anim": in("fade", 0)})},
			monogram(170, 100),
			[]M{box("shape", 71, 262, 248, 318, M{"shape": "rect", "fill": "transparent", "stroke": G, "strokeW": 1, "arch": true, "anim": in("fade", 900)}),
				photo(80, 271, 230, 300, M{"arch": true, "anim": slow("zoom", 1000)}),
				text(15, 598, 360, "{{groom}} & {{bride}}", 38, M{"font": script, "color": GL, "anim": slow("draw", 1500)})},
			ornament(664, G, 1900),
			[]M{text(20, 684, 350, "{{weekday}}  ·  {{dateDot}}  ·  {{time}}", 12, M{"color": GL, "ls": 3, "anim": in("up", 2100)}),
				text(20, 716, 350, "Trân trọng kính mời {{guestName}}", 13, M{"color": G, "italic": true, "font": serif, "anim": in("up", 2300)})}),

		s("Lời ngỏ", 540, IV,
			[]M{frame(20, 20, 350, 500, A, 0.35, nil)}, ornament(64, A, 0),
			[]M{title(90, "Chúng mình kết hôn", A),
				text(40, 180, 310, "“Hai con người, một lời hứa — cùng nhau đi hết những năm tháng còn lại.”", 22, M{"font": serif, "italic": true, "lh": 1.5, "anim": in("fade", 400)}),
				text(40, 320, 310, "Trân trọng kính mời {{guestName}}\nđến chung vui trong ngày trọng đại của chúng mình", 15, M{"lh": 1.8, "anim": in("up", 600)})},
			ornament(450, A, 800)),

		s("Hai gia đình", 470, IV,
			[]M{label(40, "HAI GIA ĐÌNH", A)}, ornament(72, A, 100),
			[]M{text(15, 110, 175, "NHÀ TRAI", 11, M{"color": A, "ls": 4, "weight": 600, "anim": in("right", 200)}),
				text(15, 140, 175, "{{groomFather}}\n{{groomMother}}", 14, M{"lh": 1.8, "anim": in("right", 300)}),
				text(15, 230, 175, "{{groomFull}}", 28, M{"font": script, "color": A, "anim": in("right", 500)}),
				text(15, 285, 175, "CHÚ RỂ", 10, M{"ls": 4, "o": 0.7, "anim": in("fade", 600)}),
				box("shape", 195, 110, 1, 210, M{"shape": "rect", "fill": A, "o": 0.45, "anim": in("fade", 200)}),
				diamond(195, 215, 10, A, 400),
				text(200, 110, 175, "NHÀ GÁI", 11, M{"color": A, "ls": 4, "weight": 600, "anim": in("left", 200)}),
				text(200, 140, 175, "{{brideFather}}\n{{brideMother}}", 14, M{"lh": 1.8, "anim": in("left", 300)}),
				text(200, 230, 175, "{{brideFull}}", 28, M{"font": script, "color": A, "anim": in("left", 500)}),
				text(200, 285, 175, "CÔ DÂU", 10, M{"ls": 4, "o": 0.7, "anim": in("fade", 600)})},
			ornament(380, A, 700)),

		s("Khoảnh khắc", 620, E,
			[]M{frame(14, 14, 362, 592, G, 0.45, nil), title(40, "Our story", GL),
				box("shape", 20, 112, 186, 276, M{"shape": "rect", "fill": "transparent", "stroke": G, "strokeW": 1, "arch": true, "anim": in("fade", 200)}),
				photo(28, 120, 170, 260, M{"arch": true, "anim": slow("up", 300)}),
				box("shape", 202, 252, 166, 236, M{"shape": "rect", "fill": "transparent", "stroke": G, "strokeW": 1, "anim": in("fade", 500)}),
				photo(190, 240, 166, 236, M{"z": 2, "anim": slow("up", 600)}),
				text(30, 520, 330, "Từ những ngày đầu tiên đến mãi về sau", 16, M{"font": serif, "italic": true, "color": GL, "anim": in("fade", 900)})},
			ornament(570, G, 1000)),

		s("Tiệc cưới", 760, IV,
			[]M{label(40, "TIỆC CƯỚI", A)}, ornament(72, A, 100),
			[]M{frame(30, 100, 330, 310, A, 0.9, M{"anim": in("zoom", 100)}), frame(38, 108, 314, 294, A, 0.35, M{"anim": in("zoom", 200)}),
				text(40, 135, 310, "{{weekday}}", 13, M{"ls": 5, "upper": true, "anim": in("fade", 300)}),
				text(40, 160, 310, "{{dateDot}}", 48, M{"font": serif, "color": A, "weight": 600, "anim": in("pop", 400)}),
				box("shape", 165, 232, 60, 1, M{"shape": "rect", "fill": A, "anim": in("fade", 600)}),
				text(40, 246, 310, "{{time}}", 22, M{"font": serif, "anim": in("up", 700)}),
				text(40, 290, 310, "{{venue}}", 24, M{"font": serif, "italic": true, "color": A, "anim": in("up", 800)}),
				text(55, 334, 280, "{{address}}", 13, M{"lh": 1.6, "anim": in("up", 900)}),
				box("map", 30, 440, 330, 280, M{"anim": in("up", 300)})}),

		s("Lịch cưới", 560, IV,
			[]M{title(40, "Save the date", A), box("calendar", 30, 130, 330, 380, M{"color": t.Fg, "accent": A, "anim": in("up", 200)})}),

		s("Đếm ngược", 360, E,
			[]M{frame(14, 14, 362, 332, G, 0.45, nil), title(50, "Đếm ngược", GL)}, ornament(130, G, 200),
			[]M{box("countdown", 20, 165, 350, 110, M{"color": GL, "accent": G, "anim": in("up", 300)})}),

		s("Album ảnh", 740, IV,
			[]M{title(40, "Album of love", A)}, ornament(120, A, 200),
			[]M{box("album", 10, 150, 370, 550, M{"images": []any{}, "cols": 3, "gap": 4})}),

		s("Xác nhận tham dự", 740, IV,
			[]M{label(40, "XÁC NHẬN THAM DỰ", A)}, ornament(72, A, 100),
			[]M{text(30, 100, 330, "Sự hiện diện của bạn là niềm vinh hạnh của chúng mình", 15, M{"font": serif, "italic": true, "anim": in("fade", 200)}),
				box("rsvp", 25, 180, 340, 520, M{"color": t.Fg, "accent": A})}),

		s("Hộp mừng cưới", 580, IV,
			[]M{label(40, "HỘP MỪNG CƯỚI", A)}, ornament(72, A, 100),
			[]M{text(30, 100, 330, "Gửi quà mừng tới cô dâu & chú rể", 15, M{"font": serif, "italic": true}),
				box("qr", 45, 170, 300, 360, M{"color": t.Fg})}),

		s("Sổ lời chúc", 660, IV,
			[]M{title(40, "Lời chúc", A), box("wishes", 25, 130, 340, 490, M{"color": t.Fg, "accent": A})}),

		s("Kết thúc", 600, E,
			[]M{frame(14, 14, 362, 572, G, 1, nil), frame(22, 22, 346, 556, G, 0.45, nil)},
			monogram(150, 0),
			[]M{text(20, 270, 350, "Thank you", 58, M{"font": script, "color": GL, "anim": slow("draw", 900)}),
				text(40, 380, 310, "Cảm ơn bạn đã là một phần trong hành trình của chúng mình. Hẹn gặp bạn trong ngày vui!", 15, M{"font": serif, "italic": true, "color": GL, "lh": 1.7, "anim": in("fade", 1200)})},
			ornament(480, G, 1400),
			[]M{text(20, 505, 350, "{{groom}} & {{bride}}", 30, M{"font": script, "color": G, "anim": in("up", 1600)})}),
	}
}
