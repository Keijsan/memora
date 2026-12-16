package main

import "fmt"

// Hand-designed templates: each Template.Cover that appears here gets its own full set of sections
// instead of buildDoc's shared ones. Coordinates are on the 390px card canvas.

// kit carries buildDoc's block builders so the designs share them.
type kit struct {
	text  func(x, y, w int, s string, size int, extra M) M
	box   func(typ string, x, y, w, h int, extra M) M
	sec   func(name string, h int, bg string, blocks ...M) M
	photo func(x, y, w, h int, extra M) M
}

type design struct {
	sections func(Template, kit) []any
	settings M // overrides of doc.settings
}

var designs = map[string]design{
	"deco":     {decoSections, M{"falling": "fireflies"}},
	"son":      {sonSections, M{"opening": "envelope", "falling": "petals"}},
	"cinema":   {cinemaSections, M{"opening": "curtain", "falling": "none", "vintage": true}},
	"boarding": {boardingSections, M{"opening": "circle", "falling": "none"}},
	"xianxia":  {xianxiaSections, M{"opening": "circle", "falling": "fireflies"}},
	"europe":   {europeSections, M{"opening": "envelope", "falling": "none"}},
	"dongson":  {dongsonSections, M{"opening": "envelope", "falling": "petals"}},
	"wa":       {waSections, M{"opening": "circle", "falling": "petals"}},
}

func in(kind string, d int) M   { return M{"in": kind, "d": d} }
func slow(kind string, d int) M { return M{"in": kind, "d": d, "s": "slow"} }

// with returns a copy of m with extra's keys added.
func with(m, extra M) M {
	out := M{}
	for k, v := range m {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

func (k kit) rect(x, y, w, h int, fill string, extra M) M {
	return k.box("shape", x, y, w, h, with(M{"shape": "rect", "fill": fill, "anim": in("fade", 0)}, extra))
}
func (k kit) circle(x, y, d int, fill string, extra M) M {
	return k.box("shape", x, y, d, d, with(M{"shape": "circle", "fill": fill, "anim": in("fade", 0)}, extra))
}
func (k kit) outline(x, y, w, h int, c string, extra M) M {
	return k.rect(x, y, w, h, "transparent", with(M{"stroke": c, "strokeW": 1}, extra))
}

// section from groups of blocks
func (k kit) s(name string, h int, bg string, groups ...[]M) any {
	var all []M
	for _, g := range groups {
		all = append(all, g...)
	}
	return k.sec(name, h, bg, all...)
}

// the closing sections every invitation needs, styled per design
func (k kit) essentials(t Template, bg, fg, accent string, head func(y int, s string) []M) []any {
	return []any{
		k.s("Lịch cưới", 560, bg, head(40, "Lịch cưới"), []M{k.box("calendar", 30, 130, 330, 380, M{"color": fg, "accent": accent, "anim": in("up", 200)})}),
		k.s("Album ảnh", 740, bg, head(40, "Album ảnh"), []M{k.box("album", 10, 140, 370, 560, M{"images": []any{}, "cols": 3, "gap": 4})}),
		k.s("Xác nhận tham dự", 740, bg, head(40, "Xác nhận tham dự"),
			[]M{k.text(30, 110, 330, "Sự hiện diện của bạn là niềm vinh hạnh của chúng mình", 15, M{"color": fg, "anim": in("fade", 200)}),
				k.box("rsvp", 25, 180, 340, 520, M{"color": fg, "accent": accent})}),
		k.s("Hộp mừng cưới", 580, bg, head(40, "Hộp mừng cưới"),
			[]M{k.text(30, 110, 330, "Gửi quà mừng tới cô dâu & chú rể", 15, M{"color": fg}), k.box("qr", 45, 170, 300, 360, M{"color": fg})}),
		k.s("Sổ lời chúc", 660, bg, head(40, "Sổ lời chúc"), []M{k.box("wishes", 25, 130, 340, 490, M{"color": fg, "accent": accent})}),
	}
}

// ---------- Hỷ Sắc Son: Vietnamese lacquer red & gold ----------

func sonSections(t Template, k kit) []any {
	R, D, G, C, ink := t.CoverBg, "#6d0f12", t.CoverAccent, t.Bg, t.Fg // lacquer red, deep red, gold, cream, ink
	const brush, serif = "Charm", "Lora"
	corners := func(h int, c string) []M { // cloud-like double arcs in each corner
		var bs []M
		for _, p := range [][2]int{{-50, -50}, {320, -50}, {-50, h - 70}, {320, h - 70}} {
			bs = append(bs, k.circle(p[0], p[1], 120, "transparent", M{"stroke": c, "strokeW": 1, "o": 0.7}),
				k.circle(p[0]+14, p[1]+14, 92, "transparent", M{"stroke": c, "strokeW": 1, "o": 0.4}))
		}
		return bs
	}
	banner := func(x int, s string, d int) []M { // a hanging couplet scroll, text read top to bottom
		return []M{
			k.rect(x, 330, 44, 300, D, M{"stroke": G, "strokeW": 1, "anim": in("down", d)}),
			k.text(x+22-150, 462, 300, s, 22, M{"font": brush, "color": G, "r": 90, "anim": in("fade", d+300)}),
		}
	}
	head := func(y int, s string) []M {
		return []M{k.text(20, y, 350, s, 38, M{"font": brush, "color": R, "anim": in("draw", 0)}),
			k.circle(189, y+62, 12, R, M{"anim": in("zoom", 300)})}
	}
	return append([]any{
		k.s("Bìa thiệp", 780, R, corners(780, G),
			[]M{k.outline(16, 16, 358, 748, G, M{"o": 0.6}),
				k.text(20, 52, 350, "LỄ THÀNH HÔN", 13, M{"color": G, "ls": 7, "weight": 600}),
				k.circle(105, 100, 180, G, M{"anim": in("stamp", 300)}),
				k.circle(117, 112, 156, "transparent", M{"stroke": R, "strokeW": 2, "anim": in("stamp", 400)}),
				k.text(105, 128, 180, "囍", 96, M{"color": R, "lh": 1.2, "anim": in("stamp", 500)})},
			banner(28, "Trăm năm hạnh phúc", 700), banner(318, "Sắt son trọn đời", 700),
			[]M{k.text(85, 340, 220, "{{groom}}", 44, M{"font": brush, "color": C, "anim": in("pop", 900)}),
				k.text(85, 400, 220, "&", 30, M{"font": brush, "color": G, "anim": in("zoom", 1200)}),
				k.text(85, 440, 220, "{{bride}}", 44, M{"font": brush, "color": C, "anim": in("pop", 1300)}),
				k.rect(165, 530, 60, 1, G, M{"anim": in("zoom", 1500)}),
				k.text(85, 548, 220, "{{weekday}}\n{{dateDot}} · {{time}}", 15, M{"color": C, "lh": 1.7, "ls": 1, "anim": in("up", 1600)}),
				k.text(30, 680, 330, "Trân trọng kính mời\n{{guestName}}", 15, M{"font": serif, "italic": true, "color": G, "lh": 1.7, "anim": in("up", 1800)})}),

		k.s("Cổng trăng", 660, C,
			[]M{k.circle(40, 70, 310, "transparent", M{"stroke": R, "strokeW": 2, "o": 0.8}),
				k.circle(52, 82, 286, "transparent", M{"stroke": G, "strokeW": 1}),
				k.photo(60, 90, 270, 270, M{"radius": 135, "anim": slow("zoom", 200)}),
				k.text(20, 420, 350, "Duyên định ba sinh", 38, M{"font": brush, "color": R, "anim": in("draw", 500)}),
				k.text(40, 490, 310, "Gặp nhau là duyên, ở bên nhau là phận. Chúng mình xin được cùng nhau viết tiếp chữ “hạnh phúc” trước sự chứng giám của hai họ.", 15, M{"font": serif, "italic": true, "color": ink, "lh": 1.7, "anim": in("fade", 700)})}),

		k.s("Hai họ", 520, C, head(40, "Hai họ"),
			[]M{k.rect(20, 140, 168, 270, R, M{"radius": 10, "anim": in("right", 100)}),
				k.outline(28, 148, 152, 254, G, M{"radius": 6, "anim": in("right", 150)}),
				k.text(28, 175, 152, "NHÀ TRAI", 12, M{"color": G, "ls": 4, "weight": 600}),
				k.text(28, 210, 152, "{{groomFather}}\n{{groomMother}}", 13, M{"color": C, "lh": 1.8}),
				k.rect(84, 285, 40, 1, G, nil),
				k.text(28, 300, 152, "Chú rể", 13, M{"color": G}),
				k.text(28, 325, 152, "{{groomFull}}", 24, M{"font": brush, "color": C, "lh": 1.3}),
				k.rect(202, 140, 168, 270, R, M{"radius": 10, "anim": in("left", 100)}),
				k.outline(210, 148, 152, 254, G, M{"radius": 6, "anim": in("left", 150)}),
				k.text(210, 175, 152, "NHÀ GÁI", 12, M{"color": G, "ls": 4, "weight": 600}),
				k.text(210, 210, 152, "{{brideFather}}\n{{brideMother}}", 13, M{"color": C, "lh": 1.8}),
				k.rect(266, 285, 40, 1, G, nil),
				k.text(210, 300, 152, "Cô dâu", 13, M{"color": G}),
				k.text(210, 325, 152, "{{brideFull}}", 24, M{"font": brush, "color": C, "lh": 1.3})}),

		k.s("Nghi lễ", 700, R, corners(700, G), func() []M {
			bs := []M{k.text(20, 40, 350, "Các nghi lễ", 38, M{"font": brush, "color": G, "anim": in("draw", 0)}),
				k.rect(88, 140, 1, 470, G, M{"o": 0.7, "anim": in("down", 100)})}
			steps := [][3]string{
				{"Lễ Ăn Hỏi", "08:00 · Tư gia nhà gái", "Nhà trai mang sính lễ sang hỏi cưới"},
				{"Lễ Vu Quy", "09:30 · Tư gia nhà gái", "Cô dâu bái biệt gia tiên"},
				{"Lễ Thành Hôn", "11:00 · Tư gia nhà trai", "Đón dâu về nhà chồng"},
				{"Tiệc Cưới", "{{time}} · {{venue}}", "{{weekday}}, {{dateDot}}"},
			}
			for i, st := range steps {
				y, d := 140+i*120, 300+i*250
				bs = append(bs, k.circle(78, y, 21, G, M{"anim": in("stamp", d)}),
					k.circle(84, y+6, 9, R, M{"z": 3, "anim": in("stamp", d)}),
					k.text(120, y-6, 250, st[0], 28, M{"font": brush, "color": C, "align": "left", "anim": in("left", d+100)}),
					k.text(120, y+36, 250, st[1], 13, M{"color": G, "align": "left", "weight": 600, "anim": in("left", d+200)}),
					k.text(120, y+58, 250, st[2], 13, M{"color": C, "align": "left", "o": 0.85, "anim": in("left", d+300)}))
			}
			return bs
		}()),

		k.s("Địa điểm", 640, C, head(40, "Địa điểm"),
			[]M{k.text(20, 130, 350, "{{venue}}", 24, M{"font": serif, "color": R, "anim": in("up", 100)}),
				k.text(40, 170, 310, "{{address}}", 14, M{"color": ink, "lh": 1.6, "anim": in("up", 200)}),
				k.box("map", 25, 250, 340, 340, M{"anim": in("up", 300)})}),

		k.s("Đếm ngược", 340, R, corners(340, G),
			[]M{k.text(20, 50, 350, "Ngày vui đang tới", 36, M{"font": brush, "color": G}),
				k.box("countdown", 20, 150, 350, 110, M{"color": C, "accent": G, "anim": in("up", 200)})}),
	}, append(k.essentials(t, C, ink, R, head),
		k.s("Kết thúc", 560, R, corners(560, G),
			[]M{k.circle(140, 70, 110, G, M{"anim": in("stamp", 0)}),
				k.text(140, 82, 110, "囍", 58, M{"color": R, "lh": 1.2, "anim": in("stamp", 100)}),
				k.text(20, 230, 350, "Đa tạ", 56, M{"font": brush, "color": G, "anim": in("draw", 500)}),
				k.text(40, 330, 310, "Sự hiện diện của quý vị là niềm vinh hạnh cho gia đình chúng tôi.", 15, M{"font": serif, "italic": true, "color": C, "lh": 1.7, "anim": in("fade", 900)}),
				k.text(20, 440, 350, "{{groom}} & {{bride}}", 32, M{"font": brush, "color": G, "anim": in("up", 1100)})}))...)
}

// ---------- Rạp Chiếu Tình Yêu: a film premiere ----------

func cinemaSections(t Template, k kit) []any {
	B, W, G, Rd := t.CoverBg, t.CoverFg, t.CoverAccent, "#c8352f" // black, film white, marquee gold, carpet red
	const caps, serif = "Montserrat", "Playfair Display"
	sprockets := func(y int) []M { // a row of film perforations
		var bs []M
		for x := 8; x < 390; x += 28 {
			bs = append(bs, k.rect(x, y, 14, 10, B, M{"radius": 2, "z": 2}))
		}
		return bs
	}
	head := func(y int, s string) []M {
		return []M{k.text(20, y, 350, s, 13, M{"font": caps, "color": G, "ls": 6, "weight": 600, "upper": true, "anim": in("fade", 0)}),
			k.rect(165, y+32, 60, 2, Rd, M{"anim": in("zoom", 200)})}
	}
	return append([]any{
		k.s("Poster", 800, B,
			[]M{k.photo(0, 0, 390, 600, M{"anim": slow("blur", 0)}),
				// shape fill is a CSS background, so a gradient works: fades the photo into the black credits
				k.rect(0, 280, 390, 322, "linear-gradient(rgba(11,11,12,0), #0b0b0c)", M{"z": 2}),
				k.rect(0, 0, 390, 90, "linear-gradient(rgba(11,11,12,.7), rgba(11,11,12,0))", M{"z": 2}),
				k.text(20, 28, 350, "MỘT CÂU CHUYỆN TÌNH YÊU CÓ THẬT", 10, M{"font": caps, "color": W, "ls": 4, "z": 3}),
				k.text(20, 410, 350, "Forever", 64, M{"font": serif, "italic": true, "color": W, "z": 3, "lh": 1, "anim": in("pop", 400)}),
				k.text(20, 480, 350, "STARTS NOW", 22, M{"font": caps, "color": G, "ls": 10, "weight": 600, "z": 3, "anim": in("draw", 900)}),
				k.text(20, 625, 350, "STARRING", 10, M{"font": caps, "color": G, "ls": 6}),
				k.text(20, 645, 350, "{{groom}}   ·   {{bride}}", 20, M{"font": caps, "color": W, "ls": 3, "weight": 600, "upper": true, "anim": in("up", 1200)}),
				k.text(20, 690, 350, "KHỞI CHIẾU {{dateDot}}", 14, M{"font": caps, "color": G, "ls": 4, "weight": 600, "anim": in("up", 1400)}),
				k.text(30, 728, 330, "ĐẠO DIỄN DUYÊN SỐ · KỊCH BẢN THANH XUÂN · ÂM NHẠC TIẾNG CƯỜI · SẢN XUẤT HAI GIA ĐÌNH", 8, M{"font": caps, "color": W, "o": 0.55, "ls": 1, "lh": 1.6}),
				k.outline(150, 765, 90, 20, W, M{"o": 0.5}),
				k.text(150, 768, 90, "MỌI LỨA TUỔI", 8, M{"font": caps, "color": W, "o": 0.7, "ls": 1})}),

		k.s("Diễn viên chính", 620, B, head(40, "Diễn viên chính"),
			[]M{k.photo(25, 110, 160, 210, M{"anim": in("right", 200)}),
				k.outline(25, 110, 160, 210, G, M{"z": 2}),
				k.text(25, 335, 160, "VAI CHÚ RỂ", 10, M{"font": caps, "color": G, "ls": 3}),
				k.text(25, 355, 160, "{{groomFull}}", 22, M{"font": serif, "italic": true, "color": W, "lh": 1.2}),
				k.photo(205, 150, 160, 210, M{"anim": in("left", 400)}),
				k.outline(205, 150, 160, 210, G, M{"z": 2}),
				k.text(205, 375, 160, "VAI CÔ DÂU", 10, M{"font": caps, "color": G, "ls": 3}),
				k.text(205, 395, 160, "{{brideFull}}", 22, M{"font": serif, "italic": true, "color": W, "lh": 1.2}),
				k.text(20, 480, 350, "SẢN XUẤT BỞI", 10, M{"font": caps, "color": G, "ls": 5}),
				k.text(15, 505, 175, "{{groomFather}}\n{{groomMother}}", 12, M{"color": W, "lh": 1.8, "o": 0.85}),
				k.text(200, 505, 175, "{{brideFather}}\n{{brideMother}}", 12, M{"color": W, "lh": 1.8, "o": 0.85})}),

		k.s("Thước phim", 520, B, head(40, "Những thước phim"),
			[]M{k.rect(0, 110, 390, 230, "#1c1b1a", M{"anim": in("right", 100)})}, sprockets(120), sprockets(320),
			[]M{k.photo(12, 142, 116, 168, M{"anim": in("fade", 300)}),
				k.photo(137, 142, 116, 168, M{"anim": in("fade", 500)}),
				k.photo(262, 142, 116, 168, M{"anim": in("fade", 700)}),
				k.text(30, 380, 330, "Mỗi khoảnh khắc bên nhau là một cảnh phim chúng mình muốn xem lại mãi.", 16, M{"font": serif, "italic": true, "color": W, "lh": 1.6, "anim": in("fade", 900)})}),

		k.s("Vé mời", 760, B, head(40, "Suất chiếu đặc biệt"),
			[]M{k.rect(25, 110, 340, 270, W, M{"radius": 14, "anim": in("zoom", 100)}),
				k.circle(250, 98, 24, B, M{"z": 2, "anim": in("zoom", 100)}), k.circle(250, 368, 24, B, M{"z": 2, "anim": in("zoom", 100)})},
			func() []M { // perforation between ticket and stub
				var bs []M
				for y := 132; y < 360; y += 14 {
					bs = append(bs, k.rect(261, y, 2, 7, B, M{"o": 0.35, "z": 2}))
				}
				return bs
			}(),
			[]M{k.text(40, 130, 205, "VÉ MỜI · ADMIT ONE", 10, M{"font": caps, "color": Rd, "ls": 2, "weight": 600, "align": "left", "z": 3}),
				k.text(40, 152, 205, "{{groom}} & {{bride}}", 20, M{"font": serif, "italic": true, "color": B, "align": "left", "z": 3, "lh": 1.2}),
				k.text(40, 200, 100, "NGÀY", 9, M{"font": caps, "color": Rd, "ls": 2, "align": "left", "z": 3}),
				k.text(40, 214, 110, "{{dateDot}}", 15, M{"font": caps, "color": B, "weight": 600, "align": "left", "z": 3}),
				k.text(155, 200, 90, "GIỜ", 9, M{"font": caps, "color": Rd, "ls": 2, "align": "left", "z": 3}),
				k.text(155, 214, 90, "{{time}}", 15, M{"font": caps, "color": B, "weight": 600, "align": "left", "z": 3}),
				k.text(40, 255, 205, "RẠP", 9, M{"font": caps, "color": Rd, "ls": 2, "align": "left", "z": 3}),
				k.text(40, 269, 205, "{{venue}}", 15, M{"font": caps, "color": B, "weight": 600, "align": "left", "lh": 1.3, "z": 3}),
				k.text(40, 340, 205, "GHẾ VIP · HÀNG TRÁI TIM", 9, M{"font": caps, "color": B, "o": 0.6, "align": "left", "ls": 1, "z": 3}),
				k.text(190, 232, 230, "{{guestName}}", 14, M{"font": caps, "color": B, "weight": 600, "r": 90, "z": 3}),
				k.text(30, 400, 330, "{{address}}", 13, M{"color": W, "lh": 1.6, "o": 0.85}),
				k.box("map", 25, 460, 340, 260, M{"anim": in("up", 200)})}),

		k.s("Sắp công chiếu", 340, Rd,
			[]M{k.text(20, 50, 350, "SẮP CÔNG CHIẾU", 13, M{"font": caps, "color": W, "ls": 6, "weight": 600}),
				k.text(20, 80, 350, "Coming soon", 40, M{"font": serif, "italic": true, "color": W, "anim": in("pop", 100)}),
				k.box("countdown", 20, 160, 350, 110, M{"color": W, "accent": G, "anim": in("up", 300)})}),
	}, append(k.essentials(t, B, W, G, head),
		k.s("The End", 640, B, func() []M {
			bs := []M{k.text(20, 60, 350, "The End", 60, M{"font": serif, "italic": true, "color": W, "anim": slow("fade", 0)}),
				k.text(20, 150, 350, "…và họ sống hạnh phúc mãi mãi về sau", 15, M{"font": serif, "italic": true, "color": G, "anim": in("fade", 600)})}
			credits := [][2]string{{"Chú rể", "{{groomFull}}"}, {"Cô dâu", "{{brideFull}}"}, {"Khách mời danh dự", "{{guestName}}"}, {"Địa điểm quay", "{{venue}}"}, {"Ngày công chiếu", "{{dateDot}}"}}
			for i, c := range credits {
				y := 240 + i*62
				bs = append(bs, k.text(20, y, 350, c[0], 9, M{"font": caps, "color": G, "ls": 4, "upper": true, "anim": in("up", 900+i*200)}),
					k.text(20, y+18, 350, c[1], 16, M{"font": caps, "color": W, "ls": 2, "anim": in("up", 950+i*200)}))
			}
			return bs
		}()))...)
}

// ---------- Chuyến Bay Hạnh Phúc: a boarding pass ----------

func boardingSections(t Template, k kit) []any {
	N, S, Co, W, ink := t.CoverBg, t.Bg, t.CoverAccent, "#ffffff", t.Fg // navy, sky, coral, white
	const caps, script = "Montserrat", "Dancing Script"
	dashes := func(x, y, n int, c string, vertical bool) []M {
		var bs []M
		for i := 0; i < n; i++ {
			if vertical {
				bs = append(bs, k.rect(x, y+i*14, 2, 7, c, M{"o": 0.5}))
			} else {
				bs = append(bs, k.rect(x+i*14, y, 7, 2, c, M{"o": 0.5}))
			}
		}
		return bs
	}
	barcode := func(x, y, w, h int) []M { // a fixed pseudo-barcode
		var bs []M
		widths := []int{2, 1, 3, 1, 1, 2, 4, 1, 2, 1, 3, 2, 1, 1, 3, 1, 2, 2, 1, 4, 1, 1, 2, 3, 1, 2, 1, 1, 3, 1, 2, 4, 1, 2, 1, 3}
		for i, cx := 0, x; cx < x+w; i++ {
			bw := widths[i%len(widths)]
			if i%2 == 0 {
				bs = append(bs, k.rect(cx, y, bw, h, ink, M{"z": 3, "anim": in("fade", 1400)}))
			}
			cx += bw + 1
		}
		return bs
	}
	field := func(x, y, w int, label, value string, size int) []M {
		return []M{k.text(x, y, w, label, 9, M{"font": caps, "color": Co, "ls": 2, "weight": 600, "align": "left", "z": 3}),
			k.text(x, y+16, w, value, size, M{"font": caps, "color": ink, "weight": 600, "align": "left", "z": 3})}
	}
	head := func(y int, s string) []M {
		return []M{k.text(20, y, 350, s, 40, M{"font": script, "color": N, "anim": in("draw", 0)}),
			k.text(20, y+56, 350, "✈", 18, M{"color": Co, "anim": in("right", 300)})}
	}
	stamp := func(x, y int, s string, d int) []M { // round passport stamp
		return []M{k.circle(x, y, 96, "transparent", M{"stroke": Co, "strokeW": 2, "r": -14, "z": 4, "anim": in("stamp", d)}),
			k.circle(x+7, y+7, 82, "transparent", M{"stroke": Co, "strokeW": 1, "z": 4, "anim": in("stamp", d)}),
			k.text(x, y+30, 96, s, 11, M{"font": caps, "color": Co, "weight": 600, "ls": 1, "r": -14, "lh": 1.4, "z": 4, "anim": in("stamp", d)})}
	}
	return append([]any{
		k.s("Thẻ lên máy bay", 780, N,
			[]M{k.text(20, 40, 350, "BOARDING PASS", 13, M{"font": caps, "color": W, "ls": 8, "weight": 600}),
				k.text(20, 64, 350, "Chuyến bay một chiều tới hạnh phúc", 13, M{"color": W, "o": 0.75, "italic": true}),
				k.rect(25, 110, 340, 600, W, M{"radius": 18, "anim": in("up", 100)}),
				k.rect(25, 110, 340, 64, Co, M{"radius": 18, "z": 2, "anim": in("up", 100)}),
				k.rect(25, 150, 340, 24, Co, M{"z": 2, "anim": in("up", 100)}),
				k.text(25, 130, 340, "HÃNG BAY TÌNH YÊU  ·  CHUYẾN ♥ 1403", 11, M{"font": caps, "color": W, "ls": 2, "weight": 600, "z": 3}),
				k.text(45, 200, 120, "TỪ", 9, M{"font": caps, "color": Co, "ls": 2, "weight": 600, "align": "left", "z": 3}),
				k.text(45, 214, 140, "ANH", 48, M{"font": caps, "color": ink, "weight": 600, "align": "left", "z": 3, "anim": in("right", 400)}),
				k.text(45, 276, 140, "{{groom}}", 13, M{"color": ink, "align": "left", "z": 3}),
				k.text(165, 228, 60, "✈", 30, M{"color": Co, "z": 3, "anim": in("right", 700)}),
				k.text(225, 200, 120, "ĐẾN", 9, M{"font": caps, "color": Co, "ls": 2, "weight": 600, "align": "right", "z": 3}),
				k.text(205, 214, 140, "EM", 48, M{"font": caps, "color": ink, "weight": 600, "align": "right", "z": 3, "anim": in("left", 400)}),
				k.text(205, 276, 140, "{{bride}}", 13, M{"color": ink, "align": "right", "z": 3})},
			field(45, 320, 150, "NGÀY BAY", "{{dateDot}}", 16), field(205, 320, 140, "GIỜ CẤT CÁNH", "{{time}}", 16),
			field(45, 375, 150, "CỔNG", "♥ 14", 16), field(205, 375, 140, "GHẾ", "2A · 2B", 16),
			field(45, 430, 300, "HÀNH KHÁCH", "{{guestName}}", 16),
			[]M{k.circle(13, 488, 24, N, M{"z": 3}), k.circle(353, 488, 24, N, M{"z": 3})}, dashes(48, 499, 22, ink, false),
			barcode(60, 530, 270, 70),
			[]M{k.text(25, 612, 340, "{{dateDot}} · HẠNG THƯƠNG GIA TRỌN ĐỜI", 9, M{"font": caps, "color": ink, "ls": 2, "z": 3, "o": 0.7}),
				k.text(25, 650, 340, "{{weekday}} · {{venue}}", 13, M{"color": ink, "z": 3}),
				k.text(20, 728, 350, "Vui lòng có mặt trước giờ cất cánh 30 phút", 12, M{"color": W, "o": 0.75, "italic": true})}),

		k.s("Hộ chiếu", 640, S, head(40, "Hành khách"),
			[]M{k.rect(20, 140, 168, 330, W, M{"radius": 12, "anim": in("right", 100)}),
				k.photo(34, 154, 140, 170, M{"radius": 6, "anim": in("fade", 300)}),
				k.text(34, 336, 140, "HỘ CHIẾU · CHÚ RỂ", 8, M{"font": caps, "color": Co, "ls": 1, "weight": 600, "align": "left"}),
				k.text(34, 352, 140, "{{groomFull}}", 15, M{"font": caps, "color": ink, "weight": 600, "align": "left", "lh": 1.3}),
				k.text(34, 400, 140, "{{groomFather}}\n{{groomMother}}", 10, M{"color": ink, "o": 0.75, "align": "left", "lh": 1.6}),
				k.rect(202, 140, 168, 330, W, M{"radius": 12, "anim": in("left", 100)}),
				k.photo(216, 154, 140, 170, M{"radius": 6, "anim": in("fade", 300)}),
				k.text(216, 336, 140, "HỘ CHIẾU · CÔ DÂU", 8, M{"font": caps, "color": Co, "ls": 1, "weight": 600, "align": "left"}),
				k.text(216, 352, 140, "{{brideFull}}", 15, M{"font": caps, "color": ink, "weight": 600, "align": "left", "lh": 1.3}),
				k.text(216, 400, 140, "{{brideFather}}\n{{brideMother}}", 10, M{"color": ink, "o": 0.75, "align": "left", "lh": 1.6})},
			stamp(120, 470, "ĐÃ DUYỆT\nTRỌN ĐỜI", 900),
			[]M{k.text(30, 590, 330, "Hai tấm hộ chiếu, một điểm đến", 15, M{"italic": true, "color": ink})}),

		k.s("Hành trình", 760, S, head(40, "Hành trình"), dashes(194, 140, 40, N, true), func() []M {
			bs := []M{}
			stops := [][2]string{{"Lần đầu gặp gỡ", "Một ngày bình thường trở nên đặc biệt"}, {"Lời tỏ tình", "Câu nói run run mà chân thành nhất"},
				{"Lời cầu hôn", "“Em đồng ý!”"}, {"Ngày cưới", "{{weekday}} · {{dateDot}}"}}
			for i, st := range stops {
				y, d, left := 150+i*140, 200+i*300, i%2 == 0
				x, align, from := 30, "right", "right"
				if !left {
					x, align, from = 215, "left", "left"
				}
				bs = append(bs, k.circle(182, y+10, 26, Co, M{"z": 2, "anim": in("stamp", d)}),
					k.text(182, y+13, 26, "✈", 13, M{"color": W, "z": 3, "r": 90, "anim": in("stamp", d)}),
					k.text(x, y, 145, st[0], 24, M{"font": script, "color": N, "align": align, "anim": in(from, d+100)}),
					k.text(x, y+40, 145, st[1], 12, M{"color": ink, "align": align, "lh": 1.5, "o": 0.85, "anim": in(from, d+200)}))
			}
			return bs
		}()),

		k.s("Điểm đến", 700, N,
			[]M{k.text(20, 40, 350, "Điểm đến", 40, M{"font": script, "color": W, "anim": in("draw", 0)}),
				k.text(20, 110, 350, "{{venue}}", 22, M{"font": caps, "color": W, "weight": 600, "anim": in("up", 200)}),
				k.text(40, 150, 310, "{{address}}", 13, M{"color": W, "o": 0.8, "lh": 1.6, "anim": in("up", 300)}),
				k.box("map", 25, 230, 340, 300, M{"anim": in("up", 400)}),
				k.text(20, 565, 350, "GIỜ CẤT CÁNH", 10, M{"font": caps, "color": Co, "ls": 4, "weight": 600}),
				k.box("countdown", 20, 585, 350, 100, M{"color": W, "accent": Co})}),
	}, append(k.essentials(t, S, ink, Co, head),
		k.s("Hạ cánh", 520, N,
			[]M{k.text(20, 80, 350, "✈", 40, M{"color": Co, "anim": in("right", 0)}),
				k.text(20, 150, 350, "Cảm ơn bạn đã đồng hành", 38, M{"font": script, "color": W, "anim": in("draw", 300)}),
				k.text(40, 270, 310, "Chúc bạn một chuyến bay nhiều niềm vui — hẹn gặp ở điểm đến!", 15, M{"color": W, "o": 0.85, "lh": 1.7, "anim": in("fade", 800)}),
				k.text(20, 380, 350, "{{groom}} & {{bride}}", 30, M{"font": script, "color": Co, "anim": in("up", 1000)})}))...)
}

// ---------- Tiên Duyên: xianxia, ink mountains in mist under a full moon ----------

func xianxiaSections(t Template, k kit) []any {
	N, Mi, J, G, ink := t.CoverBg, t.Bg, t.Accent, t.CoverAccent, t.Fg // night ink, mist, jade, gold
	const serif = "Cormorant Garamond"
	// a peak is a square turned 45°; whatever sits below the ridge line is covered by the next layer or a mist band
	peak := func(cx, ridge, size int, c string, o float64, d int) M {
		return k.rect(cx-size/2, ridge, size, size, c, M{"r": 45, "o": o, "anim": in("up", d)})
	}
	cloud := func(x, y int, c string, o float64, d int) []M {
		return []M{k.circle(x, y+12, 40, c, M{"o": o, "anim": in("left", d)}), k.circle(x+24, y, 54, c, M{"o": o, "anim": in("left", d)}),
			k.circle(x+62, y+10, 44, c, M{"o": o, "anim": in("left", d)}), k.rect(x+14, y+34, 84, 20, c, M{"radius": 10, "o": o, "anim": in("left", d)})}
	}
	scroll := func(y, h int, d int) []M { // an unrolled hanging scroll: paper between two dark rods
		return []M{k.rect(48, y+10, 294, h-20, "#f6f1e4", M{"anim": in("zoom", d)}),
			k.outline(58, y+20, 274, h-40, G, M{"o": 0.7, "anim": in("zoom", d)}),
			k.rect(36, y, 318, 12, "#3b2a1c", M{"radius": 6, "anim": in("down", d)}),
			k.rect(36, y+h-12, 318, 12, "#3b2a1c", M{"radius": 6, "anim": in("up", d)})}
	}
	head := func(y int, s string) []M {
		return []M{k.text(20, y, 350, s, 38, M{"font": serif, "italic": true, "color": J, "anim": in("draw", 0)}),
			k.text(20, y+52, 350, "· 緣 ·", 14, M{"color": G, "ls": 4, "anim": in("fade", 300)})}
	}
	mountains := func(base int) []M {
		// opaque layers, darker toward the viewer, so overlaps read as ridges rather than seams
		return []M{peak(70, base-190, 240, "#3e5c57", 1, 100), peak(300, base-230, 280, "#3e5c57", 1, 150),
			peak(180, base-140, 200, "#304a46", 1, 300), peak(360, base-110, 170, "#304a46", 1, 350), peak(10, base-90, 160, "#25393a", 1, 450),
			k.rect(0, base, 390, 400, N, M{"z": 2})}
	}
	return append([]any{
		k.s("Bìa thiệp", 800, N,
			[]M{k.circle(205, 80, 170, "#efe7cf", M{"o": 0.2, "anim": slow("fade", 0)}),
				k.circle(215, 90, 150, "#efe7cf", M{"o": 0.95, "anim": slow("fade", 0)}),
				k.photo(221, 96, 138, 138, M{"radius": 69, "o": 0.9, "anim": slow("fade", 300)})}, // the couple seen inside the moon
			cloud(30, 110, Mi, 0.22, 600), cloud(150, 250, Mi, 0.16, 800),
			mountains(470),
			[]M{k.rect(0, 380, 390, 130, "linear-gradient(rgba(238,241,238,0), rgba(238,241,238,.22) 60%, rgba(29,43,42,0))", M{"z": 3, "anim": slow("fade", 900)}),
				k.text(20, 40, 350, "TIÊN DUYÊN", 12, M{"color": G, "ls": 9, "weight": 600, "z": 3}),
				k.text(28, 210, 40, "一\n見\n鍾\n情", 22, M{"color": G, "lh": 1.25, "z": 3, "anim": slow("down", 400)}),
				k.text(20, 510, 350, "{{groom}}", 46, M{"font": serif, "italic": true, "color": Mi, "z": 3, "anim": in("pop", 1000)}),
				k.text(20, 568, 350, "— & —", 18, M{"color": G, "z": 3, "ls": 4, "anim": in("fade", 1300)}),
				k.text(20, 598, 350, "{{bride}}", 46, M{"font": serif, "italic": true, "color": Mi, "z": 3, "anim": in("pop", 1400)}),
				k.text(30, 680, 330, "Nhất kiến chung tình · Tam sinh hữu hạnh", 14, M{"font": serif, "italic": true, "color": G, "z": 3, "anim": in("fade", 1700)}),
				k.text(20, 720, 350, "{{weekday}} · {{dateDot}} · {{time}}", 12, M{"color": Mi, "ls": 3, "z": 3, "o": 0.85, "anim": in("up", 1900)})}),

		k.s("Thiên định", 640, Mi, head(40, "Thiên định"), scroll(140, 330, 200),
			[]M{k.text(70, 190, 250, "“Ngàn năm tu luyện, chỉ mong một lần gặp được người.\nTừ nay núi cao sông dài, nguyện cùng nhau đi hết.”", 19, M{"font": serif, "italic": true, "color": ink, "lh": 1.6, "z": 3, "anim": in("fade", 600)}),
				k.text(70, 390, 250, "Trân trọng kính mời {{guestName}}", 14, M{"color": J, "z": 3, "anim": in("up", 800)})},
			cloud(10, 520, J, 0.12, 400), cloud(270, 540, J, 0.12, 500)),

		k.s("Hai môn phái", 560, N,
			[]M{k.text(20, 40, 350, "Hai môn phái", 38, M{"font": serif, "italic": true, "color": G, "anim": in("draw", 0)})},
			func() []M { // two jade tablets
				var bs []M
				for i, side := range [][5]string{{"NHÀ TRAI", "{{groomFather}}\n{{groomMother}}", "{{groomFull}}", "right", "Chú rể"}, {"NHÀ GÁI", "{{brideFather}}\n{{brideMother}}", "{{brideFull}}", "left", "Cô dâu"}} {
					x := 25 + i*180
					bs = append(bs, k.rect(x, 120, 160, 330, J, M{"radius": 80, "o": 0.9, "anim": in(side[3], 200)}),
						k.rect(x+8, 128, 144, 314, "transparent", M{"radius": 72, "stroke": G, "strokeW": 1, "anim": in(side[3], 250)}),
						k.text(x, 175, 160, side[0], 12, M{"color": G, "ls": 4, "weight": 600}),
						k.text(x+10, 210, 140, side[1], 13, M{"color": Mi, "lh": 1.8}),
						k.rect(x+60, 280, 40, 1, G, nil),
						k.text(x, 295, 160, side[4], 12, M{"color": G}),
						k.text(x+8, 318, 144, side[2], 24, M{"font": serif, "italic": true, "color": Mi, "lh": 1.2}))
				}
				return bs
			}(),
			cloud(150, 470, Mi, 0.12, 600)),

		k.s("Tiên yến", 760, Mi, head(40, "Tiên yến"),
			[]M{k.circle(95, 130, 200, "transparent", M{"stroke": J, "strokeW": 1, "anim": in("zoom", 100)}),
				k.circle(105, 140, 180, "transparent", M{"stroke": G, "strokeW": 1, "o": 0.6, "anim": in("zoom", 200)}),
				k.text(95, 165, 200, "{{weekday}}", 13, M{"color": J, "ls": 3}),
				k.text(95, 190, 200, "{{dateDot}}", 30, M{"font": serif, "color": ink, "weight": 600, "anim": in("pop", 400)}),
				k.text(95, 245, 200, "giờ {{time}}", 15, M{"font": serif, "italic": true, "color": ink}),
				k.text(30, 360, 330, "{{venue}}", 24, M{"font": serif, "italic": true, "color": J, "anim": in("up", 500)}),
				k.text(40, 400, 310, "{{address}}", 13, M{"color": ink, "lh": 1.6, "anim": in("up", 600)}),
				k.box("map", 25, 470, 340, 250, M{"anim": in("up", 300)})}),

		k.s("Đếm ngược", 340, N, mountains(330),
			[]M{k.text(20, 40, 350, "Ngày tương phùng", 34, M{"font": serif, "italic": true, "color": G, "z": 3}),
				k.box("countdown", 20, 120, 350, 110, M{"color": Mi, "accent": G, "z": 3, "anim": in("up", 300)})}),
	}, append(k.essentials(t, Mi, ink, J, head),
		k.s("Kết thúc", 560, N,
			[]M{k.circle(120, 50, 150, "#efe7cf", M{"o": 0.9, "anim": slow("fade", 0)})}, cloud(40, 150, Mi, 0.25, 300), cloud(230, 120, Mi, 0.2, 400),
			[]M{k.text(20, 260, 350, "Đa tạ", 52, M{"font": serif, "italic": true, "color": Mi, "anim": in("draw", 600)}),
				k.text(40, 350, 310, "Duyên trời đã định, xin mời quý vị cùng chứng giám.", 15, M{"font": serif, "italic": true, "color": G, "lh": 1.7, "anim": in("fade", 900)}),
				k.text(20, 440, 350, "{{groom}} & {{bride}}", 30, M{"font": serif, "italic": true, "color": Mi, "anim": in("up", 1100)})}))...)
}

// ---------- Hoàng Gia Châu Âu: palace columns, crown, wax seal, a French-menu programme ----------

func europeSections(t Template, k kit) []any {
	Nv, Iv, G, Gd, ink := t.CoverBg, t.Bg, t.CoverAccent, t.Accent, t.Fg // navy, ivory, gold, dark gold
	const serif, script = "Cormorant Garamond", "Pinyon Script"
	column := func(x, y, h int, c string, d int) []M { // capital, fluted shaft, base
		bs := []M{k.rect(x-6, y, 48, 14, c, M{"radius": 3, "anim": in("down", d)}), k.rect(x-2, y+14, 40, 8, c, M{"anim": in("down", d)})}
		for i := 0; i < 4; i++ {
			bs = append(bs, k.rect(x+3+i*9, y+26, 4, h-52, c, M{"o": 0.85, "anim": in("up", d+80)}))
		}
		return append(bs, k.rect(x-2, y+h-26, 40, 8, c, M{"anim": in("up", d)}), k.rect(x-6, y+h-18, 48, 18, c, M{"radius": 3, "anim": in("up", d)}))
	}
	flourish := func(y int, c string, d int) []M {
		return []M{k.rect(70, y, 100, 1, c, M{"anim": in("right", d)}), k.text(170, y-14, 50, "❦", 20, M{"color": c, "anim": in("zoom", d+150)}),
			k.rect(220, y, 100, 1, c, M{"anim": in("left", d)})}
	}
	head := func(y int, s string) []M {
		return append([]M{k.text(20, y, 350, s, 44, M{"font": script, "color": Gd, "anim": in("draw", 0)})}, flourish(y+72, Gd, 300)...)
	}
	return append([]any{
		k.s("Bìa thiệp", 800, Nv,
			[]M{k.outline(14, 14, 362, 772, G, M{"o": 0.7}), k.outline(20, 20, 350, 760, G, M{"o": 0.35}),
				k.text(20, 46, 350, "♛", 34, M{"color": G, "anim": in("stamp", 0)}),
				k.text(20, 96, 350, "VOUS ÊTES INVITÉS", 11, M{"color": G, "ls": 7, "weight": 600})},
			column(38, 170, 420, G, 200), column(316, 170, 420, G, 200),
			[]M{k.rect(30, 150, 330, 10, G, M{"radius": 2, "anim": in("down", 150)}),
				k.box("shape", 88, 185, 214, 380, M{"shape": "rect", "fill": "transparent", "stroke": G, "strokeW": 1, "arch": true, "anim": in("fade", 400)}),
				k.photo(96, 193, 198, 364, M{"arch": true, "anim": slow("zoom", 500)}),
				k.rect(30, 600, 330, 10, G, M{"radius": 2, "anim": in("up", 150)}),
				k.text(15, 630, 360, "{{groom}} & {{bride}}", 40, M{"font": script, "color": Iv, "anim": slow("draw", 1100)}),
				k.text(20, 705, 350, "{{weekday}} · {{dateDot}} · {{time}}", 12, M{"color": G, "ls": 3, "anim": in("up", 1500)}),
				k.text(20, 735, 350, "Trân trọng kính mời {{guestName}}", 14, M{"font": serif, "italic": true, "color": Iv, "o": 0.85, "anim": in("up", 1700)})}),

		k.s("Thư mời", 640, Iv, head(40, "Invitation"),
			[]M{k.rect(30, 150, 330, 360, "#fffdf8", M{"anim": in("up", 200)}), k.outline(40, 160, 310, 340, Gd, M{"o": 0.5, "anim": in("up", 250)}),
				k.text(55, 190, 280, "Cùng với gia đình hai bên,", 16, M{"font": serif, "italic": true, "color": ink, "z": 3}),
				k.text(55, 225, 280, "{{groomFull}}\n&\n{{brideFull}}", 22, M{"font": serif, "color": Nv, "weight": 600, "lh": 1.5, "z": 3, "anim": in("fade", 500)}),
				k.text(55, 345, 280, "trân trọng kính mời {{guestName}}\nđến dự buổi lễ thành hôn và tiệc chiêu đãi.", 15, M{"font": serif, "italic": true, "color": ink, "lh": 1.7, "z": 3}),
				k.circle(165, 470, 64, "#8e1f2b", M{"z": 4, "anim": in("stamp", 900)}),
				k.circle(173, 478, 48, "transparent", M{"stroke": "#c0505c", "strokeW": 2, "z": 4, "anim": in("stamp", 900)}),
				k.text(165, 486, 64, "♛", 22, M{"color": "#f3d7a6", "z": 5, "anim": in("stamp", 900)})}),

		k.s("Chương trình", 680, Nv,
			[]M{k.text(20, 40, 350, "Le Programme", 44, M{"font": script, "color": G, "anim": in("draw", 0)})}, flourish(112, G, 300),
			func() []M { // menu-style lines with dotted leaders
				var bs []M
				items := [][2]string{{"Đón khách", "{{time}}"}, {"Lễ thành hôn", "+30 phút"}, {"Tiệc chiêu đãi", "+1 giờ"}, {"Khiêu vũ", "+2 giờ"}, {"Tiễn khách", "+3 giờ"}}
				for i, it := range items {
					y, d := 160+i*80, 300+i*150
					bs = append(bs, k.text(40, y, 200, it[0], 22, M{"font": serif, "italic": true, "color": Iv, "align": "left", "anim": in("right", d)}),
						k.text(250, y+6, 100, it[1], 14, M{"color": G, "align": "right", "ls": 1, "anim": in("left", d)}))
					for x := 0; x < 14; x++ {
						bs = append(bs, k.rect(40+x*22, y+44, 3, 3, G, M{"radius": 2, "o": 0.6, "anim": in("fade", d+100)}))
					}
				}
				return bs
			}(),
			[]M{k.text(20, 600, 350, "Giờ ghi trên là gợi ý — sửa theo lịch của bạn", 12, M{"color": Iv, "o": 0.5, "italic": true})}),

		k.s("Hai gia đình", 480, Iv, head(40, "Hai gia đình"),
			[]M{k.text(15, 150, 175, "NHÀ TRAI", 11, M{"color": Gd, "ls": 4, "weight": 600, "anim": in("right", 200)}),
				k.text(15, 180, 175, "{{groomFather}}\n{{groomMother}}", 15, M{"font": serif, "lh": 1.7, "color": ink, "anim": in("right", 300)}),
				k.text(200, 150, 175, "NHÀ GÁI", 11, M{"color": Gd, "ls": 4, "weight": 600, "anim": in("left", 200)}),
				k.text(200, 180, 175, "{{brideFather}}\n{{brideMother}}", 15, M{"font": serif, "lh": 1.7, "color": ink, "anim": in("left", 300)}),
				k.rect(195, 150, 1, 110, Gd, M{"o": 0.5}),
				k.text(20, 300, 350, "♛", 26, M{"color": Gd, "anim": in("stamp", 500)}),
				k.text(30, 350, 330, "Hân hạnh được đón tiếp quý khách", 16, M{"font": serif, "italic": true, "color": ink, "anim": in("fade", 700)})}),

		k.s("Địa điểm", 720, Iv, head(40, "Le Château"),
			[]M{k.text(20, 140, 350, "{{venue}}", 26, M{"font": serif, "color": Nv, "weight": 600, "anim": in("up", 200)}),
				k.text(40, 182, 310, "{{address}}", 14, M{"font": serif, "italic": true, "color": ink, "lh": 1.6, "anim": in("up", 300)}),
				k.box("map", 30, 260, 330, 300, M{"anim": in("up", 400)}),
				k.box("countdown", 20, 590, 350, 100, M{"color": Nv, "accent": Gd})}),
	}, append(k.essentials(t, Iv, ink, Gd, head),
		k.s("Kết thúc", 520, Nv,
			[]M{k.outline(14, 14, 362, 492, G, M{"o": 0.7}), k.text(20, 70, 350, "♛", 40, M{"color": G, "anim": in("stamp", 0)}),
				k.text(20, 140, 350, "Merci", 64, M{"font": script, "color": Iv, "anim": slow("draw", 300)})}, flourish(260, G, 800),
			[]M{k.text(40, 290, 310, "Sự hiện diện của quý khách là món quà quý giá nhất.", 16, M{"font": serif, "italic": true, "color": Iv, "lh": 1.7, "anim": in("fade", 900)}),
				k.text(20, 400, 350, "{{groom}} & {{bride}}", 34, M{"font": script, "color": G, "anim": in("up", 1100)})}))...)
}

// ---------- Trống Đồng: Đông Sơn drum face, betel & areca, the betrothal gifts ----------

func dongsonSections(t Template, k kit) []any {
	Br, Pa, Bz, Lo, ink := t.CoverBg, t.Bg, t.CoverAccent, "#c96b7c", t.Fg // earth brown, rice paper, bronze, lotus
	const serif, brush = "Lora", "Charm"
	drum := func(cx, cy, r int, c string, d int) []M { // concentric rings around a many-pointed star
		var bs []M
		for i, rr := range []int{r, r - 10, r - 30, r - 38, r - 60} {
			bs = append(bs, k.circle(cx-rr, cy-rr, 2*rr, "transparent", M{"stroke": c, "strokeW": 1 + (i+1)%2, "o": 0.85, "anim": in("zoom", d+i*80)}))
		}
		star := r - 64
		for i := 0; i < 14; i++ { // 14 rays: thin rotated bars through the centre
			bs = append(bs, k.rect(cx-star, cy-1, 2*star, 2, c, M{"r": i * 180 / 14, "anim": in("fade", d+500)}))
		}
		return append(bs, k.circle(cx-18, cy-18, 36, c, M{"z": 2, "anim": in("stamp", d+600)}))
	}
	lotus := func(y int, c string, d int) []M {
		return []M{k.rect(80, y+10, 90, 1, c, M{"anim": in("right", d)}), k.text(170, y-6, 50, "❀", 22, M{"color": c, "anim": in("zoom", d+100)}),
			k.rect(220, y+10, 90, 1, c, M{"anim": in("left", d)})}
	}
	head := func(y int, s string) []M {
		return append([]M{k.text(20, y, 350, s, 36, M{"font": brush, "color": Br, "anim": in("draw", 0)})}, lotus(y+58, Bz, 300)...)
	}
	return append([]any{
		k.s("Bìa thiệp", 800, Br, drum(195, 300, 175, Bz, 0),
			[]M{k.text(20, 50, 350, "THIỆP BÁO HỶ", 12, M{"color": Bz, "ls": 8, "weight": 600}),
				k.circle(115, 220, 160, Br, M{"z": 3, "o": 0.92, "anim": in("zoom", 700)}),
				k.text(115, 245, 160, "{{groom}}", 26, M{"font": brush, "color": Pa, "z": 4, "anim": in("pop", 900)}),
				k.text(115, 282, 160, "&", 18, M{"color": Bz, "z": 4}),
				k.text(115, 305, 160, "{{bride}}", 26, M{"font": brush, "color": Pa, "z": 4, "anim": in("pop", 1100)}),
				k.text(20, 520, 350, "Trăm năm tình viên mãn\nBạc đầu nghĩa phu thê", 20, M{"font": brush, "color": Pa, "lh": 1.6, "anim": in("fade", 1300)})},
			lotus(615, Bz, 1500),
			[]M{k.text(20, 650, 350, "{{weekday}} · {{dateDot}} · {{time}}", 13, M{"color": Pa, "ls": 2, "anim": in("up", 1600)}),
				k.text(20, 700, 350, "Trân trọng kính mời {{guestName}}", 15, M{"font": serif, "italic": true, "color": Bz, "anim": in("up", 1800)})}),

		k.s("Tích trầu cau", 600, Pa, head(40, "Tích trầu cau"),
			[]M{k.photo(40, 140, 140, 190, M{"radius": 70, "anim": in("right", 200)}),
				k.photo(210, 170, 140, 190, M{"radius": 70, "anim": in("left", 300)}),
				k.circle(170, 290, 50, Lo, M{"z": 3, "anim": in("stamp", 700)}),
				k.text(170, 300, 50, "♥", 20, M{"color": "#fff", "z": 4, "anim": in("stamp", 700)}),
				k.text(40, 400, 310, "“Miếng trầu là đầu câu chuyện” — như cau quấn quýt bên trầu, chúng mình xin nên duyên vợ chồng, sắt son trọn kiếp.", 16, M{"font": serif, "italic": true, "color": ink, "lh": 1.7, "anim": in("fade", 800)})}),

		k.s("Sính lễ", 540, Br,
			[]M{k.text(20, 40, 350, "Mâm sính lễ", 36, M{"font": brush, "color": Bz, "anim": in("draw", 0)})}, lotus(98, Bz, 200),
			func() []M { // a 3×2 grid of round tiles
				var bs []M
				gifts := []string{"Trầu cau", "Rượu", "Trà", "Bánh phu thê", "Xôi gấc", "Hoa quả"}
				for i, g := range gifts {
					x, y, d := 25+(i%3)*120, 150+(i/3)*190, 300+i*120
					bs = append(bs, k.circle(x+10, y, 100, "transparent", M{"stroke": Bz, "strokeW": 2, "anim": in("zoom", d)}),
						k.circle(x+18, y+8, 84, Bz, M{"o": 0.18, "anim": in("zoom", d)}),
						k.text(x+10, y+36, 100, fmt.Sprint(i+1), 24, M{"font": serif, "color": Bz, "anim": in("pop", d+100)}),
						k.text(x, y+112, 120, g, 15, M{"font": brush, "color": Pa, "anim": in("up", d+150)}))
				}
				return bs
			}()),

		k.s("Hai họ", 500, Pa, head(40, "Hai họ"),
			[]M{k.rect(25, 140, 340, 260, "#fbf5e6", M{"radius": 8, "anim": in("up", 100)}), k.outline(33, 148, 324, 244, Bz, M{"radius": 4, "o": 0.6, "anim": in("up", 150)}),
				k.text(35, 170, 155, "NHÀ TRAI", 11, M{"color": Bz, "ls": 3, "weight": 600}),
				k.text(35, 196, 155, "{{groomFather}}\n{{groomMother}}", 13, M{"color": ink, "lh": 1.8}),
				k.text(35, 270, 155, "{{groomFull}}", 22, M{"font": brush, "color": Br, "lh": 1.3}),
				k.text(200, 170, 155, "NHÀ GÁI", 11, M{"color": Bz, "ls": 3, "weight": 600}),
				k.text(200, 196, 155, "{{brideFather}}\n{{brideMother}}", 13, M{"color": ink, "lh": 1.8}),
				k.text(200, 270, 155, "{{brideFull}}", 22, M{"font": brush, "color": Br, "lh": 1.3}),
				k.rect(195, 170, 1, 190, Bz, M{"o": 0.5})}),

		k.s("Tiệc cưới", 780, Pa, head(40, "Tiệc cưới"), drum(195, 260, 110, Bz, 100),
			[]M{k.circle(115, 180, 160, Pa, M{"z": 3, "anim": in("zoom", 400)}),
				k.text(115, 210, 160, "{{weekday}}", 12, M{"color": Bz, "ls": 2, "z": 4}),
				k.text(115, 232, 160, "{{dateDot}}", 24, M{"font": serif, "color": Br, "weight": 600, "z": 4}),
				k.text(115, 270, 160, "{{time}}", 18, M{"font": serif, "italic": true, "color": ink, "z": 4}),
				k.text(30, 400, 330, "{{venue}}", 24, M{"font": brush, "color": Br, "anim": in("up", 600)}),
				k.text(40, 445, 310, "{{address}}", 13, M{"color": ink, "lh": 1.6, "anim": in("up", 700)}),
				k.box("map", 25, 510, 340, 230, M{"anim": in("up", 300)})}),

		k.s("Đếm ngược", 340, Br,
			[]M{k.text(20, 40, 350, "Ngày vui sắp đến", 34, M{"font": brush, "color": Bz})}, lotus(100, Bz, 200),
			[]M{k.box("countdown", 20, 150, 350, 110, M{"color": Pa, "accent": Bz, "anim": in("up", 300)})}),
	}, append(k.essentials(t, Pa, ink, Br, head),
		k.s("Kết thúc", 600, Br, drum(195, 170, 130, Bz, 0),
			[]M{k.circle(135, 110, 120, Br, M{"z": 3, "anim": in("zoom", 500)}),
				k.text(135, 140, 120, "囍", 44, M{"color": Bz, "z": 4, "anim": in("stamp", 700)}),
				k.text(20, 340, 350, "Kính bái", 48, M{"font": brush, "color": Pa, "anim": in("draw", 900)}),
				k.text(40, 420, 310, "Gia đình chúng tôi xin chân thành cảm tạ.", 15, M{"font": serif, "italic": true, "color": Bz, "lh": 1.7, "anim": in("fade", 1100)}),
				k.text(20, 490, 350, "{{groom}} & {{bride}}", 30, M{"font": brush, "color": Pa, "anim": in("up", 1300)})}))...)
}

// ---------- Sakura Wa: torii, a red sun, hanko seal, noren, seigaiha waves ----------

func waSections(t Template, k kit) []any {
	Wa, Sumi, Ver, Sak := t.Bg, t.Fg, t.Accent, "#f2c4cc" // washi, sumi ink, vermilion, sakura
	const serif = "Lora"
	torii := func(x, y, w, h int, c string, d int) []M {
		return []M{k.rect(x-14, y, w+28, 14, c, M{"radius": 4, "anim": in("down", d)}), // kasagi
			k.rect(x-4, y+16, w+8, 6, Sumi, M{"anim": in("down", d)}),
			k.rect(x+8, y+44, w-16, 10, c, M{"anim": in("down", d+100)}), // nuki
			k.rect(x+w/2-4, y+22, 8, 22, c, M{"anim": in("down", d+100)}),
			k.rect(x+18, y+22, 14, h-22, c, M{"anim": in("up", d)}), k.rect(x+w-32, y+22, 14, h-22, c, M{"anim": in("up", d)})}
	}
	waves := func(y int, c string) []M { // seigaiha: rows of concentric half-circles
		var bs []M
		for row := 0; row < 2; row++ {
			for x := -30 + row*30; x < 420; x += 60 {
				for i, r := range []int{30, 21, 12} {
					bs = append(bs, k.circle(x-r, y+row*18-r, 2*r, "transparent", M{"stroke": c, "strokeW": 1.5, "o": 0.55 + 0.15*float64(i), "anim": in("up", 200+row*100)}))
				}
			}
		}
		return bs
	}
	hanko := func(x, y, size int, s string, d int) []M {
		return []M{k.rect(x, y, size, size, Ver, M{"radius": 6, "r": -6, "anim": in("stamp", d)}),
			k.outline(x+5, y+5, size-10, size-10, Wa, M{"radius": 4, "r": -6, "anim": in("stamp", d)}),
			k.text(x, y+size/2-size/5, size, s, size*2/5, M{"color": Wa, "r": -6, "lh": 1, "anim": in("stamp", d)})}
	}
	head := func(y int, kanji, s string) []M {
		return []M{k.text(20, y, 350, kanji, 34, M{"color": Ver, "anim": in("stamp", 0)}),
			k.text(20, y+52, 350, s, 13, M{"color": Sumi, "ls": 6, "weight": 600, "upper": true, "anim": in("fade", 200)})}
	}
	headEss := func(y int, s string) []M { return head(y, "◯", s) }
	return append([]any{
		k.s("Bìa thiệp", 800, Wa,
			[]M{k.circle(105, 120, 180, Ver, M{"o": 0.92, "anim": slow("zoom", 0)})}, torii(55, 90, 280, 470, Ver, 300),
			[]M{k.photo(115, 200, 160, 230, M{"z": 2, "anim": slow("fade", 700)}),
				k.text(340, 110, 36, "結\n婚\n式", 22, M{"color": Sumi, "lh": 1.3, "anim": in("down", 500)}),
				k.text(20, 590, 350, "{{groom}}  ·  {{bride}}", 30, M{"font": serif, "italic": true, "color": Sumi, "anim": in("draw", 1100)}),
				k.text(20, 640, 350, "{{weekday}} · {{dateDot}} · {{time}}", 12, M{"color": Sumi, "ls": 3, "anim": in("up", 1300)})},
			hanko(24, 100, 56, "縁", 1500), waves(730, Ver)),

		k.s("Duyên", 560, Wa,
			[]M{k.text(20, 40, 350, "縁", 110, M{"color": Ver, "o": 0.9, "anim": in("stamp", 0)}),
				k.text(20, 200, 350, "EN · DUYÊN", 13, M{"color": Sumi, "ls": 8, "weight": 600}),
				k.rect(175, 232, 40, 2, Ver, nil),
				k.text(40, 260, 310, "Người Nhật tin rằng có một sợi chỉ đỏ vô hình nối hai người định sẵn sẽ gặp nhau. Sợi chỉ ấy có thể rối, có thể căng — nhưng không bao giờ đứt.", 16, M{"font": serif, "italic": true, "color": Sumi, "lh": 1.8, "anim": in("fade", 400)}),
				k.text(40, 440, 310, "Trân trọng kính mời {{guestName}}", 15, M{"color": Ver, "anim": in("up", 700)})}),

		k.s("Hai gia đình", 540, Wa, head(40, "家", "Hai gia đình"),
			func() []M { // noren: split cloth curtains hanging from a rod
				var bs []M
				for i, side := range [][4]string{{"NHÀ TRAI", "{{groomFather}}\n{{groomMother}}", "{{groomFull}}", "down"}, {"NHÀ GÁI", "{{brideFather}}\n{{brideMother}}", "{{brideFull}}", "down"}} {
					x, c := 25+i*180, Sumi
					if i == 1 {
						c = Ver
					}
					bs = append(bs, k.rect(x-5, 130, 170, 8, "#8a6a4a", M{"radius": 4}),
						k.rect(x, 138, 78, 300, c, M{"anim": in(side[3], 200+i*150)}), k.rect(x+82, 138, 78, 300, c, M{"anim": in(side[3], 260+i*150)}),
						k.text(x, 170, 160, side[0], 12, M{"color": Wa, "ls": 4, "weight": 600, "z": 2}),
						k.text(x+6, 205, 148, side[1], 13, M{"color": Wa, "lh": 1.8, "z": 2}),
						k.circle(x+60, 290, 40, Wa, M{"z": 2, "o": 0.9}),
						k.text(x+60, 298, 40, map[int]string{0: "郎", 1: "嫁"}[i], 18, M{"color": c, "z": 3}),
						k.text(x+6, 345, 148, side[2], 20, M{"font": serif, "italic": true, "color": Wa, "lh": 1.3, "z": 2}))
				}
				return bs
			}()),

		k.s("Lịch trình", 620, Sumi,
			[]M{k.text(20, 40, 350, "式", 34, M{"color": Ver}), k.text(20, 92, 350, "LỊCH TRÌNH", 13, M{"color": Wa, "ls": 6, "weight": 600})},
			func() []M { // four cards in a 2×2 grid
				var bs []M
				items := [][3]string{{"受付", "Đón khách", "{{time}}"}, {"挙式", "Lễ cưới", "+30 phút"}, {"披露宴", "Tiệc cưới", "+1 giờ"}, {"乾杯", "Nâng ly", "+1 giờ 30"}}
				for i, it := range items {
					x, y, d := 25+(i%2)*175, 150+(i/2)*200, 200+i*150
					bs = append(bs, k.rect(x, y, 165, 180, Wa, M{"radius": 4, "anim": in("up", d)}),
						k.text(x, y+20, 165, it[0], 24, M{"color": Ver, "anim": in("fade", d+100)}),
						k.text(x, y+75, 165, it[1], 18, M{"font": serif, "italic": true, "color": Sumi}),
						k.rect(x+62, y+115, 40, 1, Ver, nil),
						k.text(x, y+128, 165, it[2], 14, M{"color": Sumi, "ls": 1, "weight": 600}))
				}
				return bs
			}()),

		k.s("Địa điểm", 760, Wa, head(40, "場", "Địa điểm"),
			[]M{k.text(20, 140, 350, "{{venue}}", 24, M{"font": serif, "italic": true, "color": Sumi, "anim": in("up", 200)}),
				k.text(40, 180, 310, "{{address}}", 13, M{"color": Sumi, "lh": 1.6, "anim": in("up", 300)}),
				k.box("map", 25, 250, 340, 300, M{"anim": in("up", 400)}),
				k.box("countdown", 20, 590, 350, 100, M{"color": Sumi, "accent": Ver})}),
	}, append(k.essentials(t, Wa, Sumi, Ver, headEss),
		k.s("Kết thúc", 560, Wa,
			[]M{k.circle(135, 60, 120, Ver, M{"anim": slow("zoom", 0)}),
				k.text(20, 220, 350, "ありがとう", 30, M{"color": Sumi, "ls": 6, "anim": in("pop", 500)}),
				k.text(20, 270, 350, "Cảm ơn bạn", 40, M{"font": serif, "italic": true, "color": Ver, "anim": in("draw", 800)}),
				k.text(40, 340, 310, "Mong được gặp bạn dưới tán hoa anh đào ngày chúng mình về chung một nhà.", 15, M{"font": serif, "italic": true, "color": Sumi, "lh": 1.7, "anim": in("fade", 1000)})},
			hanko(165, 420, 60, "寿", 1300), waves(530, Sak)))...)
}
