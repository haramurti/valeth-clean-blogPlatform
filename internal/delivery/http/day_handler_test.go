package http

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"
)

type memoryDays struct{ all map[string]domain.Day }

func (m *memoryDays) All() (out []domain.Day, err error) {
	for _, date := range slices.Sorted(maps.Keys(m.all)) {
		out = append(out, m.all[date])
	}
	return out, nil
}
func (m *memoryDays) Save(d *domain.Day) error { m.all[d.Date] = *d; return nil }
func (m *memoryDays) Delete(date string) error { delete(m.all, date); return nil }

var testDays *memoryDays

func TestDayJournal(t *testing.T) {
	app, _, _ := newAdminApp(t)
	today := time.Now().In(wib).Format(time.DateOnly)
	path := "/admin/day/" + today
	fields := map[string]string{
		"mood": "5", "story": "cerita rahasia", "good1": "kopi <pagi>", "good_why": "alasan rahasia", "heavy": "beban rahasia", "control": "kendali rahasia",
		"tomorrow": "besok rahasia", "cemas": "1", "salat": "1", "ngaco": "1", "visibility": "0",
	}

	if resp, _ := call(t, app, 0, "POST", path, fields, nil); resp.StatusCode != 302 || len(testDays.all) != 0 {
		t.Fatalf("tanpa login: %d %v", resp.StatusCode, testDays.all)
	}
	// Kertas kosong nggak disimpen, tulisan tanpa mood tetap kesimpen dan kebaca
	if resp, _ := call(t, app, 2, "POST", path, map[string]string{"visibility": "2", "story": "  "}, nil); resp.StatusCode != 303 || len(testDays.all) != 0 {
		t.Fatalf("kertas kosong: %d", resp.StatusCode)
	}
	if resp, _ := call(t, app, 2, "POST", path, map[string]string{"story": "cerita bebas"}, nil); resp.StatusCode != 303 || testDays.all[today].Mood != 0 {
		t.Fatalf("tanpa mood: %d", resp.StatusCode)
	}
	if resp, body := call(t, app, 2, "GET", "/journal", nil, nil); resp.StatusCode != 200 || !strings.Contains(body, "cerita bebas") {
		t.Errorf("baca tanpa mood: %d", resp.StatusCode)
	}
	if resp, body := call(t, app, 2, "POST", path, map[string]string{"story": strings.Repeat("a", dayTextLimit+1)}, nil); resp.StatusCode != 422 || !strings.Contains(body, "maksimal") {
		t.Errorf("kepanjangan: %d", resp.StatusCode)
	}
	tomorrow := time.Now().In(wib).AddDate(0, 0, 1).Format(time.DateOnly)
	if resp, _ := call(t, app, 2, "POST", "/admin/day/"+tomorrow, fields, nil); resp.StatusCode != 404 {
		t.Errorf("hari besok: %d", resp.StatusCode)
	}
	if resp, _ := call(t, app, 2, "POST", path, fields, nil); resp.StatusCode != 303 {
		t.Fatalf("simpan: %d", resp.StatusCode)
	}
	if d := testDays.all[today]; d.Mood != 5 || d.Feelings != "cemas" || d.Habits != "salat" {
		t.Errorf("isi: %+v", d)
	}
	if _, body := call(t, app, 2, "GET", path, nil, nil); !strings.Contains(body, "kopi &lt;pagi&gt;") || !strings.Contains(body, "beban rahasia") {
		t.Error("form nggak nampilin isi yang tersimpan")
	}

	if _, body := call(t, app, 2, "GET", "/journal", nil, nil); !strings.Contains(body, "beban rahasia") || !strings.Contains(body, "Cemas, Salat 5 waktu") {
		t.Error("pemilik blog nggak bisa baca jurnalnya sendiri")
	}
	for visibility, want := range map[int]bool{domain.DayPrivate: false, 1: false, domain.DayPublic: true} {
		d := testDays.all[today]
		d.Visibility = visibility
		testDays.all[today] = d
		for _, lang := range i18n.Languages {
			resp, body := call(t, app, 0, "GET", lang.Prefix+"/journal?all=1", nil, nil)
			if resp.StatusCode != 200 || strings.Contains(body, "rahasia") || strings.Contains(body, "Cemas") || strings.Contains(body, "/admin/day") {
				t.Errorf("%s visibility %d: bocor atau error %d", lang.Tag, visibility, resp.StatusCode)
			}
			if got := strings.Contains(body, "kopi") && strings.Contains(body, lang.Moods[4]); got != want {
				t.Errorf("%s visibility %d: tampil %v", lang.Tag, visibility, got)
			}
		}
	}

	if resp, _ := call(t, app, 2, "POST", path+"/delete", nil, nil); resp.StatusCode != 303 || len(testDays.all) != 0 {
		t.Errorf("hapus: %d", resp.StatusCode)
	}
}

func TestBuildDaily(t *testing.T) {
	now := time.Date(2026, 12, 31, 1, 0, 0, 0, wib) // di UTC masih tanggal 30
	var days []domain.Day
	for i := range 20 {
		d := domain.Day{Date: now.AddDate(0, 0, i-19).Format(time.DateOnly), Mood: 1}
		if i%2 == 0 {
			d.Mood, d.Habits = 5, "tidur"
		}
		days = append(days, d)
	}
	lang := i18n.Languages[0]
	got := buildDaily(days, lang, now, true, false)
	if len(got.Entries) != dailyLimit || !got.HasMore || got.Entries[0].Date != "2026-12-31" {
		t.Errorf("daftar: %d %v", len(got.Entries), got.HasMore)
	}
	if !got.Heavy || len(got.Habits) != 1 || got.Habits[0].With != "5.0" {
		t.Errorf("ringkasan: %v %+v", got.Heavy, got.Habits)
	}
	if all := buildDaily(days, lang, now, true, true); len(all.Entries) != 20 || all.HasMore {
		t.Errorf("semua hari: %d", len(all.Entries))
	}
	if public := buildDaily(days, lang, now, false, true); len(public.Entries) != 0 || public.Heavy || public.Habits != nil {
		t.Error("pengunjung nggak boleh liat hari pribadi")
	}
}

func TestAdminTabs(t *testing.T) {
	app, posts, _ := newAdminApp(t)
	posts.posts[2] = domain.Post{ID: 2, Title: "Artikel jurnal", Content: "isi", UserID: 2, Journal: true}
	testDays.all["2026-01-05"] = domain.Day{Date: "2026-01-05", Story: "cerita lama"}
	today := "/admin/day/" + time.Now().In(wib).Format(time.DateOnly)

	for _, path := range []string{"/admin", "/admin/new", "/admin/edit/1"} {
		_, body := call(t, app, 2, "GET", path, nil, nil)
		if !strings.Contains(body, "/admin/edit/1") || strings.Contains(body, "Artikel jurnal") || strings.Contains(body, "cerita lama") {
			t.Errorf("%s: tab Blog kecampur jurnal", path)
		}
	}
	for _, path := range []string{"/admin/journal", "/admin/day/2026-01-05", "/admin/edit/2"} {
		resp, body := call(t, app, 2, "GET", path, nil, nil)
		if strings.Contains(body, "/admin/edit/1") || !strings.Contains(body, "/admin/edit/2") || !strings.Contains(body, "Senin, 5 Januari") {
			t.Errorf("%s: isi tab Journal salah", path)
		}
		if !strings.Contains(resp.Header.Get("Cache-Control"), "no-store") {
			t.Errorf("%s: jurnal bisa kesimpen di cache", path)
		}
	}
	if _, body := call(t, app, 2, "GET", "/admin/journal", nil, nil); !strings.Contains(body, `action="`+today+`"`) {
		t.Error("tab Journal nggak buka kertas hari ini")
	}
	if _, body := call(t, app, 2, "GET", "/journal", nil, nil); strings.Contains(body, "/admin/new") {
		t.Error("tombol Tulis di Journal masih ke form blog")
	}
	if resp, _ := call(t, app, 0, "GET", "/admin/journal", nil, nil); resp.StatusCode != 302 {
		t.Errorf("tanpa login: %d", resp.StatusCode)
	}
}
