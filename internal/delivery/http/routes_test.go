package http

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"valeth-clean-blogPlatform/internal/domain"

	"github.com/gofiber/fiber/v2"
)

var testUser = func() domain.User {
	googleID := "google-id-rahasia"
	return domain.User{ID: 1, Name: "Budi", Email: "budi@example.test", GoogleID: &googleID}
}()

type fakePosts struct{ domain.PostUseCase }

func (fakePosts) Fetch(string) ([]domain.Post, error) {
	return []domain.Post{{ID: 1, Title: "Halo", User: testUser}}, nil
}

type fakeUsers struct{ domain.UserUseCase }

type fakeComments struct{ domain.CommentUseCase }

func (fakeComments) GetByPostID(int) ([]domain.Comment, error) {
	return []domain.Comment{{ID: 1, Content: "mantap", User: testUser}}, nil
}

// Urutan daftar handler disamain dengan cmd/main.go, karena urutan ngaruh ke middleware.
func newTestApp() *fiber.App {
	app := fiber.New()
	NewPostHandler(app, fakePosts{}, fakeUsers{}, nil)
	NewCommentHandler(app, fakeComments{})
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
		{"POST", "/api/posts"},
		{"DELETE", "/api/posts/1"},
		{"POST", "/api/bookmarks/1"},
		{"POST", "/api/comments"},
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
