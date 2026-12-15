# Memora — thiệp cưới online (Go)

```sh
go run ./cmd/server -addr :8080   # local: SQLite ở data/app.db (tự tạo)
DATABASE_URL=postgres://… go run ./cmd/server   # hoặc chạy với Postgres/Neon
go test ./...
```

## Cấu trúc
- `cmd/server/main.go` — chạy như web server thường; `api/index.go` — entrypoint cho Vercel
- `main.go` — routes, auth (session cookie `sid`), render template; `Run()` / `Handler()`
- `db.go` — schema, chạy cả SQLite lẫn Postgres (câu SQL viết một lần với `?`)
- `security.go` — header bảo mật, giới hạn tốc độ (lưu trong DB)
- `admin.go` — màn /admin cấp gói
- `cards.go` — API thiệp (tạo/lưu/xuất bản/khách/upload) + trang công khai `/c/{slug}`
- `dash.go` — các trang dashboard
- `model.go` — gói dịch vụ, mẫu thiệp, `buildDoc` sinh thiệp mặc định
- `web/static/render.js` — bộ render dùng chung cho thiệp khách xem, editor và ảnh thu nhỏ
- `web/editor.html` + `web/static/editor.js` — editor kéo-thả kiểu Canva
- `web/card.html` — trang khách (mở phong bì, nhạc, hiệu ứng rơi, lời chúc, mừng cưới QR)
- `web/app.html` + `web/dash/*` — dashboard; `web/layout.html` + `web/pages/*` — trang marketing

## Thiệp = một tài liệu JSON
`{info, theme, settings, share, banks, sections:[{name, h, bg, blocks:[{type, x, y, w, h, …}]}]}`
trên khung rộng 390px. Loại khối: text, image, shape, countdown, calendar, map, button, qr,
album, video, rsvp, wishes. Chữ có thể chứa `{{groom}}`, `{{bride}}`, `{{date}}`, `{{guestName}}`…

## Gói & quản trị
Free / Basic / Premium định nghĩa trong `model.go` (`plans`). Chưa tích hợp thanh toán; nút gói trả phí
dẫn tới `contactURL` (đầu `main.go`).

Admin cấp gói cho người dùng ở màn **/admin** (mục "Quản trị tài khoản" trong menu dashboard).
Admin được chỉ định khi chạy server — không ai tự nâng mình thành admin qua web được:
```sh
ADMIN_EMAILS=admin@memora.test,ban@example.com ./storycard -addr :8080
```
Tài khoản admin luôn dùng quyền gói cao nhất (Premium), bất kể gói lưu trong database.

## Chưa làm
Thanh toán, thư viện sticker/nhạc, trợ lý AI, Video LED, đơn thiết kế riêng, đa ngôn ngữ.

## Deploy an toàn
- Chạy sau HTTPS (nginx/Caddy/ngrok). Cookie tự bật `Secure` khi proxy gửi `X-Forwarded-Proto: https`;
  nếu proxy không gửi header này thì đặt `SECURE_COOKIE=1`.
- Proxy chạy cùng máy (127.0.0.1) được tin tự động để lấy IP thật của khách từ `X-Forwarded-For`.
  Proxy ở máy/container khác: đặt `TRUST_PROXY=1` — và **chỉ** khi app không nhận kết nối trực tiếp từ internet.
- Chỉ mở cổng của proxy ra ngoài, không mở thẳng :8080.
- Ảnh/nhạc tải lên lưu trong database (bảng `uploads`) — sao lưu database là đủ.
- Kiểm tra lỗ hổng thư viện trước mỗi lần deploy: `go install golang.org/x/vuln/cmd/govulncheck@latest && govulncheck ./...`

## Deploy lên Vercel + Neon (miễn phí)
1. **Neon** (neon.tech) → tạo project, region Singapore → *Connection string* → bật **Pooled connection**
   → copy chuỗi dạng `postgresql://…-pooler….neon.tech/neondb?sslmode=require`.
2. Kiểm tra trên máy trước: `DATABASE_URL='<chuỗi trên>' go run ./cmd/server` → mở localhost:8080, đăng ký thử.
   Bảng được tạo tự động lần chạy đầu.
3. **Vercel**: `npm i -g vercel` → `vercel login` → trong thư mục dự án chạy `vercel` (lần đầu: tạo project, giữ mặc định).
4. Thêm biến môi trường (Production):
   ```sh
   vercel env add DATABASE_URL production     # dán chuỗi Neon
   vercel env add ADMIN_EMAILS production     # email admin, cách nhau dấu phẩy
   vercel env add TRUST_PROXY production      # nhập 1
   ```
5. `vercel --prod` → mở link `*.vercel.app`, đăng ký tài khoản bằng email admin ở bước 4.

Giới hạn bản miễn phí: Neon 0.5 GB (cả ảnh) · request tối đa 4.5 MB (trình duyệt tự nén ảnh, MP3 ≤ 4 MB)
· Neon ngủ khi không dùng nên lần mở đầu chậm 1–2 giây.

Tài khoản thử trên máy local: xem `local-accounts.md` (không đưa lên Git).
