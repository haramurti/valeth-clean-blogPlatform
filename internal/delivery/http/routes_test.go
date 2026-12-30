package http

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

var testUser = func() domain.User {
	googleID := "google-id-rahasia"
	return domain.User{ID: 1, Name: "Budi", Email: "budi@example.test", GoogleID: &googleID}
}()

type fakePosts struct{ domain.PostUseCase }

func (fakePosts) Fetch(string) ([]domain.Post, error) {
	return []domain.Post{{ID: 1, Title: "Halo", Tags: domain.StringArray{"dua kata"}, User: testUser}}, nil
}

func (fakePosts) GetByID(int) (domain.Post, error) {
	return domain.Post{ID: 1, Title: "Halo", Content: "isi tulisan"}, nil
}

type fakeReactions struct{ domain.ReactionRepository }

func (fakeReactions) Stats([]uint, string) (map[uint]domain.PostStats, error) { return nil, nil }

type fakeUsers struct{ domain.UserUseCase }

type fakeComments struct{ domain.CommentUseCase }

func (fakeComments) GetByPostID(int) ([]domain.Comment, error) {
	return []domain.Comment{{ID: 1, Content: "mantap", User: testUser}}, nil
}

// Urutan daftar handler disamain dengan cmd/main.go, karena urutan ngaruh ke middleware.
func newTestApp() *fiber.App {
	app := fiber.New()
	NewPostHandler(app, fakePosts{}, fakeUsers{}, fakeComments{}, fakeReactions{}, nil)
	NewCommentHandler(app, fakeComments{}, fakePosts{})
	return app
}

func TestPublicAPIDoesNotLeakUserIdentity(t *testing.T) {
	for _, path := range []string{"/api/posts", "/api/comments/1"} {
		resp, err := newTestApp().Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Errorf("%s: status %d, harusnya 200 tanpa login", path, resp.StatusCode)
		}
		if !strings.Contains(string(body), "Budi") {
			t.Errorf("%s: nama penulis hilang: %s", path, body)
		}
		if strings.Contains(string(body), testUser.Email) || strings.Contains(string(body), *testUser.GoogleID) {
			t.Errorf("%s: data pribadi bocor: %s", path, body)
		}
	}
}

func TestWriteRoutesRequireLogin(t *testing.T) {
	routes := [][2]string{
		{"DELETE", "/api/posts/1"},
	}
	for _, r := range routes {
		resp, err := newTestApp().Test(httptest.NewRequest(r[0], r[1], nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 302 || resp.Header.Get("Location") != "/login" {
			t.Errorf("%s %s: status %d, harusnya dilempar ke /login", r[0], r[1], resp.StatusCode)
		}
	}
}

func TestGroupByYear(t *testing.T) {
	at := func(id uint, y int) domain.Post {
		return domain.Post{ID: id, CreatedAt: time.Date(y, 5, 1, 0, 0, 0, 0, time.UTC)}
	}
	got := groupByYear([]domain.Post{at(3, 2026), at(2, 2026), at(1, 2025)})
	if len(got) != 2 || got[0].Year != 2026 || len(got[0].Posts) != 2 || got[1].Year != 2025 || got[1].Posts[0].ID != 1 {
		t.Fatalf("pengelompokan salah: %+v", got)
	}
	if groupByYear(nil) != nil {
		t.Fatal("tanpa tulisan harusnya kosong")
	}
}

func TestPagesRender(t *testing.T) {
	app := fiber.New(fiber.Config{Views: html.New("../../../web/templates", ".html")})
	NewPostHandler(app, fakePosts{}, fakeUsers{}, fakeComments{}, fakeReactions{}, nil)
	pages := map[string]string{
		"/": "Suka", "/archive": "Arsip", "/post?id=1": "1 menit baca",
		"/zh": "喜欢", "/zh/archive": "归档", "/zh/post?id=1": "本文尚未翻译",
		"/en": "Like", "/en/archive": "Archives", "/en/post?id=1": "translated yet",
		"/tags?name=dua+kata": "Tag: dua kata", "/en/categories?name=": "Categories: Uncategorized", "/search?q=hALO": "Cari",
		"/ja": "いいね", "/ja/archive": "記事一覧", "/ja/post?id=1": "翻訳されていません",
	}
	for path, want := range pages {
		resp, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		body := string(raw)
		if resp.StatusCode != 200 || !strings.Contains(body, "Halo") || !strings.Contains(body, want) || !strings.Contains(body, "</html>") {
			t.Errorf("%s: status %d, isi: %s", path, resp.StatusCode, body)
		}
	}
}

func TestMenuPages(t *testing.T) {
	app := fiber.New(fiber.Config{Views: html.New("../../../web/templates", ".html")})
	NewPostHandler(app, fakePosts{}, fakeUsers{}, fakeComments{}, fakeReactions{}, nil)
	pages := map[string]string{
		"/tags": "/tags?name=dua&#43;kata", "/en/categories": "Uncategorized", "/zh/about": "Neval",
		"/search": "Cari tulisan", "/search?q=zzz": "Nggak ketemu", "/tags?name=ngasal": "Belum ada tulisan",
	}
	for path, want := range pages {
		resp, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		body := string(raw)
		if resp.StatusCode != 200 || !strings.Contains(body, want) || !strings.Contains(body, "</html>") {
			t.Errorf("%s: status %d, %q nggak ada di: %s", path, resp.StatusCode, want, body)
		}
	}
}

func TestLocalizeUsesTranslation(t *testing.T) {
	post := domain.Post{ID: 27, Title: "Mt. Malang 1714 m", Content: "asli"}
	for _, lang := range i18n.Languages {
		got := localize(post, lang)
		if !got.Translated {
			t.Errorf("%s: harusnya dianggap sudah diterjemahkan", lang.Tag)
		}
		if changed := got.Content != "asli"; changed != (lang.Posts != nil) {
			t.Errorf("%s: isi salah: %q", lang.Tag, got.Content)
		}
	}
}

func TestReadingStats(t *testing.T) {
	for text, want := range map[string]int{"satu dua tiga": 3, "今日は": 3, "用 Java 写代码。": 5, "": 0} {
		if got, minutes := readingStats(text); got != want || minutes != 1 {
			t.Errorf("readingStats(%q) = %d, %d", text, got, minutes)
		}
	}
}

func TestExcerpt(t *testing.T) {
	cases := []struct {
		in, want string
		limit    int
	}{
		{"pendek\n\naja", "pendek aja", 20},
		{"satu dua tiga empat", "satu dua...", 12},
		{"今日はいい日だとおもいます", "今日はいい...", 5},
	}
	for _, c := range cases {
		if got := excerpt(c.in, c.limit); got != c.want {
			t.Errorf("excerpt(%q) = %q, harusnya %q", c.in, got, c.want)
		}
	}
}
