package http

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVote(t *testing.T) {
	app, _, _ := newAdminApp(t)
	send := func(method, path, value, cookie, accept string) (int, string, string) {
		req := httptest.NewRequest(method, path, strings.NewReader("value="+value))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", accept)
		req.Header.Set("Cookie", cookie)
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		set, _, _ := strings.Cut(resp.Header.Get("Set-Cookie"), ";")
		return resp.StatusCode, string(body), set
	}

	const js = "application/json"
	code, body, cookie := send("POST", "/vote", "1", "", js)
	if code != 200 || body != `{"down":0,"mine":"1","up":1}` || !strings.HasSuffix(cookie, ".1") {
		t.Fatalf("setuju: %d %s %s", code, body, cookie)
	}
	// Browser yang sama ganti pilihan, bukan nambah suara
	if _, body, cookie = send("POST", "/vote", "-1", cookie, js); body != `{"down":1,"mine":"-1","up":0}` {
		t.Fatalf("ganti pilihan: %s", body)
	}
	_, page, _ := send("GET", "/en", "", cookie, "text/html")
	if !strings.Contains(page, `aria-label="Disagree" aria-pressed="true"`) || !strings.Contains(page, `aria-label="Agree" aria-pressed="false"`) {
		t.Error("pilihan sendiri nggak ketandain")
	}
	if _, body, _ = send("POST", "/vote", "0", cookie, js); body != `{"down":0,"mine":"0","up":0}` {
		t.Errorf("batal: %s", body)
	}
	if code, _, _ = send("POST", "/vote", "5", cookie, js); code != 422 {
		t.Errorf("nilai ngasal: %d", code)
	}
	if code, _, set := send("POST", "/vote", "1", "profile_vote=ngasal.1", "text/html,*/*"); code != 303 || strings.Contains(set, "ngasal") {
		t.Errorf("cookie ngasal: %d %s", code, set)
	}
}
