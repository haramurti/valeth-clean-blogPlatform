package http

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

type memoryPosts struct {
	domain.PostUseCase
	posts map[int]domain.Post
}

func (m *memoryPosts) Fetch(string) ([]domain.Post, error) {
	var out []domain.Post
	for _, p := range m.posts {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b domain.Post) int { return int(b.ID) - int(a.ID) })
	return out, nil
}

func (m *memoryPosts) GetByID(id int) (domain.Post, error) {
	p, ok := m.posts[id]
	if !ok {
		return p, errors.New("nggak ada")
	}
	return p, nil
}

func (m *memoryPosts) Store(p *domain.Post) error {
	p.ID = uint(len(m.posts) + 100)
	m.posts[int(p.ID)] = *p
	return nil
}

func (m *memoryPosts) Update(id int, p *domain.Post) error { m.posts[id] = *p; return nil }
func (m *memoryPosts) Delete(id int) error                 { delete(m.posts, id); return nil }

type memoryStorage struct{ names []string }

func (s *memoryStorage) UploadFile(_ []byte, name, _, _ string) (string, error) {
	s.names = append(s.names, name)
	return "https://foto.test/" + name, nil
}

func newAdminApp(t *testing.T) (*fiber.App, *memoryPosts, *memoryStorage) {
	t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
	t.Setenv("ADMIN_USER_ID", "2")
	t.Setenv("ADMIN_PASSWORD", "kata-sandi-tes")
	posts := &memoryPosts{posts: map[int]domain.Post{
		1: {ID: 1, Title: "Punya <orang>", Content: "asli", UserID: 9, Image: "https://foto.test/lama.jpg"},
	}}
	storage := &memoryStorage{}
	app := fiber.New(fiber.Config{Views: html.New("../../../web/templates", ".html")})
	NewAuthHandler(app)
	NewPostHandler(app, posts, fakeUsers{}, nil)
	NewAdminHandler(app, posts, storage)
	return app, posts, storage
}

func call(t *testing.T, app *fiber.App, userID uint, method, path string, fields map[string]string, image []byte) (*http.Response, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	if image != nil {
		part, _ := w.CreateFormFile("image", "foto.html")
		_, _ = part.Write(image)
	}
	w.Close()
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if userID != 0 {
		token, err := utils.GenerateToken(userID)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: "jwt_token", Value: token})
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

func TestAdminAccess(t *testing.T) {
	app, posts, _ := newAdminApp(t)
	routes := [][2]string{
		{"GET", "/admin"}, {"GET", "/admin/new"}, {"POST", "/admin/new"}, {"GET", "/admin/edit/1"},
		{"POST", "/admin/edit/1"}, {"POST", "/admin/delete/1"}, {"DELETE", "/api/posts/1"},
	}
	form := map[string]string{"title": "nyusup", "content": "nyusup"}
	for _, r := range routes {
		if resp, _ := call(t, app, 0, r[0], r[1], form, nil); resp.StatusCode != 302 || resp.Header.Get("Location") != "/login" {
			t.Errorf("%v tanpa login: %d", r, resp.StatusCode)
		}
		if resp, _ := call(t, app, 9, r[0], r[1], form, nil); resp.StatusCode != 403 {
			t.Errorf("%v bukan admin: %d", r, resp.StatusCode)
		}
	}
	if len(posts.posts) != 1 || posts.posts[1].Title != "Punya <orang>" {
		t.Fatalf("data berubah: %+v", posts.posts)
	}
	if resp, _ := call(t, app, 9, "POST", "/api/posts", form, nil); resp.StatusCode < 400 {
		t.Errorf("jalur tulis lama masih kebuka: %d", resp.StatusCode)
	}

	t.Setenv("ADMIN_USER_ID", "")
	if resp, _ := call(t, app, 2, "GET", "/admin", nil, nil); resp.StatusCode != 403 {
		t.Errorf("env kosong harusnya nolak semua: %d", resp.StatusCode)
	}
}

func TestAdminWritesPosts(t *testing.T) {
	app, posts, storage := newAdminApp(t)
	png := []byte("\x89PNG\r\n\x1a\nisi")

	resp, body := call(t, app, 2, "POST", "/admin/new", map[string]string{
		"title": " Baru ", "content": "satu\r\ndua", "category": "ngoding", "tags": `go, dua kata, go, {a"b}`,
	}, png)
	if resp.StatusCode != 303 {
		t.Fatalf("bikin: %d %s", resp.StatusCode, body)
	}
	got := posts.posts[101]
	if got.Title != "Baru" || got.Content != "satu\ndua" || got.Category != "ngoding" || got.UserID != 2 ||
		!slices.Equal(got.Tags, []string{"go", "dua kata", "ab"}) || !strings.HasSuffix(got.Image, ".png") {
		t.Fatalf("hasil salah: %+v", got)
	}

	// Edit tulisan orang nggak ngubah pemiliknya, dan foto tetap kalau nggak diganti
	call(t, app, 2, "POST", "/admin/edit/1", map[string]string{"title": "Ganti", "content": "x"}, nil)
	if p := posts.posts[1]; p.Title != "Ganti" || p.UserID != 9 || p.Image != "https://foto.test/lama.jpg" {
		t.Fatalf("edit salah: %+v", p)
	}
	call(t, app, 2, "POST", "/admin/edit/1", map[string]string{"title": "Ganti", "content": "x", "remove_image": "1"}, nil)
	if posts.posts[1].Image != "" {
		t.Error("foto harusnya kehapus")
	}

	// Input salah: ditolak, tapi ketikannya nggak ilang
	resp, body = call(t, app, 2, "POST", "/admin/new", map[string]string{"title": "", "content": "ketikan panjang"}, nil)
	if resp.StatusCode != 422 || !strings.Contains(body, "ketikan panjang") {
		t.Errorf("tanpa judul: %d", resp.StatusCode)
	}
	resp, _ = call(t, app, 2, "POST", "/admin/new", map[string]string{"title": "a", "content": "b"}, []byte("<html><script>"))
	if resp.StatusCode != 422 || len(storage.names) != 1 {
		t.Errorf("file bukan foto harusnya ditolak: %d %v", resp.StatusCode, storage.names)
	}

	call(t, app, 2, "POST", "/admin/delete/1", nil, nil)
	if _, ok := posts.posts[1]; ok {
		t.Error("harusnya kehapus")
	}
	if resp, _ := call(t, app, 2, "GET", "/admin/edit/1", nil, nil); resp.StatusCode != 404 {
		t.Errorf("tulisan yang nggak ada: %d", resp.StatusCode)
	}
}

func TestAdminPagesRender(t *testing.T) {
	app, _, _ := newAdminApp(t)
	for path, want := range map[string]string{
		"/admin": "Punya &lt;orang&gt;", "/admin/new": "Terbitkan", "/admin/edit/1": "Simpan", "/post?id=1": "/admin/edit/1",
	} {
		resp, body := call(t, app, 2, "GET", path, nil, nil)
		if resp.StatusCode != 200 || !strings.Contains(body, want) || !strings.Contains(body, "</html>") {
			t.Errorf("%s: %d %s", path, resp.StatusCode, body)
		}
	}
	if _, body := call(t, app, 0, "GET", "/post?id=1", nil, nil); strings.Contains(body, "/admin") {
		t.Error("pengunjung nggak boleh lihat tombol edit")
	}
	if resp, body := call(t, app, 0, "GET", "/login", nil, nil); resp.StatusCode != 200 || strings.Contains(body, "alert") {
		t.Errorf("login: %d", resp.StatusCode)
	}
}

func TestPasswordLogin(t *testing.T) {
	app, _, _ := newAdminApp(t)
	try := func(password string) *http.Response {
		resp, _ := call(t, app, 0, "POST", "/login", map[string]string{"password": password}, nil)
		return resp
	}

	resp := try("kata-sandi-tes")
	if resp.StatusCode != 303 || resp.Header.Get("Location") != "/admin" || len(resp.Cookies()) != 1 {
		t.Fatalf("login bener: %d %v", resp.StatusCode, resp.Cookies())
	}
	cookie := resp.Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie kurang aman: %+v", cookie)
	}
	req := httptest.NewRequest("GET", "/admin", nil)
	req.AddCookie(cookie)
	if got, err := app.Test(req); err != nil || got.StatusCode != 200 {
		t.Errorf("sesi nggak kepakai: %v %v", got, err)
	}

	for i := range maxLoginFailures {
		if resp := try("salah"); resp.StatusCode != 401 || len(resp.Cookies()) != 0 {
			t.Fatalf("percobaan %d: %d", i, resp.StatusCode)
		}
	}
	if resp := try("salah"); resp.StatusCode != 429 {
		t.Errorf("harusnya diblokir sementara: %d", resp.StatusCode)
	}

	// Setting kosong nggak boleh bikin kata sandi kosong diterima
	t.Setenv("ADMIN_PASSWORD", "")
	if utils.CheckAdminPassword("") {
		t.Error("kata sandi kosong diterima")
	}
}

func TestGoogleAndRegisterAreGone(t *testing.T) {
	app, _, _ := newAdminApp(t)
	for _, r := range [][2]string{{"GET", "/auth/google"}, {"GET", "/auth/google/callback"}, {"GET", "/register"}, {"POST", "/auth/register-final"}} {
		if resp, _ := call(t, app, 0, r[0], r[1], nil, nil); resp.StatusCode != 404 {
			t.Errorf("%v masih ada: %d", r, resp.StatusCode)
		}
	}
}
