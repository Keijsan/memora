// Drag-and-drop card editor. State = DOC (the card document) + selection; every change re-renders the canvas
// through Card.render (render.js) and autosaves. Panels are rebuilt from scratch: simple beats clever here.
(() => {
  const $ = s => document.querySelector(s)
  const h = (tag, props = {}, ...kids) => { const e = Object.assign(document.createElement(tag), props); e.append(...kids.filter(k => k != null && k !== false)); return e }
  const canvas = $('#canvas'), stage = $('#stage'), left = $('#left'), props = $('#props')
  let doc = DOC, sel = { s: 0, b: null }, zoom = 1, tab = 'sections', editing = false
  const W = Card.W
  const NAMES = { text: 'Văn bản', image: 'Hình ảnh', shape: 'Hình khối', countdown: 'Đếm ngược', calendar: 'Lịch cưới', map: 'Bản đồ', button: 'Nút bấm', qr: 'Mã QR mừng cưới', album: 'Album ảnh', video: 'Video YouTube', rsvp: 'Xác nhận tham dự', wishes: 'Sổ lời chúc' }
  const ICONS = { text: 'T', image: '🖼', shape: '◼', countdown: '⏱', calendar: '📅', map: '📍', button: '🔘', qr: '🎁', album: '🗂', video: '▶', rsvp: '✉', wishes: '💬' }
  const uid = () => 'b' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6)
  // a hand-made or emptied doc still needs one section and these fields for the editor to work
  if (!doc.sections?.length) doc.sections = [{ id: uid(), name: 'Phần 1', h: 700, bg: {}, blocks: [] }]
  doc.sections.forEach(s => { s.blocks ||= []; s.h ||= 600; s.bg ||= {} })

  // ---------- toast / history / save ----------
  let toastT
  function toast(msg) { const t = $('#toast'); t.textContent = msg; t.classList.add('on'); clearTimeout(toastT); toastT = setTimeout(() => t.classList.remove('on'), 3200) }

  const hist = [], fut = []
  function snapshot() { hist.push(JSON.stringify(doc)); if (hist.length > 100) hist.shift(); fut.length = 0; updUndo() }
  function updUndo() { $('#undo').disabled = !hist.length; $('#redo').disabled = !fut.length }
  function undo() { if (!hist.length) return; fut.push(JSON.stringify(doc)); doc = JSON.parse(hist.pop()); fixSel(); refresh(); updUndo() }
  function redo() { if (!fut.length) return; hist.push(JSON.stringify(doc)); doc = JSON.parse(fut.pop()); fixSel(); refresh(); updUndo() }
  function fixSel() { sel.s = Math.min(sel.s, doc.sections.length - 1); if (sel.b && !find(sel.b)) sel.b = null }

  // snapshot once per input focus, so typing a word is one undo step
  let typing = false
  document.addEventListener('focusin', e => { if (e.target.closest('#left,#props') && e.target.matches('input,textarea,select')) typing = false })
  function live(fn) { if (!typing) { snapshot(); typing = true } fn(); draw(); save() }
  function edit(fn) { snapshot(); fn(); refresh(); save() }

  // autosave: debounced, one PUT at a time (so an older doc can never land after a newer one).
  // dirty = there are edits the server hasn't confirmed; it drives the leave-page warning.
  let saveT, dirty = false, saving = null
  function save() { dirty = true; $('#status').textContent = 'Đang lưu…'; clearTimeout(saveT); saveT = setTimeout(flush, 600) }
  async function flush() {
    clearTimeout(saveT)
    while (saving) await saving
    if (!dirty) return true
    dirty = false
    let ok = false
    saving = (async () => {
      try {
        const r = await fetch('/api/cards/' + CARD.id, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ doc }) })
        if (r.ok) ok = true
        else toast((await r.json().catch(() => ({}))).error || 'Lưu thất bại')
      } catch { toast('Mất kết nối — chưa lưu được, sửa tiếp hoặc thử lại sau') }
    })()
    await saving; saving = null
    if (!ok) { dirty = true; $('#status').textContent = '⚠ Chưa lưu'; return false }
    if (dirty) return flush()
    $('#status').textContent = '✓ Đã lưu'
    return true
  }
  addEventListener('beforeunload', e => { if (dirty || saving) e.preventDefault() })

  // ---------- lookup ----------
  function find(id) {
    for (const [si, s] of doc.sections.entries()) {
      const bi = s.blocks.findIndex(b => b.id === id)
      if (bi >= 0) return { sec: s, si, b: s.blocks[bi], bi }
    }
  }
  const cur = () => doc.sections[sel.s] || doc.sections[0]
  const curBlock = () => sel.b && find(sel.b)?.b

  // ---------- canvas ----------
  function draw() {
    Card.render(canvas, doc, { mode: 'edit' })
    canvas.style.zoom = zoom
    canvas.append(h('div', { id: 'guide' }))
    canvas.querySelectorAll('.sec').forEach(s => {
      const i = +s.dataset.i
      s.classList.toggle('cur', i === sel.s)
      s.prepend(h('div', { className: 'slabel', textContent: `${i + 1}. ${doc.sections[i].name || 'Phần'}` }))
    })
    const b = curBlock()
    if (b) {
      const e = blockEl(b.id)
      if (e) { e.classList.add('sel'); e.append(h('div', { className: 'hd ' + (b.type === 'text' ? 'r' : 'br') })) }
    }
  }
  const blockEl = id => canvas.querySelector(`.blk[data-id="${CSS.escape(id)}"]`)
  function refresh() { draw(); renderLeft(); renderProps() }

  // phone: left tools and block props open as bottom sheets, one at a time
  const mobile = matchMedia('(max-width:760px)')
  const sheet = v => { if (mobile.matches) document.body.dataset.sheet = v }
  $('#sheetx').onclick = () => sheet('')

  function select(si, id) {
    sel = { s: si, b: id }
    sheet(id ? 'props' : '')
    refresh()
  }

  canvas.addEventListener('pointerdown', e => {
    if (editing || e.button !== 0) return
    const secEl = e.target.closest('.sec')
    if (!secEl) return
    const si = +secEl.dataset.i, blk = e.target.closest('.blk'), handle = e.target.closest('.hd')
    if (!blk) { if (sel.s !== si || sel.b) select(si, null); return }
    const id = blk.dataset.id
    if (sel.b !== id) select(si, id)
    const f = find(id), b = f.b, el = blockEl(id)
    const st = { x: e.clientX, y: e.clientY, bx: b.x, by: b.y, bw: b.w, bh: b.h }
    let moved = false
    e.preventDefault()
    const move = ev => {
      const dx = (ev.clientX - st.x) / zoom, dy = (ev.clientY - st.y) / zoom
      if (!moved && Math.abs(dx) + Math.abs(dy) < 3) return
      if (!moved) { snapshot(); moved = true }
      if (handle) {
        b.w = Math.max(10, Math.round(st.bw + dx)); el.style.width = b.w + 'px'
        if (b.type !== 'text') { b.h = Math.max(1, Math.round(st.bh + dy)); el.style.height = b.h + 'px' }
      } else {
        let nx = Math.round(st.bx + dx)
        const snap = Math.abs(nx + b.w / 2 - W / 2) < 5
        if (snap) nx = Math.round((W - b.w) / 2)
        $('#guide').style.display = snap ? 'block' : 'none'
        b.x = nx; b.y = Math.round(st.by + dy)
        el.style.left = b.x + 'px'; el.style.top = b.y + 'px'
      }
    }
    const up = () => {
      removeEventListener('pointermove', move); removeEventListener('pointerup', up); removeEventListener('pointercancel', up)
      if (!moved) return
      if (!handle) crossSection(id)
      refresh(); save()
    }
    addEventListener('pointermove', move); addEventListener('pointerup', up); addEventListener('pointercancel', up)
  })

  // a block dragged past a section edge moves into the neighbouring section
  function crossSection(id) {
    let f = find(id)
    const mid = () => f.b.y + (f.b.type === 'text' ? 20 : f.b.h / 2)
    while (mid() < 0 && f.si > 0) {
      f.sec.blocks.splice(f.bi, 1); const p = doc.sections[f.si - 1]; f.b.y += p.h; p.blocks.push(f.b); f = find(id)
    }
    while (mid() > f.sec.h && f.si < doc.sections.length - 1) {
      f.sec.blocks.splice(f.bi, 1); f.b.y -= f.sec.h; doc.sections[f.si + 1].blocks.push(f.b); f = find(id)
    }
    sel.s = f.si
  }

  canvas.addEventListener('dblclick', e => {
    const blk = e.target.closest('.blk-text')
    if (!blk || editing) return // double-clicking a word while editing would reset the typed text
    const f = find(blk.dataset.id), t = blk.querySelector('.t')
    editing = true
    t.textContent = f.b.text
    t.contentEditable = 'plaintext-only'
    t.focus()
    getSelection().selectAllChildren(t)
    t.onkeydown = ev => { if (ev.key === 'Escape') t.blur(); ev.stopPropagation() }
    t.onblur = () => {
      editing = false
      if (t.innerText !== f.b.text) { snapshot(); f.b.text = t.innerText.replace(/\n$/, ''); save() }
      refresh()
    }
  })

  document.addEventListener('keydown', e => {
    if (editing || e.target.matches('input,textarea,select,[contenteditable]')) return
    const mod = e.ctrlKey || e.metaKey, b = curBlock()
    if (mod && e.key.toLowerCase() === 'z') { e.preventDefault(); e.shiftKey ? redo() : undo() }
    else if (mod && e.key.toLowerCase() === 'y') { e.preventDefault(); redo() }
    else if (mod && e.key.toLowerCase() === 'd' && b) { e.preventDefault(); duplicate() }
    else if ((e.key === 'Delete' || e.key === 'Backspace') && b) { e.preventDefault(); removeBlock() }
    else if (e.key === 'Escape') select(sel.s, null)
    else if (b && e.key.startsWith('Arrow')) {
      e.preventDefault(); const d = e.shiftKey ? 10 : 1
      edit(() => { if (e.key === 'ArrowLeft') b.x -= d; if (e.key === 'ArrowRight') b.x += d; if (e.key === 'ArrowUp') b.y -= d; if (e.key === 'ArrowDown') b.y += d })
    }
  })

  // ---------- block ops ----------
  const DEFAULTS = {
    image: { w: 300, h: 300, src: '', fit: 'cover', radius: 0 },
    shape: { w: 200, h: 120, shape: 'rect', radius: 0 },
    countdown: { w: 350, h: 110 }, calendar: { w: 330, h: 380 }, map: { w: 350, h: 240 },
    button: { w: 200, h: 46, label: 'Bấm vào đây', href: '' }, qr: { w: 300, h: 360 },
    album: { w: 370, h: 500, images: [], cols: 3, gap: 4 }, video: { w: 350, h: 200, url: '' },
    rsvp: { w: 340, h: 500 }, wishes: { w: 340, h: 480 },
  }
  const GATE = { album: 'album', video: 'youtube' }

  function addBlock(type, extra = {}) {
    if (GATE[type] && !PLAN.can[GATE[type]]) return toast(`${NAMES[type]} cần gói Basic trở lên`)
    const t = doc.theme || {}
    const b = { id: uid(), type, x: 0, y: 0, w: 300, h: 0, color: t.text, accent: t.accent, fill: t.accent, anim: { in: 'up', d: 0 }, ...DEFAULTS[type], ...extra }
    if (type === 'text') Object.assign(b, { font: t.font2, size: 16, align: 'center', color: t.text, ...extra })
    const sec = cur(), secEl = canvas.querySelector(`.sec[data-i="${sel.s}"]`)
    const r = secEl.getBoundingClientRect(), sr = stage.getBoundingClientRect()
    const hh = b.type === 'text' ? 40 : b.h
    b.x = Math.round((W - b.w) / 2)
    b.y = Math.round(Math.min(Math.max(((sr.top + sr.height / 2) - r.top) / zoom - hh / 2, 10), sec.h - hh - 10))
    b.z = Math.max(1, ...sec.blocks.map(x => x.z || 1)) + 1
    edit(() => sec.blocks.push(b))
    select(sel.s, b.id)
  }
  function removeBlock() { const f = find(sel.b); if (!f) return; edit(() => f.sec.blocks.splice(f.bi, 1)); sel.b = null; refresh() }
  function duplicate() {
    const f = find(sel.b); if (!f) return
    const c = { ...structuredClone(f.b), id: uid(), x: f.b.x + 12, y: f.b.y + 12 }
    edit(() => f.sec.blocks.push(c)); select(f.si, c.id)
  }

  async function upload(file, accept = 'image') {
    if (!file) return
    toast('Đang tải ' + file.name + '…')
    const j = await Card.upload(file)
    if (j.error) { toast(j.error); return }
    toast('Đã tải lên ✓')
    return j.url
  }
  function uploader(label, accept, multiple, cb) {
    const inp = h('input', { type: 'file', accept, multiple })
    inp.onchange = async () => { const urls = []; for (const f of inp.files) { const u = await upload(f); if (u) urls.push(u) } inp.value = ''; if (urls.length) cb(urls) }
    return h('label', { className: 'upl' }, label, inp)
  }

  // ---------- form helpers ----------
  const fieldRow = (label, ...inputs) => h('div', { className: 'f' }, label ? h('label', { textContent: label }) : null, ...inputs)
  function inText(obj, key, { area, placeholder, onSet } = {}) {
    const e = h(area ? 'textarea' : 'input', { value: obj[key] ?? '', placeholder: placeholder || '' })
    e.oninput = () => live(() => { obj[key] = e.value; onSet?.() })
    return e
  }
  function inNum(obj, key, { min, max, step = 1, def = 0 } = {}) {
    const e = h('input', { type: 'number', value: obj[key] ?? def, step })
    if (min != null) e.min = min
    if (max != null) e.max = max
    e.oninput = () => { if (e.value !== '') live(() => obj[key] = +e.value) }
    return e
  }
  function inColor(obj, key, def = '#000000') {
    const v = /^#[0-9a-f]{6}$/i.test(obj[key] || '') ? obj[key] : def
    const e = h('input', { type: 'color', value: v })
    e.oninput = () => live(() => obj[key] = e.value)
    return e
  }
  // def: the value the renderer uses when the field is unset, so the dropdown shows what you see
  function inSelect(obj, key, options, onSet, def = '') {
    const e = h('select')
    for (const [v, l] of options) e.append(new Option(l, v, false, String(obj[key] ?? def) === String(v)))
    e.onchange = () => { edit(() => { obj[key] = e.value; onSet?.() }) }
    return e
  }
  function inCheck(obj, key, label, def = false) {
    const c = h('input', { type: 'checkbox', checked: obj[key] ?? def })
    c.onchange = () => edit(() => obj[key] = c.checked)
    return h('label', { className: 'chk' }, c, label)
  }
  function seg(obj, key, options) {
    const s = h('div', { className: 'seg' })
    for (const [v, l] of options) {
      const b = h('button', { textContent: l, className: obj[key] === v ? 'on' : '' })
      b.onclick = () => edit(() => obj[key] = v)
      s.append(b)
    }
    return s
  }
  const fontOptions = () => Card.FONTS.map(f => [f, f])

  // ---------- left panel ----------
  function renderLeft() {
    document.querySelectorAll('#rail button').forEach(b => b.classList.toggle('on', b.dataset.tab === tab))
    left.replaceChildren(...(LEFT[tab]?.() || []))
  }
  $('#rail').onclick = e => {
    const b = e.target.closest('button'); if (!b) return
    sheet(tab === b.dataset.tab && document.body.dataset.sheet === 'left' ? '' : 'left')
    tab = b.dataset.tab; renderLeft()
  }

  function scrollToSection(i) { canvas.querySelector(`.sec[data-i="${i}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'start' }) }

  const LEFT = {
    sections() {
      const list = h('div', { className: 'list' })
      doc.sections.forEach((s, i) => {
        const ib = (t, title, fn) => h('button', { className: 'ib', textContent: t, title, onclick: ev => { ev.stopPropagation(); fn() } })
        const head = h('div', { className: 'shead', onclick: () => { select(i, null); scrollToSection(i) } },
          h('span', { textContent: `${i + 1}. ${s.name || 'Phần'}` }),
          ib('↑', 'Lên', () => moveSection(i, -1)), ib('↓', 'Xuống', () => moveSection(i, 1)),
          ib(s.hidden ? '🙈' : '👁', s.hidden ? 'Hiện' : 'Ẩn', () => edit(() => s.hidden = !s.hidden)),
          ib('✕', 'Xoá phần', () => { if (doc.sections.length > 1 && confirm(`Xoá phần "${s.name}"?`)) { edit(() => doc.sections.splice(i, 1)); select(Math.max(0, i - 1), null) } }))
        const item = h('div', { className: 'sitem' + (i === sel.s ? ' cur' : '') }, head)
        if (i === sel.s) {
          const layers = h('div', { className: 'layers' })
          for (const b of [...s.blocks].sort((a, c) => (c.z || 1) - (a.z || 1))) {
            const label = b.type === 'text' ? Card.fill(b.text, Card.ctx(doc)).split('\n')[0].slice(0, 32) || 'Văn bản' : NAMES[b.type]
            layers.append(h('div', { className: 'layer' + (b.id === sel.b ? ' on' : ''), textContent: (ICONS[b.type] || '') + '  ' + label, onclick: () => select(i, b.id) }))
          }
          item.append(layers)
        }
        list.append(item)
      })
      return [h('h2', { textContent: 'Các phần của thiệp' }), h('p', { className: 'hint', textContent: 'Bấm một phần để chọn, bấm khối để sửa. Kéo khối qua mép để chuyển sang phần khác.' }), list,
        h('div', { className: 'btns' }, h('button', { className: 'btn pri', textContent: '+ Thêm phần mới', onclick: () => addSection() }))]
    },
    info() {
      const i = doc.info ||= {}
      const F = [['groom', 'Tên gọi chú rể'], ['bride', 'Tên gọi cô dâu'], ['groomFull', 'Họ tên chú rể'], ['brideFull', 'Họ tên cô dâu'],
        ['groomFather', 'Bố chú rể'], ['groomMother', 'Mẹ chú rể'], ['brideFather', 'Bố cô dâu'], ['brideMother', 'Mẹ cô dâu'],
        ['venue', 'Nơi tổ chức'], ['address', 'Địa chỉ'], ['mapUrl', 'Link Google Maps (không bắt buộc)']]
      const date = h('input', { type: 'datetime-local', value: i.date || '' })
      date.oninput = () => live(() => i.date = date.value)
      return [h('h2', { textContent: 'Thông tin cưới' }),
        h('p', { className: 'hint', textContent: 'Nhập một lần — mọi chữ có {{groom}}, {{bride}}, {{date}}, {{venue}}… trên thiệp tự cập nhật theo. Lịch, đếm ngược và bản đồ cũng dùng thông tin này.' }),
        fieldRow('Ngày giờ cưới', date), ...F.map(([k, l]) => fieldRow(l, inText(i, k))),
        h('div', { className: 'note', textContent: 'Biến dùng được trong chữ: {{guestName}} {{groom}} {{bride}} {{groomFull}} {{brideFull}} {{groomFather}} {{groomMother}} {{brideFather}} {{brideMother}} {{date}} {{dateDot}} {{time}} {{weekday}} {{month}} {{venue}} {{address}}' })]
    },
    text() {
      const t = doc.theme || {}
      const P = [
        ['Tiêu đề', { text: 'Tiêu đề', size: 40, font: t.font, color: t.accent, italic: true }],
        ['Tiêu đề phụ', { text: 'Tiêu đề phụ', size: 24, font: t.font }],
        ['Đoạn văn', { text: 'Nhập nội dung của bạn ở đây', size: 15, lh: 1.6 }],
        ['CHỮ NHỎ GIÃN CÁCH', { text: 'SAVE THE DATE', size: 12, ls: 5, weight: 600, color: t.accent }],
        ['Tên khách mời tự động', { text: '{{guestName}}', size: 26, font: t.font }],
        ['Tên cô dâu & chú rể', { text: '{{groom}} & {{bride}}', size: 36, font: t.font }],
        ['Ngày cưới', { text: '{{date}}', size: 18, ls: 3 }],
      ]
      return [h('h2', { textContent: 'Văn bản' }), h('p', { className: 'hint', textContent: 'Bấm để thêm vào phần đang chọn. Nhấp đúp vào chữ trên thiệp để sửa trực tiếp.' }),
        ...P.map(([l, p]) => {
          const b = h('button', { className: 'preset', textContent: l, onclick: () => addBlock('text', p) })
          b.style.fontFamily = `'${p.font || t.font2}'`; b.style.fontSize = Math.min(p.size, 26) + 'px'; if (p.italic) b.style.fontStyle = 'italic'
          return b
        })]
    },
    widgets() {
      const tile = (icon, label, fn, gate) => h('button', { className: 'tile', onclick: fn }, h('i', { textContent: icon }), label, gate && !PLAN.can[gate] ? h('span', { className: 'crown', textContent: '👑' }) : null)
      const img = uploader('🖼  Tải ảnh lên thiệp', 'image/*', false, ([u]) => addBlock('image', { src: u }))
      return [h('h2', { textContent: 'Tiện ích' }), h('p', { className: 'hint', textContent: 'Thêm khối vào phần đang chọn.' }), img,
        h('h3', { textContent: 'Hình khối' }),
        h('div', { className: 'grid2' },
          tile('◼', 'Chữ nhật', () => addBlock('shape', { shape: 'rect' })), tile('●', 'Hình tròn', () => addBlock('shape', { shape: 'circle', w: 150, h: 150 })),
          tile('—', 'Đường kẻ', () => addBlock('shape', { shape: 'rect', w: 200, h: 2 })), tile('▢', 'Khung viền', () => addBlock('shape', { shape: 'rect', fill: 'transparent', stroke: doc.theme?.accent, strokeW: 2, radius: 12 }))),
        h('h3', { textContent: 'Tiện ích thiệp' }),
        h('div', { className: 'grid2' },
          tile('⏱', 'Đếm ngược', () => addBlock('countdown')), tile('📅', 'Lịch cưới', () => addBlock('calendar')),
          tile('📍', 'Bản đồ', () => addBlock('map')), tile('🔘', 'Nút bấm', () => addBlock('button')),
          tile('🎁', 'Mã QR mừng', () => addBlock('qr')), tile('🗂', 'Album ảnh', () => addBlock('album'), 'album'),
          tile('▶', 'Video', () => addBlock('video'), 'youtube'), tile('✉', 'Xác nhận tham dự', () => addBlock('rsvp')),
          tile('💬', 'Sổ lời chúc', () => addBlock('wishes')))]
    },
    bg() {
      const s = cur(), t = doc.theme || {}
      s.bg ||= {}
      const sw = h('div', { className: 'swatches' })
      for (const c of [t.bg, t.accent, t.text, '#ffffff', '#fbf7f0', '#f3e9dc', '#f6dfe3', '#dfe7d6', '#d9e5ee', '#8e1b22', '#2d3a2e', '#15171f'].filter(Boolean)) {
        const b = h('button', { title: c }); b.style.background = c; b.onclick = () => edit(() => s.bg.color = c); sw.append(b)
      }
      return [h('h2', { textContent: 'Nền' }), h('p', { className: 'hint', textContent: `Áp dụng cho phần: ${sel.s + 1}. ${s.name}` }),
        h('h3', { textContent: 'Màu nền' }), sw, fieldRow('Màu tuỳ chỉnh', inColor(s.bg, 'color', '#ffffff')),
        h('h3', { textContent: 'Ảnh nền' }),
        Card.safeURL(s.bg.image) ? h('div', { className: 'thumbs' }, h('img', { src: s.bg.image, title: 'Bấm để bỏ ảnh nền', onclick: () => edit(() => delete s.bg.image) })) : null,
        uploader('Tải ảnh nền lên', 'image/*', false, ([u]) => edit(() => s.bg.image = u)),
        fieldRow('Cách phủ', inSelect(s.bg, 'size', [['cover', 'Phủ kín'], ['contain', 'Vừa khung'], ['auto', 'Lặp hoạ tiết']])),
        h('div', { className: 'btns' }, h('button', { className: 'btn', textContent: 'Áp dụng nền này cho cả thiệp', onclick: () => edit(() => doc.sections.forEach(x => x.bg = { ...s.bg })) }))]
    },
    music() {
      const st = doc.settings ||= {}
      const out = [h('h2', { textContent: 'Nhạc nền' }), h('p', { className: 'hint', textContent: 'Phát khi khách mở thiệp, có nút bật/tắt ở góc trên.' })]
      if (Card.safeURL(st.music)) {
        out.push(h('audio', { src: st.music, controls: true, style: 'width:100%' }), h('div', { className: 'btns' }, h('button', { className: 'btn danger', textContent: 'Bỏ nhạc nền', onclick: () => edit(() => st.music = '') })))
      }
      if (!PLAN.can.music) out.push(h('div', { className: 'note', textContent: '👑 Dùng nhạc riêng cần gói Basic trở lên.' }))
      else out.push(uploader('♫  Tải file MP3 lên', 'audio/mpeg', false, ([u]) => edit(() => st.music = u)))
      return out
    },
    effects() {
      const st = doc.settings ||= {}
      return [h('h2', { textContent: 'Hiệu ứng' }), h('p', { className: 'hint', textContent: 'Ấn tượng khi khách mở thiệp, và hiệu ứng rơi trên nền.' }),
        fieldRow('Hiệu ứng mở thiệp', inSelect(st, 'opening', [['envelope', 'Phong bì & con dấu'], ['curtain', 'Kéo rèm'], ['circle', 'Mở lộ hình tròn'], ['none', 'Không có']], null, 'none')),
        fieldRow('Hiệu ứng rơi', inSelect(st, 'falling', [['none', 'Tắt'], ['petals', 'Cánh hoa'], ['hearts', 'Trái tim'], ['snow', 'Tuyết'], ['leaves', 'Lá'], ['fireflies', 'Đom đóm lấp lánh']])),
        inCheck(st, 'vintage', 'Lớp phim cổ điển (hạt nhiễu + tối viền)', false),
        h('h3', { textContent: 'Hiệu ứng từng khối' }),
        h('div', { className: 'note', textContent: 'Chọn một khối trên thiệp → mục “Hoạt ảnh” ở bảng bên phải.' }),
        h('div', { className: 'btns' }, h('button', { className: 'btn', textContent: '▶ Xem cả thiệp', onclick: () => open('/c/' + CARD.slug, '_blank') }))]
    },
    settings() {
      const st = doc.settings ||= {}, t = doc.theme ||= {}
      return [h('h2', { textContent: 'Trang khách xem' }), h('p', { className: 'hint', textContent: 'Những gì bày quanh tấm thiệp khi khách mở link.' }),
        h('h3', { textContent: 'Cách xem thiệp' }), seg(st, 'view', [['scroll', 'Cuộn'], ['slides', 'Trình chiếu']]),
        h('h3', { textContent: 'Lời chúc & tương tác' }),
        inCheck(st, 'floatWishes', 'Bong bóng lời chúc trôi trên thiệp', true),
        inCheck(st, 'wishBar', 'Ô “Gửi lời chúc…” ở thanh dưới', true),
        inCheck(st, 'heart', 'Nút thả tim', true),
        h('h3', { textContent: 'Màu chủ đề' }),
        h('div', { className: 'row' }, fieldRow('Nền', inColor(t, 'bg', '#ffffff')), fieldRow('Chữ', inColor(t, 'text', '#333333')), fieldRow('Nhấn', inColor(t, 'accent', '#a8834b'))),
        fieldRow('Phông tiêu đề (cho khối mới)', inSelect(t, 'font', fontOptions())),
        fieldRow('Phông nội dung', inSelect(t, 'font2', fontOptions()))]
    },
  }

  function moveSection(i, d) {
    const j = i + d
    if (j < 0 || j >= doc.sections.length) return
    edit(() => { const [s] = doc.sections.splice(i, 1); doc.sections.splice(j, 0, s) })
    select(j, null)
  }
  function addSection() {
    const i = sel.s + 1
    edit(() => doc.sections.splice(i, 0, { id: uid(), name: 'Phần mới', h: 600, bg: { color: doc.theme?.bg || '#ffffff' }, blocks: [] }))
    select(i, null); scrollToSection(i)
  }

  // ---------- right panel ----------
  function renderProps() {
    const b = curBlock()
    props.replaceChildren(...(b ? blockProps(b) : sectionProps(cur(), sel.s)))
  }

  function sectionProps(s, i) {
    s.bg ||= {}
    return [h('h2', { textContent: 'Phần ' + (i + 1) }), h('p', { className: 'hint', textContent: 'Bấm vào một khối trên thiệp để chỉnh riêng nó.' }),
      fieldRow('Tên phần', inText(s, 'name', { onSet: () => renderLeft() })),
      fieldRow('Chiều cao (px)', inNum(s, 'h', { min: 100, max: 3000, step: 10 })),
      fieldRow('Màu nền', inColor(s.bg, 'color', '#ffffff')),
      h('div', { className: 'btns' },
        h('button', { className: 'btn', textContent: '↑ Lên', onclick: () => moveSection(i, -1) }),
        h('button', { className: 'btn', textContent: '↓ Xuống', onclick: () => moveSection(i, 1) }),
        h('button', { className: 'btn', textContent: '⧉ Nhân bản', onclick: () => { const c = structuredClone(s); c.id = uid(); c.blocks.forEach(b => b.id = uid()); edit(() => doc.sections.splice(i + 1, 0, c)); select(i + 1, null) } }),
        h('button', { className: 'btn', textContent: s.hidden ? '👁 Hiện' : '🙈 Ẩn', onclick: () => edit(() => s.hidden = !s.hidden) })),
      h('h3', { textContent: 'Cả thiệp' }),
      h('div', { className: 'grid2' },
        ...[['✎', 'Thông tin cưới', 'info'], ['◐', 'Nền', 'bg'], ['✦', 'Hiệu ứng', 'effects'], ['♫', 'Nhạc nền', 'music'], ['⚙', 'Trang khách', 'settings']]
          .map(([i2, l, t]) => h('button', { className: 'tile', onclick: () => { tab = t; sheet('left'); renderLeft() } }, h('i', { textContent: i2 }), l)))]
  }

  let ptab = 'content'
  function blockProps(b) {
    const f = find(b.id)
    const tabs = h('div', { className: 'tabs' })
    for (const [k, l] of [['content', 'Nội dung'], ['style', 'Kiểu'], ['layout', 'Bố cục'], ['anim', 'Hoạt ảnh']]) {
      tabs.append(h('button', { textContent: l, className: ptab === k ? 'on' : '', onclick: () => { ptab = k; renderProps() } }))
    }
    const actions = h('div', { className: 'btns' },
      h('button', { className: 'btn', textContent: '⧉ Nhân bản', title: 'Ctrl+D', onclick: duplicate }),
      h('button', { className: 'btn', textContent: '⬆ Lên trên', onclick: () => edit(() => b.z = (b.z || 1) + 1) }),
      h('button', { className: 'btn', textContent: '⬇ Xuống dưới', onclick: () => edit(() => b.z = Math.max(0, (b.z || 1) - 1)) }),
      h('button', { className: 'btn danger', textContent: '🗑 Xoá', title: 'Delete', onclick: removeBlock }))
    const body = { content: contentProps, style: styleProps, layout: layoutProps, anim: animProps }[ptab](b, f)
    return [h('h2', { textContent: NAMES[b.type] }), h('p', { className: 'hint', textContent: `Thuộc phần ${f.si + 1}. ${f.sec.name}` }), actions, tabs, ...body]
  }

  function linkField(b) {
    if (!PLAN.can.links) return h('div', { className: 'note', textContent: '👑 Gắn liên kết cần gói Basic trở lên.' })
    return fieldRow('Gắn liên kết khi bấm vào', inText(b, 'link', { placeholder: 'https://… hoặc tel:09…' }))
  }

  function contentProps(b) {
    const C = {
      text: () => [fieldRow('Chữ — gõ {{guestName}} để hiện tên từng khách', inText(b, 'text', { area: true })), linkField(b)],
      image: () => [Card.safeURL(b.src) ? h('div', { className: 'thumbs', style: 'grid-template-columns:1fr' }, h('img', { src: b.src, style: 'aspect-ratio:auto;max-height:180px;object-fit:contain' })) : null,
        uploader(b.src ? 'Thay ảnh khác' : 'Tải ảnh lên', 'image/*', false, ([u]) => edit(() => b.src = u)), linkField(b)],
      button: () => [fieldRow('Chữ trên nút', inText(b, 'label')),
        fieldRow('Liên kết (https://…, tel:…, mailto:…)', PLAN.can.links ? inText(b, 'href') : h('div', { className: 'note', textContent: '👑 Cần gói Basic trở lên.' }))],
      album: () => {
        b.images ||= []
        return [h('p', { className: 'hint', textContent: `${b.images.length} ảnh — bấm vào ảnh để bỏ.` }),
          h('div', { className: 'thumbs' }, ...b.images.map((u, i) => h('img', { src: u, onclick: () => edit(() => b.images.splice(i, 1)) }))),
          PLAN.can.album ? uploader('+ Thêm ảnh (chọn nhiều)', 'image/*', true, urls => edit(() => b.images.push(...urls)))
            : h('div', { className: 'note', textContent: '👑 Album ảnh cần gói Basic trở lên.' }),
          h('div', { className: 'row' }, fieldRow('Số cột', inNum(b, 'cols', { min: 1, max: 4, def: 3 })), fieldRow('Khoảng cách', inNum(b, 'gap', { min: 0, max: 30, def: 4 })))]
      },
      video: () => [fieldRow('Link YouTube', inText(b, 'url', { placeholder: 'https://youtu.be/…' }))],
      map: () => [h('div', { className: 'note', textContent: 'Bản đồ lấy địa chỉ và link Google Maps ở mục Thông tin cưới.' }), h('button', { className: 'btn', textContent: '✎ Mở Thông tin cưới', onclick: () => { tab = 'info'; sheet('left'); renderLeft() } })],
      qr: () => [h('div', { className: 'note', textContent: 'Mã QR lấy tài khoản ngân hàng ở trang Quản lý › Mừng cưới QR (tối đa 4 tài khoản).' }), h('a', { className: 'btn', href: `/dashboard/invitations/${CARD.id}?tab=qr`, textContent: 'Cài tài khoản nhận mừng' })],
      countdown: () => [h('div', { className: 'note', textContent: 'Đếm ngược tới ngày giờ cưới ở mục Thông tin cưới.' })],
      calendar: () => [h('div', { className: 'note', textContent: 'Lịch hiện tháng của ngày cưới, đánh dấu tim vào ngày cưới.' })],
      rsvp: () => [h('div', { className: 'note', textContent: 'Khách gửi xác nhận tham dự; xem ở Quản lý thiệp hoặc mục Xác nhận tham dự.' })],
      wishes: () => [h('div', { className: 'note', textContent: 'Khách gửi lời chúc ngay trên thiệp; bạn ẩn/xoá được ở trang Lời chúc.' })],
      shape: () => [h('div', { className: 'note', textContent: 'Đổi màu, bo góc ở tab Kiểu.' }), linkField(b)],
    }
    return (C[b.type] || (() => []))()
  }

  function styleProps(b) {
    const align = h('div', { className: 'seg' })
    for (const [v, l] of [['left', '⯇ Trái'], ['center', 'Giữa'], ['right', 'Phải ⯈']]) align.append(h('button', { textContent: l, className: (b.align || 'center') === v ? 'on' : '', onclick: () => edit(() => b.align = v) }))
    const S = {
      text: () => [fieldRow('Phông chữ', inSelect(b, 'font', fontOptions())),
        h('div', { className: 'row' }, fieldRow('Cỡ chữ', inNum(b, 'size', { min: 6, max: 200, def: 16 })), fieldRow('Độ đậm', inSelect(b, 'weight', [[300, 'Mảnh'], [400, 'Thường'], [600, 'Đậm vừa'], [700, 'Đậm']], null, 400))),
        fieldRow('Màu chữ', inColor(b, 'color', '#333333')), fieldRow('Căn lề', align),
        h('div', { className: 'row' }, fieldRow('Giãn chữ', inNum(b, 'ls', { min: -5, max: 30, step: .5 })), fieldRow('Giãn dòng', inNum(b, 'lh', { min: .8, max: 3, step: .1, def: 1.35 }))),
        inCheck(b, 'italic', 'Nghiêng'), inCheck(b, 'upper', 'VIẾT HOA'), inCheck(b, 'shadow', 'Đổ bóng chữ')],
      image: () => [fieldRow('Cách hiển thị', inSelect(b, 'fit', [['cover', 'Cắt vừa khung'], ['contain', 'Hiện đủ ảnh']])), fieldRow('Bo góc', inNum(b, 'radius', { min: 0, max: 400 })), inCheck(b, 'arch', 'Khung vòm (bo tròn phía trên)')],
      shape: () => [fieldRow('Hình', inSelect(b, 'shape', [['rect', 'Chữ nhật'], ['circle', 'Tròn']])),
        fieldRow('Màu nền', h('div', { className: 'row' }, inColor(b, 'fill', '#cccccc'), h('button', { className: 'btn', textContent: 'Trong suốt', onclick: () => edit(() => b.fill = 'transparent') }))),
        fieldRow('Bo góc', inNum(b, 'radius', { min: 0, max: 400 })), inCheck(b, 'arch', 'Khung vòm (bo tròn phía trên)'),
        h('div', { className: 'row' }, fieldRow('Màu viền', inColor(b, 'stroke', '#000000')), fieldRow('Độ dày viền', inNum(b, 'strokeW', { min: 0, max: 20 }))),
        h('button', { className: 'btn', textContent: 'Bỏ viền', onclick: () => edit(() => delete b.stroke) })],
      button: () => [h('div', { className: 'row' }, fieldRow('Màu nút', inColor(b, 'bg', '#a8834b')), fieldRow('Màu chữ', inColor(b, 'color', '#ffffff'))), fieldRow('Bo góc', inNum(b, 'radius', { min: 0, max: 999, def: 999 }))],
    }
    const colors = () => [h('div', { className: 'row' }, fieldRow('Màu chữ', inColor(b, 'color', '#333333')), fieldRow('Màu nhấn', inColor(b, 'accent', '#a8834b')))]
    return (S[b.type] || colors)()
  }

  function layoutProps(b) {
    const center = h('button', { className: 'btn', textContent: '⇔ Căn giữa ngang', onclick: () => edit(() => b.x = Math.round((W - b.w) / 2)) })
    const full = h('button', { className: 'btn', textContent: '↔ Tràn ngang', onclick: () => edit(() => { b.x = 0; b.w = W }) })
    const op = h('input', { type: 'range', min: 0, max: 1, step: .05, value: b.o ?? 1 })
    op.oninput = () => live(() => b.o = +op.value)
    return [h('div', { className: 'btns' }, center, full),
      h('div', { className: 'row' }, fieldRow('X', inNum(b, 'x')), fieldRow('Y', inNum(b, 'y'))),
      h('div', { className: 'row' }, fieldRow('Rộng', inNum(b, 'w', { min: 1 })), b.type === 'text' ? fieldRow('Cao', h('input', { value: 'tự động', disabled: true })) : fieldRow('Cao', inNum(b, 'h', { min: 1 }))),
      h('div', { className: 'row' }, fieldRow('Xoay (°)', inNum(b, 'r', { min: -180, max: 180 })), fieldRow('Lớp', inNum(b, 'z', { min: 0, max: 999, def: 1 }))),
      fieldRow('Độ đục', op)]
  }

  function animProps(b) {
    b.anim ||= { in: 'none', d: 0 }
    const tryBtn = h('button', { className: 'btn pri', textContent: '▶ Xem thử', onclick: () => {
      const e = blockEl(b.id); if (!e || !b.anim.in || b.anim.in === 'none') return
      const sec = e.closest('.sec')
      e.dataset.anim = b.anim.in; e.style.setProperty('--dur', { slow: '1.6s', fast: '.5s' }[b.anim.s] || '1s')
      if (b.anim.in === 'pop') Card.splitChars(e.firstChild) // redrawn below, so the spans never reach inline editing
      sec.classList.remove('play'); void sec.offsetWidth; sec.classList.add('play')
      setTimeout(() => editing || draw(), 1800) // redrawing would drop an inline edit in progress
    } })
    return [fieldRow('Hiệu ứng xuất hiện', inSelect(b.anim, 'in', [['none', 'Không'], ['fade', 'Mờ dần'], ['up', 'Trượt lên'], ['down', 'Trượt xuống'], ['left', 'Trượt từ trái'], ['right', 'Trượt từ phải'], ['zoom', 'Phóng to'], ['blur', 'Rõ dần'], ['pop', 'Chữ nảy từng ký tự'], ['draw', 'Hiện dần như đang viết'], ['stamp', 'Đóng dấu'], ['card', 'Ảnh thu thành thẻ (khung polaroid)']])),
      h('div', { className: 'row' }, fieldRow('Trễ (ms)', inNum(b.anim, 'd', { min: 0, max: 5000, step: 100 })), fieldRow('Tốc độ', inSelect(b.anim, 's', [['slow', 'Chậm'], ['normal', 'Vừa'], ['fast', 'Nhanh']], null, 'normal'))),
      tryBtn, h('p', { className: 'hint', style: 'margin-top:12px', textContent: 'Hiệu ứng chạy khi khách cuộn tới phần chứa khối này.' })]
  }

  // ---------- top bar ----------
  $('#undo').onclick = undo
  $('#redo').onclick = redo
  $('#preview').onclick = () => open('/c/' + CARD.slug + '?open=1', '_blank')
  let titleT
  $('#title').oninput = e => {
    clearTimeout(titleT)
    titleT = setTimeout(async () => {
      const r = await fetch('/api/cards/' + CARD.id, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ title: e.target.value }) })
      if (!r.ok) toast((await r.json()).error)
    }, 600)
  }
  $('#publish').onclick = async () => {
    if (CARD.published) return open('/c/' + CARD.slug, '_blank')
    if (!await flush()) return // never publish an older doc than what's on screen
    const r = await fetch(`/api/cards/${CARD.id}/publish`, { method: 'POST' }).catch(() => null)
    const j = r ? await r.json().catch(() => ({})) : {}
    if (!r?.ok) return toast(j.error || 'Xuất bản thất bại, thử lại nhé')
    CARD.published = true; $('#publish').textContent = 'Đã xuất bản ✓'
    toast('Đã xuất bản! Gửi link cho khách ở trang Quản lý & gửi khách.')
  }
  const setZoom = z => { zoom = Math.min(2, Math.max(.4, Math.round(z * 10) / 10)); $('#zval').textContent = Math.round(zoom * 100) + '%'; draw() }
  $('#zin').onclick = () => setZoom(zoom + .1)
  $('#zout').onclick = () => setZoom(zoom - .1)

  updUndo()
  if (mobile.matches) setZoom(Math.floor((innerWidth - 20) / W * 10) / 10) // fit width on phones
  else setZoom(Math.min(1.2, (stage.clientHeight - 80) / 760))
  refresh()
})()
