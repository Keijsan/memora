package main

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
