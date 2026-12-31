package http

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"valeth-clean-blogPlatform/internal/domain"
)

func TestVerifiedOnlyForOwner(t *testing.T) {
	app, posts, _ := newAdminApp(t)
	count := func(path string) int {
		_, body := call(t, app, 0, "GET", path, nil, nil)
		return strings.Count(body, `class="verified"`)
	}
	// Tulisan orang lain, dan komentar yang ngaku-ngaku pakai nama pemilik blog
	testComments.all = []domain.Comment{{ID: 1, PostID: 1, Name: "Neval", Content: "palsu"}}
	if n := count("/post?id=1"); n != 0 {
		t.Errorf("bukan pemilik tapi dapet %d centang", n)
	}
	owner := uint(2)
	testComments.all = append(testComments.all, domain.Comment{ID: 2, PostID: 1, UserID: &owner, Content: "asli"})
	p := posts.posts[1]
	p.UserID = owner
	posts.posts[1] = p
	for path, want := range map[string]int{"/post?id=1": 2, "/": 2, "/about": 1} {
		if n := count(path); n != want {
			t.Errorf("%s: %d centang, harusnya %d", path, n, want)
		}
	}
}

func TestOwnerLogo(t *testing.T) {
	app, _, _ := newAdminApp(t)
	old := ownerLogo
	t.Cleanup(func() { ownerLogo = old })
	ownerLogo = filepath.Join(t.TempDir(), "logo.png")
	const tag = `src="/admin/logo.png"`
	if _, body := call(t, app, 2, "GET", "/", nil, nil); strings.Contains(body, tag) {
		t.Error("logo tampil padahal filenya nggak ada")
	}
	if err := os.WriteFile(ownerLogo, []byte("gambar"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, body := call(t, app, 2, "GET", "/", nil, nil); !strings.Contains(body, tag) {
		t.Error("logo nggak tampil buat pemilik blog")
	}
	if resp, body := call(t, app, 2, "GET", "/admin/logo.png", nil, nil); resp.StatusCode != 200 || body != "gambar" {
		t.Errorf("file logo: %d", resp.StatusCode)
	}
	for _, path := range []string{"/journal", "/admin/journal"} {
		if _, body := call(t, app, 2, "GET", path, nil, nil); !strings.Contains(body, `class="bird" `+tag) {
			t.Errorf("%s: burungnya nggak tampil", path)
		}
	}
	for _, user := range []uint{0, 9} {
		_, page := call(t, app, user, "GET", "/journal", nil, nil)
		resp, file := call(t, app, user, "GET", "/admin/logo.png", nil, nil)
		if strings.Contains(page, tag) || strings.Contains(page, "bird") || resp.StatusCode == 200 || strings.Contains(file, "gambar") {
			t.Errorf("user %d bisa liat logonya: %d", user, resp.StatusCode)
		}
	}
}
