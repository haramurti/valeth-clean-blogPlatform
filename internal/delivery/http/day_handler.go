package http

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"

	"github.com/gofiber/fiber/v2"
	fiberutils "github.com/gofiber/fiber/v2/utils"
)

const dayTextLimit = 20000

// dayOption: Key masuk database, jadi jangan diubah kalau udah kepakai
type dayOption struct{ Key, Name string }

var (
	dayFeelings = []dayOption{
		{"senang", "Senang"}, {"tenang", "Tenang"}, {"bersyukur", "Bersyukur"}, {"semangat", "Semangat"}, {"bangga", "Bangga"}, {"datar", "Datar"},
		{"capek", "Capek"}, {"cemas", "Cemas"}, {"sedih", "Sedih"}, {"marah", "Marah"}, {"kesepian", "Kesepian"}, {"stres", "Stres"},
	}
	dayHabits = []dayOption{
		{"tidur", "Tidur cukup"}, {"gerak", "Gerak badan"}, {"makan", "Makan bener"}, {"ngobrol", "Ngobrol sama orang terdekat"}, {"matahari", "Kena matahari"},
	}
	dayWorship = []dayOption{{"salat", "Salat 5 waktu"}, {"quran", "Baca Quran"}, {"dzikir", "Dzikir dan doa"}}
)

func parseDay(raw string, now time.Time) (time.Time, bool) {
	day, err := time.ParseInLocation(time.DateOnly, raw, wib)
	return day, err == nil && day.Year() >= 2000 && !day.After(now)
}

func (h *AdminHandler) Today(c *fiber.Ctx) error {
	return c.Redirect("/admin/day/" + time.Now().In(wib).Format(time.DateOnly))
}

// Journal buka kertas hari ini di kanan. Di HP yang tampil cuma daftarnya.
func (h *AdminHandler) Journal(c *fiber.Ctx) error {
	return h.openDay(c, time.Now().In(wib), true)
}

func (h *AdminHandler) Day(c *fiber.Ctx) error {
	day, ok := parseDay(c.Params("date"), time.Now())
	if !ok {
		return c.Redirect("/admin/day")
	}
	return h.openDay(c, day, false)
}

// dayItems bikin baris jurnal harian. Hari yang lagi dibuka tetap ada walau masih kosong.
func dayItems(days []domain.Day, open domain.Day) (items []adminItem) {
	add := func(d domain.Day) {
		date, err := time.ParseInLocation(time.DateOnly, d.Date, wib)
		if err != nil {
			return
		}
		text := strings.Join([]string{d.Story, d.Good1, d.Good2, d.Good3, d.GoodWhy, d.Heavy, d.Control, d.Tomorrow}, " ")
		item := adminItem{
			Href: "/admin/day/" + d.Date, Title: fmt.Sprintf("%s, %d %s", dayNames[date.Weekday()], date.Day(), monthNames[date.Month()-1]),
			Excerpt: dayExcerpt(d), Text: text, Time: date, Current: d.Date == open.Date,
		}
		if d.Visibility == domain.DayPublic {
			item.Label = "Umum"
		}
		items = append(items, item)
	}
	found := open.Date == ""
	for _, d := range days {
		found = found || d.Date == open.Date
		add(d)
	}
	if !found {
		add(open)
	}
	return items
}

func dayExcerpt(d domain.Day) string {
	for _, text := range []string{d.Story, d.Good1, d.Good2, d.Good3, d.GoodWhy, d.Heavy, d.Control, d.Tomorrow} {
		if text != "" {
			return excerpt(text, 80)
		}
	}
	if d.Mood > 0 {
		return i18n.Languages[0].Moods[d.Mood-1]
	}
	if d.Empty() {
		return "Belum ada isinya"
	}
	return "Belum ada tulisannya"
}

func (h *AdminHandler) openDay(c *fiber.Ctx, day time.Time, listFirst bool) error {
	days, err := h.days.All()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	entry := domain.Day{Date: day.Format(time.DateOnly)}
	for _, d := range days {
		if d.Date == entry.Date {
			entry = d
		}
	}
	return h.renderDay(c, day, entry, "", listFirst)
}

func (h *AdminHandler) renderDay(c *fiber.Ctx, day time.Time, entry domain.Day, problem string, listFirst bool) error {
	posts, err := h.postUseCase.FetchAll()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	if problem != "" {
		c.Status(fiber.StatusUnprocessableEntity)
	}
	next := ""
	if tomorrow := day.AddDate(0, 0, 1); !tomorrow.After(time.Now()) {
		next = tomorrow.Format(time.DateOnly)
	}
	return h.render(c, "day", "Jurnal "+entry.Date, posts, fiber.Map{
		"Day": entry, "ListFirst": listFirst, "Saved": problem == "" && !entry.Empty(), "Problem": problem, "Moods": moodOptions(i18n.Languages[0]),
		"Heading": fmt.Sprintf("%s, %d %s %d", dayNames[day.Weekday()], day.Day(), monthNames[day.Month()-1], day.Year()),
		"Prev":    day.AddDate(0, 0, -1).Format(time.DateOnly), "Next": next,
		"Feelings": dayFeelings, "Habits": dayHabits, "Worship": dayWorship,
	})
}

var dayNames = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

func (h *AdminHandler) SaveDay(c *fiber.Ctx) error {
	day, ok := parseDay(c.Params("date"), time.Now())
	if !ok {
		return c.SendStatus(fiber.StatusNotFound)
	}
	problem := ""
	text := func(field string) string {
		value := strings.TrimSpace(fiberutils.CopyString(c.FormValue(field)))
		if utf8.RuneCountInString(value) > dayTextLimit {
			problem = fmt.Sprintf("Satu bagian maksimal %d huruf.", dayTextLimit)
		}
		return value
	}
	checked := func(options ...dayOption) string {
		var keys []string
		for _, o := range options {
			if c.FormValue(o.Key) != "" {
				keys = append(keys, o.Key)
			}
		}
		return strings.Join(keys, ",")
	}
	entry := domain.Day{
		Date: day.Format(time.DateOnly), Feelings: checked(dayFeelings...), Habits: checked(append(append([]dayOption{}, dayHabits...), dayWorship...)...),
		Story: text("story"),
		Good1: text("good1"), Good2: text("good2"), Good3: text("good3"), GoodWhy: text("good_why"),
		Heavy: text("heavy"), Control: text("control"), Tomorrow: text("tomorrow"),
	}
	if mood, err := strconv.Atoi(c.FormValue("mood")); err == nil && mood >= 1 && mood <= 5 {
		entry.Mood = mood
	}
	if c.FormValue("visibility") == strconv.Itoa(domain.DayPublic) {
		entry.Visibility = domain.DayPublic
	}
	if problem == "" {
		save := func() error { return h.days.Save(&entry) }
		if entry.Empty() {
			save = func() error { return h.days.Delete(entry.Date) } // kertas kosong nggak perlu disimpen
		}
		if err := save(); err != nil {
			log.Println("Gagal nyimpen jurnal harian:", err)
			problem = "Gagal nyimpen. Coba lagi sebentar."
		}
	}
	// Simpan otomatis dari halaman nulisnya
	if c.Accepts(fiber.MIMETextHTML, fiber.MIMEApplicationJSON) == fiber.MIMEApplicationJSON {
		if problem != "" {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"problem": problem})
		}
		return c.JSON(fiber.Map{"saved": !entry.Empty(), "excerpt": dayExcerpt(entry)})
	}
	if problem != "" {
		return h.renderDay(c, day, entry, problem, false)
	}
	return c.Redirect("/journal", fiber.StatusSeeOther)
}

func (h *AdminHandler) DeleteDay(c *fiber.Ctx) error {
	day, ok := parseDay(c.Params("date"), time.Now())
	if !ok {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if err := h.days.Delete(day.Format(time.DateOnly)); err != nil {
		return c.Status(500).SendString("Gagal hapus: " + err.Error())
	}
	return c.Redirect("/admin/journal", fiber.StatusSeeOther)
}
