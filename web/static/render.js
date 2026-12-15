// Card renderer shared by the editor (mode "edit"), thumbnails ("thumb") and the public page ("view").
// A card document is {info, theme, settings, share, banks, sections:[{id,name,h,bg,hidden,blocks:[...]}]};
// every block is absolutely positioned on a 390px-wide canvas.
// Security: user text only ever goes through textContent, URLs through safeURL/safeLink.
(() => {
  const W = 390
  // Google Fonts axis spec per font; only these fonts can be used.
  const FONTS = {
    'Playfair Display': ':ital,wght@0,400;0,600;1,400', 'Cormorant Garamond': ':ital,wght@0,400;0,600;1,400',
    'Be Vietnam Pro': ':ital,wght@0,400;0,600;1,400', 'Lora': ':ital,wght@0,400;0,600;1,400',
    'Montserrat': ':ital,wght@0,400;0,600;1,400', 'Quicksand': ':wght@400;600', 'Dancing Script': ':wght@400;600',
    'Charm': ':wght@400;700', 'Great Vibes': '', 'Pinyon Script': '',
  }
  const DAYS = ['Chủ Nhật', 'Thứ Hai', 'Thứ Ba', 'Thứ Tư', 'Thứ Năm', 'Thứ Sáu', 'Thứ Bảy']
  const pad = n => String(n).padStart(2, '0')

  function safeURL(u) {
    if (typeof u !== 'string') return ''
    u = u.trim()
    if (/^\/(uploads|static\/tpl)\/[\w.-]+$/.test(u)) return u // own uploads + template placeholder art
    try { const x = new URL(u); if (x.protocol === 'https:' || x.protocol === 'http:') return x.href } catch {}
    return ''
  }
  const safeLink = u => (typeof u === 'string' && /^(tel:|mailto:)[^\s"'<>]+$/i.test(u.trim())) ? u.trim() : safeURL(u)
  const cssURL = u => { u = safeURL(u); return u ? `url("${u.replace(/["\\\n]/g, encodeURIComponent)}")` : '' }
  // The wedding date is venue-local wall time ("2027-03-14T18:00", Vietnam). Show the digits as written, and pin
  // the moment to UTC+7 for the countdown, so guests abroad see the same day and a correct countdown.
  const DATE_RE = /^(\d{4})-(\d{2})-(\d{2})(?:T(\d{2}):(\d{2}))?/
  const wall = s => { const m = DATE_RE.exec(s || ''); return m ? new Date(+m[1], m[2] - 1, +m[3], +(m[4] || 0), +(m[5] || 0)) : new Date(NaN) }
  const instant = s => {
    if (/(Z|[+-]\d{2}:?\d{2})$/.test(s || '')) return new Date(s)
    const m = DATE_RE.exec(s || ''); return m ? new Date(Date.UTC(+m[1], m[2] - 1, +m[3], +(m[4] || 0) - 7, +(m[5] || 0))) : new Date(NaN)
  }
  const fontOf = (f, doc) => `'${FONTS[f] !== undefined ? f : (doc.theme?.font2 || 'Be Vietnam Pro')}'`

  function ctx(doc, guest) {
    const i = doc.info || {}, d = wall(i.date), ok = !isNaN(d)
    return {
      guestName: guest || 'Quý khách', groom: i.groom || '', bride: i.bride || '', groomFull: i.groomFull || '', brideFull: i.brideFull || '',
      groomFather: i.groomFather || '', groomMother: i.groomMother || '', brideFather: i.brideFather || '', brideMother: i.brideMother || '',
      venue: i.venue || '', address: i.address || '',
      date: ok ? `${pad(d.getDate())} · ${pad(d.getMonth() + 1)} · ${d.getFullYear()}` : '',
      dateDot: ok ? `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${d.getFullYear()}` : '',
      time: ok ? `${pad(d.getHours())}:${pad(d.getMinutes())}` : '', weekday: ok ? DAYS[d.getDay()] : '',
      month: ok ? `Tháng ${d.getMonth() + 1} / ${d.getFullYear()}` : '',
    }
  }
  const fill = (s, c) => String(s ?? '').replace(/\{\{(\w+)\}\}/g, (m, k) => Object.hasOwn(c, k) ? c[k] : m)

  function loadFonts(doc) {
    const used = new Set([doc.theme?.font, doc.theme?.font2])
    for (const s of doc.sections || []) for (const b of s.blocks || []) if (b.font) used.add(b.font)
    const list = [...used].filter(f => f in FONTS).sort()
    if (!list.length) return
    const href = 'https://fonts.googleapis.com/css2?' + list.map(f => 'family=' + f.replace(/ /g, '+') + FONTS[f]).join('&') + '&display=swap'
    let l = document.getElementById('card-fonts')
    if (!l) { l = document.createElement('link'); l.id = 'card-fonts'; l.rel = 'stylesheet'; document.head.append(l) }
    if (l.getAttribute('href') !== href) l.href = href
  }

  function h(tag, cls, text) {
    const e = document.createElement(tag)
    if (cls) e.className = cls
    if (text != null) e.textContent = text
    return e
  }

  // ---------- blocks ----------
  const R = {}

  R.text = (b, o) => {
    const e = h('div', 't', fill(b.text, o.c))
    Object.assign(e.style, {
      fontFamily: fontOf(b.font, o.doc), fontSize: (b.size || 16) + 'px', fontWeight: b.weight || 400, color: b.color || '',
      textAlign: b.align || 'center', fontStyle: b.italic ? 'italic' : '', letterSpacing: (b.ls || 0) + 'px',
      lineHeight: b.lh || 1.35, textTransform: b.upper ? 'uppercase' : '', textShadow: b.shadow ? '0 2px 10px rgba(0,0,0,.35)' : '',
    })
    return e
  }

  R.image = (b, o) => {
    const src = safeURL(b.src)
    if (!src) return o.mode === 'view' ? h('div') : h('div', 'ph', '🖼  Ảnh')
    const e = h('img'); e.src = src; e.alt = ''; e.draggable = false
    Object.assign(e.style, { objectFit: b.fit || 'cover', borderRadius: b.arch ? `${(b.w || 100) / 2}px ${(b.w || 100) / 2}px 0 0` : (b.radius || 0) + 'px' })
    return e
  }

  R.shape = b => {
    const e = h('div', 'shape')
    Object.assign(e.style, {
      background: b.fill || '#ccc', borderRadius: b.shape === 'circle' ? '50%' : b.arch ? `${(b.w || 100) / 2}px ${(b.w || 100) / 2}px 0 0` : (b.radius || 0) + 'px',
      border: b.stroke ? `${b.strokeW || 1}px solid ${b.stroke}` : '',
    })
    return e
  }

  R.countdown = (b, o) => {
    const e = h('div', 'cd'); e.dataset.cd = o.doc.info?.date || ''
    for (const l of ['Ngày', 'Giờ', 'Phút', 'Giây']) {
      const box = h('div'); box.style.borderColor = b.accent || ''
      const n = h('b', '', '00'); n.style.color = b.color || ''
      const s = h('small', '', l); s.style.color = b.color || ''
      box.append(n, s); e.append(box)
    }
    return e
  }

  R.calendar = (b, o) => {
    const d = wall(o.doc.info?.date), e = h('div', 'cal')
    if (isNaN(d)) return e
    e.style.color = b.color || ''
    const head = h('div', 'cal-h', `Tháng ${d.getMonth() + 1} / ${d.getFullYear()}`); head.style.color = b.accent || ''
    const grid = h('div', 'cal-g')
    for (const w of ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']) grid.append(h('span', 'wd', w))
    const first = new Date(d.getFullYear(), d.getMonth(), 1).getDay()
    const days = new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate()
    for (let i = 0; i < first; i++) grid.append(h('span'))
    for (let i = 1; i <= days; i++) {
      const s = h('span', i === d.getDate() ? 'day on' : 'day', i)
      if (i === d.getDate()) s.style.setProperty('--ac', b.accent || '#c44')
      grid.append(s)
    }
    e.append(head, grid)
    return e
  }

  R.map = (b, o) => {
    const addr = o.doc.info?.address || '', e = h('div', 'map')
    const url = safeURL(o.doc.info?.mapUrl) || 'https://www.google.com/maps/search/?api=1&query=' + encodeURIComponent(addr)
    if (o.mode === 'view') {
      const f = h('iframe'); f.loading = 'lazy'; f.referrerPolicy = 'no-referrer'
      f.src = 'https://maps.google.com/maps?q=' + encodeURIComponent(addr) + '&z=15&output=embed'
      e.append(f)
    } else e.append(h('div', 'ph', '📍 ' + (addr || 'Bản đồ theo địa chỉ ở mục Thông tin')))
    const a = h('a', 'cbtn', 'Chỉ đường'); a.href = url; a.target = '_blank'; a.rel = 'noopener'
    a.style.background = o.doc.theme?.accent || ''
    e.append(a)
    return e
  }

  R.button = (b, o) => {
    const a = h('a', 'cbtn', fill(b.label || 'Bấm vào đây', o.c))
    const href = safeLink(b.href)
    if (href && o.mode === 'view') { a.href = href; if (!href.startsWith('tel:')) { a.target = '_blank'; a.rel = 'noopener' } }
    Object.assign(a.style, { background: b.bg || o.doc.theme?.accent || '', color: b.color || '#fff', borderRadius: (b.radius ?? 999) + 'px' })
    return a
  }

  R.qr = (b, o) => {
    const banks = (o.doc.banks || []).filter(x => x.bank && x.account)
    const e = h('div', 'qr'); e.style.color = b.color || ''
    if (!banks.length) { if (o.mode !== 'view') e.append(h('div', 'ph', '🎁 Thêm tài khoản ở trang Quản lý › Mừng cưới QR')); return e }
    const tabs = h('div', 'qr-tabs'), img = h('img'), info = h('div', 'qr-info')
    const show = i => {
      const x = banks[i]
      img.src = `https://img.vietqr.io/image/${encodeURIComponent(x.bank)}-${encodeURIComponent(x.account)}-compact2.png?accountName=${encodeURIComponent(x.name || '')}`
      info.textContent = `${x.name || ''}\n${x.bank} · ${x.account}`
      ;[...tabs.children].forEach((t, j) => t.classList.toggle('on', i === j))
    }
    if (banks.length > 1) banks.forEach((x, i) => { const t = h('button', '', x.label || x.bank); t.type = 'button'; t.onclick = () => show(i); tabs.append(t) })
    img.alt = 'VietQR'
    e.append(tabs, img, info); show(0)
    return e
  }

  R.album = (b, o) => {
    const imgs = (b.images || []).map(safeURL).filter(Boolean), e = h('div', 'album')
    e.style.gridTemplateColumns = `repeat(${b.cols || 3}, 1fr)`; e.style.gap = (b.gap ?? 4) + 'px'
    if (!imgs.length && o.mode !== 'view') { e.append(h('div', 'ph', '🖼  Album — thêm ảnh ở bảng bên phải')); e.style.display = 'block'; return e }
    imgs.forEach(src => {
      const i = h('img'); i.src = src; i.loading = 'lazy'; i.alt = ''; i.draggable = false
      if (o.mode === 'view') i.onclick = () => lightbox(src, imgs)
      e.append(i)
    })
    return e
  }

  R.video = (b, o) => {
    const m = String(b.url || '').match(/(?:youtu\.be\/|v=|embed\/|shorts\/)([\w-]{11})/), e = h('div', 'video')
    if (!m || o.mode !== 'view') { e.append(h('div', 'ph', '▶ Video YouTube' + (m ? '' : ' — dán link ở bảng bên phải'))); return e }
    const f = h('iframe'); f.src = 'https://www.youtube-nocookie.com/embed/' + m[1]; f.allow = 'autoplay; encrypted-media; picture-in-picture'; f.allowFullscreen = true
    e.append(f)
    return e
  }

  function formMsg(form, text) { form.querySelector('.fmsg').textContent = text }

  async function post(o, path, body) {
    if (o.mode !== 'view' || !o.slug) return { error: o.demo ? 'Đây là bản xem thử mẫu — tạo thiệp để nhận phản hồi thật nhé!' : 'Đang ở chế độ chỉnh sửa' }
    let r
    try { r = await fetch(`/api/c/${o.slug}/${path}`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }) }
    catch { return { error: 'Mất kết nối, thử lại nhé' } }
    const j = await r.json().catch(() => ({}))
    return r.ok ? j : { error: j.error || 'Có lỗi xảy ra' }
  }

  function field(label, input) { const l = h('label', '', label); l.append(input); return l }

  R.rsvp = (b, o) => {
    const f = h('form', 'cform'); f.style.color = b.color || ''
    const name = h('input'); name.name = 'name'; name.required = true; name.maxLength = 100; name.placeholder = 'Họ và tên'
    if (o.guestToken) name.value = o.c.guestName
    const att = h('div', 'radio')
    for (const [v, t] of [['1', 'Có, mình sẽ tới'], ['0', 'Rất tiếc, không thể']]) {
      const l = h('label'), r = h('input'); r.type = 'radio'; r.name = 'att'; r.value = v; r.checked = v === '1'
      l.append(r, ' ' + t); att.append(l)
    }
    const people = h('select'); people.name = 'people'
    for (let i = 1; i <= 6; i++) people.append(new Option(i + ' người', i))
    const msg = h('textarea'); msg.name = 'message'; msg.maxLength = 1000; msg.placeholder = 'Lời nhắn (không bắt buộc)'
    const btn = h('button', 'cbtn', 'Gửi xác nhận'); btn.style.background = b.accent || ''
    f.append(field('Tên của bạn *', name), field('Bạn sẽ tham dự chứ? *', att), field('Số lượng người', people), field('Lời nhắn', msg), btn, h('div', 'fmsg'))
    f.onsubmit = async ev => {
      ev.preventDefault()
      const j = await post(o, 'rsvp', { name: name.value, attending: f.att.value === '1', people: +people.value, message: msg.value, guest: o.guestToken || '' })
      if (j.error) return formMsg(f, j.error)
      f.replaceChildren(h('div', 'fdone', 'Cảm ơn bạn đã phản hồi! 💌'))
    }
    return f
  }

  function wishList(list) {
    const box = h('div', 'wlist')
    for (const w of list) { const d = h('div'); d.append(h('b', '', w.name), h('span', '', w.message)); box.append(d) }
    return box
  }

  R.wishes = (b, o) => {
    const e = h('div', 'cwishes'); e.style.color = b.color || ''
    const f = h('form', 'cform')
    const name = h('input'); name.required = true; name.maxLength = 100; name.placeholder = 'Tên của bạn'
    if (o.guestToken) name.value = o.c.guestName
    const msg = h('textarea'); msg.required = true; msg.maxLength = 1000; msg.placeholder = 'Gửi lời chúc đến cô dâu chú rể…'
    const btn = h('button', 'cbtn', 'Gửi lời chúc'); btn.style.background = b.accent || ''
    f.append(name, msg, btn, h('div', 'fmsg'))
    let list = wishList(o.wishes || [])
    f.onsubmit = async ev => {
      ev.preventDefault()
      const j = await post(o, 'wishes', { name: name.value, message: msg.value })
      if (j.error) return formMsg(f, j.error)
      msg.value = ''; formMsg(f, 'Đã gửi lời chúc ♥')
      const nl = wishList(j); list.replaceWith(nl); list = nl
      o.onWishes?.(j)
    }
    e.append(f, list)
    return e
  }

  // ---------- sections ----------

  function renderBlock(b, o) {
    const fn = R[b.type]
    if (!fn) return null
    const e = h('div', 'blk blk-' + b.type)
    e.dataset.id = b.id
    Object.assign(e.style, {
      left: (b.x || 0) + 'px', top: (b.y || 0) + 'px', width: (b.w || 100) + 'px',
      height: b.type === 'text' ? '' : (b.h || 40) + 'px', zIndex: b.z || 1, opacity: b.o ?? 1,
      transform: b.r ? `rotate(${b.r}deg)` : '',
    })
    const a = b.anim?.in
    if (a === 'card') e.classList.add('polaroid') // the frame is part of the look, so the editor shows it too
    if (a && a !== 'none' && o.mode === 'view') {
      e.dataset.anim = a; e.style.animationDelay = (b.anim.d || 0) + 'ms'
      e.style.setProperty('--dur', { slow: '1.6s', fast: '.5s' }[b.anim.s] || '1s')
    }
    e.append(fn(b, o))
    if (a === 'pop' && o.mode === 'view') splitChars(e, b.anim.d)
    const link = safeLink(b.link)
    if (link && o.mode === 'view' && b.type !== 'button') { e.classList.add('linked'); e.onclick = () => window.open(link, '_blank', 'noopener') }
    return e
  }

  // wrap every letter (grapheme, so Vietnamese marks stay on their letter) in a span that pops in one after another;
  // words stay unbreakable so a line never wraps mid-word
  function splitChars(root, delay = 0) {
    const seg = new Intl.Segmenter('vi', { granularity: 'grapheme' })
    let i = 0
    const walk = n => [...n.childNodes].forEach(c => {
      if (c.nodeType !== 3) return walk(c)
      const f = document.createDocumentFragment()
      for (const part of c.data.split(/(\s+)/)) {
        if (!part) continue
        if (/^\s+$/.test(part)) { f.append(part); continue }
        const w = h('span', 'w')
        for (const { segment } of seg.segment(part)) {
          const ch = h('span', 'ch', segment); ch.style.animationDelay = (+delay || 0) + i++ * 45 + 'ms'; w.append(ch)
        }
        f.append(w)
      }
      c.replaceWith(f)
    })
    walk(root)
  }

  function renderSection(sec, i, o) {
    const s = h('section', 'sec'); s.dataset.i = i
    s.style.height = (sec.h || 600) + 'px'
    s.style.backgroundColor = sec.bg?.color || ''
    const img = cssURL(sec.bg?.image)
    if (img) { s.style.backgroundImage = img; s.style.backgroundSize = sec.bg.size || 'cover'; s.style.backgroundPosition = 'center' }
    if (sec.hidden) s.classList.add('is-hidden')
    for (const b of sec.blocks || []) { const e = renderBlock(b, o); if (e) s.append(e) }
    return s
  }

  // render(root, doc, {mode, guest, guestToken, slug, wishes, demo, onWishes, only})
  function render(root, doc, opts = {}) {
    css(); loadFonts(doc)
    const o = { ...opts, doc, mode: opts.mode || 'view', c: ctx(doc, opts.guest) }
    root.replaceChildren()
    root.classList.add('card-root')
    root.style.width = W + 'px'
    root.style.backgroundColor = doc.theme?.bg || '#fff'
    root.style.color = doc.theme?.text || ''
    root.style.fontFamily = fontOf(doc.theme?.font2, doc)
    ;(doc.sections || []).forEach((sec, i) => {
      if (opts.only != null && i !== opts.only) return
      if (sec.hidden && o.mode !== 'edit') return
      root.append(renderSection(sec, i, o))
    })
    if (o.mode === 'view') play(root)
    tick()
    return root
  }

  function play(root) {
    root.classList.add('anim')
    const io = new IntersectionObserver(es => es.forEach(e => { if (e.isIntersecting) { e.target.classList.add('play'); io.unobserve(e.target) } }), { threshold: .2 })
    root.querySelectorAll('.sec').forEach(s => io.observe(s))
  }

  // countdown ticker for every [data-cd] on the page
  let ticking = false
  function tick() {
    document.querySelectorAll('[data-cd]').forEach(e => {
      const t = instant(e.dataset.cd), b = e.querySelectorAll('b')
      let s = isNaN(t) ? 0 : Math.max(0, Math.floor((t - Date.now()) / 1000))
      ;[Math.floor(s / 86400), Math.floor(s % 86400 / 3600), Math.floor(s % 3600 / 60), s % 60].forEach((v, i) => b[i].textContent = pad(v))
    })
    if (!ticking) { ticking = true; setInterval(tick, 1000) }
  }

  function lightbox(src, all) {
    let lb = document.getElementById('lb')
    if (!lb) {
      lb = h('div'); lb.id = 'lb'; lb.append(h('img'))
      lb.onclick = e => { if (e.target === lb) lb.classList.remove('on') }
      document.body.append(lb)
    }
    let i = all.indexOf(src)
    const img = lb.querySelector('img'); img.src = src
    img.onclick = () => { i = (i + 1) % all.length; img.src = all[i] }
    lb.classList.add('on')
  }

  let cssDone = false
  function css() {
    if (cssDone) return
    cssDone = true
    const s = document.createElement('style')
    s.textContent = `
.card-root{position:relative;margin:0 auto;overflow:hidden;line-height:1.35}
.card-root *{box-sizing:border-box}
.sec{position:relative;overflow:hidden}
.blk{position:absolute}
.blk>*{width:100%;height:100%}
.blk-text>.t{height:auto;white-space:pre-wrap;overflow-wrap:break-word}
.blk img{display:block}
.linked{cursor:pointer}
.ph{display:flex;align-items:center;justify-content:center;text-align:center;padding:8px;border:1.5px dashed currentColor;opacity:.55;border-radius:10px;font:13px/1.4 system-ui,sans-serif;width:100%;height:100%}
.cd{display:flex;gap:8px;justify-content:center;align-items:stretch}
.cd div{flex:1;border:1px solid;border-radius:12px;display:flex;flex-direction:column;align-items:center;justify-content:center}
.cd b{font-size:30px;font-weight:600;line-height:1}.cd small{font-size:11px;opacity:.8;margin-top:6px}
.cal{display:flex;flex-direction:column}
.cal-h{text-align:center;font-size:20px;font-weight:600;margin-bottom:14px}
.cal-g{display:grid;grid-template-columns:repeat(7,1fr);gap:6px;text-align:center;font-size:15px}
.cal-g .wd{font-size:11px;opacity:.6;font-weight:600}
.cal-g span{aspect-ratio:1;display:flex;align-items:center;justify-content:center}
.cal-g .on{position:relative;color:#fff;font-weight:700;z-index:0}
.cal-g .on::before{content:"♥";position:absolute;inset:0;display:flex;align-items:center;justify-content:center;font-size:38px;color:var(--ac);z-index:-1;line-height:1}
.map{display:flex;flex-direction:column;gap:10px}
.map iframe{flex:1;border:0;border-radius:12px;width:100%}
.map .ph{flex:1;height:auto}
.cbtn{display:inline-flex;align-items:center;justify-content:center;border:0;border-radius:999px;padding:11px 22px;color:#fff;font:600 14px system-ui,sans-serif;text-decoration:none;cursor:pointer;background:#333}
.blk-button>.cbtn{display:flex}
.map .cbtn{align-self:center}
.qr{display:flex;flex-direction:column;align-items:center;gap:10px;text-align:center}
.qr img{width:220px;height:auto;background:#fff;padding:10px;border-radius:14px}
.qr-info{white-space:pre-line;font-size:14px}
.qr-tabs{display:flex;gap:6px;flex-wrap:wrap;justify-content:center}
.qr-tabs:empty{display:none}
.qr-tabs button{border:1px solid currentColor;background:none;color:inherit;border-radius:999px;padding:4px 12px;font-size:12px;cursor:pointer;opacity:.6}
.qr-tabs .on{opacity:1;font-weight:700}
.album{display:grid;align-content:start;overflow:auto}
.album img{width:100%;aspect-ratio:1;object-fit:cover;cursor:zoom-in}
.video iframe{width:100%;height:100%;border:0;border-radius:12px}
.cform{display:flex;flex-direction:column;gap:10px;font-size:14px;text-align:left}
.cform label{display:flex;flex-direction:column;gap:4px;font-size:13px;opacity:.9}
.cform input,.cform textarea,.cform select{width:100%;padding:10px 12px;border-radius:10px;border:1px solid rgba(0,0,0,.15);background:rgba(255,255,255,.75);color:#222;font:14px system-ui,sans-serif}
.cform textarea{min-height:70px;resize:vertical}
.cform .radio{display:flex;flex-direction:column;gap:6px}
.cform .radio label{flex-direction:row;align-items:center;gap:8px;font-size:14px}
.cform .radio input{width:auto}
.cform .cbtn{align-self:center;margin-top:4px}
.fmsg{text-align:center;font-size:13px}
.fdone{text-align:center;font-size:18px;padding:40px 0}
.cwishes{display:flex;flex-direction:column;gap:12px}
.wlist{flex:1;overflow:auto;font-size:14px;text-align:left}
.wlist div{padding:8px 0;border-bottom:1px solid rgba(127,127,127,.25)}
.wlist b{display:block}
#lb{position:fixed;inset:0;background:rgba(0,0,0,.92);display:none;align-items:center;justify-content:center;z-index:100}
#lb.on{display:flex}#lb img{max-width:96vw;max-height:92vh;cursor:pointer}
.anim .sec:not(.play) .blk[data-anim]{opacity:0}
.sec.play .blk[data-anim]{animation:var(--k) var(--dur,1s) cubic-bezier(.2,.7,.2,1) both}
.blk[data-anim=fade]{--k:k-fade}.blk[data-anim=up]{--k:k-up}.blk[data-anim=down]{--k:k-down}.blk[data-anim=left]{--k:k-left}
.blk[data-anim=right]{--k:k-right}.blk[data-anim=zoom]{--k:k-zoom}.blk[data-anim=blur]{--k:k-blur}
@keyframes k-fade{from{opacity:0}}
@keyframes k-up{from{opacity:0;translate:0 40px}}
@keyframes k-down{from{opacity:0;translate:0 -40px}}
@keyframes k-left{from{opacity:0;translate:-50px 0}}
@keyframes k-right{from{opacity:0;translate:50px 0}}
@keyframes k-zoom{from{opacity:0;scale:.7}}
@keyframes k-blur{from{opacity:0;filter:blur(12px)}}
.blk[data-anim=draw]{--k:k-draw}.blk[data-anim=stamp]{--k:k-stamp}.blk[data-anim=card]{--k:k-card}
.sec.play .blk[data-anim=draw]{animation-timing-function:cubic-bezier(.5,.1,.5,.9)}
.sec.play .blk[data-anim=stamp]{animation-timing-function:ease-out}
@keyframes k-draw{from{clip-path:inset(-50% 100% -50% -50%)}to{clip-path:inset(-50%)}}
@keyframes k-stamp{0%{opacity:0;scale:2.4;rotate:-14deg}45%{opacity:1;scale:.86;rotate:0deg}62%{scale:1.08}80%{scale:.97}100%{scale:1}}
@keyframes k-card{from{opacity:0;scale:1.7;rotate:4deg;filter:brightness(1.4)}}
.polaroid{rotate:-3deg}
.polaroid>*{background:#fff;padding:8px 8px 30px;box-shadow:0 10px 28px rgba(0,0,0,.28)}
.blk[data-anim=pop] .w{white-space:nowrap}.blk[data-anim=pop] .ch{display:inline-block}
.anim .sec:not(.play) .blk[data-anim=pop]{opacity:1}.anim .sec:not(.play) .blk[data-anim=pop] .ch{opacity:0}
.sec.play .blk[data-anim=pop]{animation:none}
.sec.play .blk[data-anim=pop] .ch{animation:k-pop calc(var(--dur,1s)*.7) cubic-bezier(.3,1.7,.55,1) both}
@keyframes k-pop{from{opacity:0;translate:0 .6em;scale:.2}}
`
    document.head.append(s)
  }

  // shrink: photos from phones are 3–10MB; resize to 2000px and re-encode so uploads stay under the 4MB server limit.
  // GIFs (animation) and non-images go as they are.
  async function shrink(file) {
    if (!/^image\/(jpeg|png|webp)$/.test(file.type) || file.size < 800e3) return file
    try {
      const img = await createImageBitmap(file), k = Math.min(1, 2000 / Math.max(img.width, img.height))
      const c = Object.assign(document.createElement('canvas'), { width: Math.round(img.width * k), height: Math.round(img.height * k) })
      c.getContext('2d').drawImage(img, 0, 0, c.width, c.height)
      const type = file.type === 'image/jpeg' ? 'image/jpeg' : 'image/webp' // webp keeps PNG transparency
      const out = await new Promise(r => c.toBlob(r, type, .85))
      return out && out.size < file.size ? out : file
    } catch { return file }
  }

  // upload sends one file to /api/upload; returns { url } or { error }
  async function upload(file) {
    const fd = new FormData(); fd.append('file', await shrink(file), file.name)
    try {
      const r = await fetch('/api/upload', { method: 'POST', body: fd }), j = await r.json().catch(() => ({}))
      return r.ok ? j : { error: j.error || (r.status === 413 ? 'File quá lớn (tối đa 4MB)' : 'Tải lên thất bại') }
    } catch { return { error: 'Mất kết nối, thử lại nhé' } }
  }

  window.Card = { W, FONTS: Object.keys(FONTS), render, ctx, fill, safeURL, safeLink, loadFonts, upload, splitChars }
})()
