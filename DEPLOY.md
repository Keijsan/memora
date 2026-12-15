# Deploy Memora — Vercel + Neon (miễn phí)

| Thành phần | Ở đâu |
|---|---|
| Code | GitHub `Keijsan/memora` (private), nhánh `main` |
| Web | Vercel project `memora` → https://memora-eta-virid.vercel.app |
| Database | Neon Postgres, region Singapore (dùng chuỗi **pooled**, host có `-pooler`) |
| Ảnh / nhạc tải lên | Nằm trong database (bảng `uploads`) |

Vercel tự nhận diện dự án Go: nó build **thư mục gốc** (`package main`) thành một server và chạy với biến `PORT`.
Không cần `vercel.json` hay thư mục `api/`.

---

## Deploy hằng ngày

```sh
go vet ./... && go test ./...      # phải qua trước khi đẩy
git add -A && git commit -m "mô tả thay đổi"
git push                           # Vercel tự build + deploy bản production sau ~1–2 phút
```

Xem trạng thái và log:

```sh
vercel ls memora                                        # danh sách deploy, cột Status
vercel inspect memora-eta-virid.vercel.app --logs       # log build
vercel logs --deployment memora-eta-virid.vercel.app    # log khi chạy (lỗi 500…)
```

Quay về bản trước nếu bản mới lỗi: Vercel → project memora → **Deployments** → chọn bản cũ → **⋯ → Promote to Production**
(hoặc `vercel rollback`).

---

## Biến môi trường (Vercel → Settings → Environment Variables)

| Key | Giá trị | Ghi chú |
|---|---|---|
| `DATABASE_URL` | chuỗi Neon pooled `postgresql://…-pooler….neon.tech/neondb?sslmode=require` | dán trần, không nháy, không có `DATABASE_URL=` |
| `ADMIN_EMAILS` | email admin, cách nhau dấu phẩy | tài khoản có email này luôn ở gói cao nhất + vào được `/admin` |
| `TRUST_PROXY` | `1` | để lấy đúng IP người dùng cho giới hạn chống spam |

**Đổi biến xong phải deploy lại** mới có hiệu lực: Deployments → bản mới nhất → ⋯ → **Redeploy**.

---

## Thiết lập lần đầu (đã làm — chỉ cần khi dựng lại từ đầu / máy mới)

1. **Neon** (neon.tech) → New project → Postgres 17, region **AWS Asia Pacific (Singapore)**
   → **Connect** → bật **Connection pooling** → copy chuỗi kết nối.
2. **Máy local** — lưu chuỗi vào file `.env.neon` (đã nằm trong `.gitignore` và `.vercelignore`, không bao giờ commit):
   ```
   DATABASE_URL=postgresql://...
   ```
3. **GitHub SSH** (mỗi máy một lần):
   ```sh
   ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519        # Enter cho trống passphrase hoặc đặt tuỳ ý
   cat ~/.ssh/id_ed25519.pub                         # dán vào GitHub → Settings → SSH and GPG keys
   ssh -T git@github.com                             # phải thấy "Hi Keijsan!"
   git clone git@github.com:Keijsan/memora.git
   ```
4. **Vercel** → Add New → Project → Import `Keijsan/memora`
   → Framework Preset **Other**, các ô build để mặc định → thêm 3 biến môi trường ở bảng trên → **Deploy**.
5. Mở link `*.vercel.app` → **Đăng ký** bằng email trong `ADMIN_EMAILS` → vào `/admin` cấp gói cho người khác.
   Bảng database được tạo tự động ở request đầu tiên.
6. **Vercel CLI** (để xem log từ terminal):
   ```sh
   npm i -g vercel
   vercel login                       # xác nhận trên trình duyệt
   vercel link --yes --project memora # trong thư mục dự án; tạo .vercel/ và .env.local (đều bị gitignore)
   ```

---

## Chạy local

```sh
go run .                                     # SQLite ở data/app.db, http://localhost:8080
go run . -addr :8091                         # đổi cổng nếu 8080 bận
```

Chạy local nhưng nối thẳng database Neon (để thử trước khi push — **cẩn thận: đây là dữ liệu thật**):

```sh
export DATABASE_URL="$(sed -n 's/^DATABASE_URL=//p' .env.neon)"
go run . -addr :8091
```

Chuỗi Neon có ký tự `&` → **không** dùng `source .env.neon`; nếu gõ tay thì để trong nháy đơn `'...'`.

Test với Postgres thật (Docker):

```sh
docker run -d --rm --name pgtest -e POSTGRES_PASSWORD=test -e POSTGRES_DB=storycard -p 127.0.0.1:55432:5432 postgres:17-alpine
TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:55432/storycard?sslmode=disable' go test ./...
docker stop pgtest
```

---

## Sự cố đã gặp

| Triệu chứng | Nguyên nhân | Cách xử lý |
|---|---|---|
| Mọi trang `500 FUNCTION_INVOCATION_FAILED`, log: `fork/exec ./user-server: exec format error` | Thư mục gốc không phải `package main` → Vercel build ra file không chạy được | Giữ `main.go` ở gốc là `package main` có `func main()` |
| Trang `503 Hệ thống đang bảo trì` / log `DATABASE_URL chưa được đặt` | Thiếu biến môi trường | Thêm biến rồi **Redeploy** |
| Lỗi kết nối DB / quá nhiều kết nối | Dùng chuỗi Neon không pooled | Dùng chuỗi có `-pooler` |
| `parse error near '&'` khi chạy local | `source` file env chứa `&` | Dùng lệnh `export … sed` ở trên |
| Build báo lỗi phiên bản Go | `go.mod` yêu cầu Go 1.26 (thư viện bắt buộc) | Vercel tự tải bản trong `go.mod`; xem log build |

---

## Giới hạn bản miễn phí

- **Neon 0.5 GB** tính cả ảnh. Gần đầy → chuyển ảnh sang Vercel Blob / Cloudflare R2 (sửa `upload`/`serveUpload` trong `cards.go`).
- **Request tối đa 4.5 MB** trên Vercel → file tải lên tối đa 4 MB; trình duyệt tự nén ảnh, MP3 phải ≤ 4 MB.
- Neon ngủ khi không ai dùng → lần mở đầu chậm vài giây.
- Gói **Hobby** của Vercel dành cho dùng cá nhân/phi thương mại — khi bắt đầu thu tiền, kiểm tra lại điều khoản
  và cân nhắc Vercel Pro hoặc host khác (Render, Fly…; code chạy y nguyên vì chỉ cần `PORT` + `DATABASE_URL`).
- Bảo mật tài khoản: bật 2FA cho Vercel, GitHub, Neon.
