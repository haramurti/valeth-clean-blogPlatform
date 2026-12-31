package http

import (
	"fmt"
	"log"
	"slices"
	"time"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
)

const (
	dailyLimit   = 14
	habitMinDays = 5 // perbandingan kebiasaan baru tampil kalau datanya lumayan
	heavyDays    = 3 // segini hari buruk dalam seminggu, tampilin nomor bantuan
)

type moodOption struct {
	Value int
	Name  string
}

func moodOptions(lang *i18n.Lang) (out []moodOption) {
	for i, name := range lang.Moods {
		out = append(out, moodOption{Value: i + 1, Name: name})
	}
	return out
}

type dailyEntry struct {
	domain.Day
	MoodName string
	Tags     []string // perasaan dan kebiasaan, cuma diisi buat pemilik blog
}

type moodHabit struct{ Name, With, Without string }

// daily adalah jurnal harian di tab Journal, terbaru duluan
type daily struct {
	Entries []dailyEntry
	HasMore bool
	Habits  []moodHabit
	Heavy   bool
}

// NewDailyHandler harus dipasang sebelum halaman blog, karena isinya tampil di tab Journal
func NewDailyHandler(app *fiber.App, days domain.DayRepository) {
	for _, lang := range i18n.Languages {
		app.Get(lang.Prefix+"/journal", func(c *fiber.Ctx) error {
			all, err := days.All()
			if err != nil {
				log.Println("Gagal ambil jurnal harian:", err)
				return c.Next() // tulisannya tetap bisa dibaca
			}
			userID, err := utils.ParseToken(c.Cookies(sessionCookie))
			isOwner := err == nil && utils.IsAdmin(int(userID))
			c.Set(fiber.HeaderCacheControl, "private, no-store")
			if err := c.Bind(fiber.Map{"Daily": buildDaily(all, lang, time.Now(), isOwner, c.Query("all") != "")}); err != nil {
				return err
			}
			return c.Next()
		})
	}
}

// buildDaily: pengunjung cuma dapet tanggal, mood, dan hal baik dari hari yang dibuka buat umum
func buildDaily(days []domain.Day, lang *i18n.Lang, now time.Time, isOwner, showAll bool) daily {
	var out daily
	for _, d := range slices.Backward(days) {
		entry := dailyEntry{Day: d}
		if d.Mood > 0 {
			entry.MoodName = lang.Moods[d.Mood-1]
		}
		if isOwner {
			for _, o := range slices.Concat(dayFeelings, dayHabits, dayWorship) {
				if d.Has(o.Key) {
					entry.Tags = append(entry.Tags, o.Name)
				}
			}
		} else {
			if d.Visibility != domain.DayPublic || len(d.Good()) == 0 {
				continue
			}
			entry.Day = domain.Day{Date: d.Date, Mood: d.Mood, Good1: d.Good1, Good2: d.Good2, Good3: d.Good3}
		}
		if !showAll && len(out.Entries) == dailyLimit {
			out.HasMore = true
			break
		}
		out.Entries = append(out.Entries, entry)
	}

	if isOwner {
		out.Habits = compareHabits(days)
		weekAgo, bad := now.In(wib).AddDate(0, 0, -6).Format(time.DateOnly), 0
		for _, d := range days {
			if d.Date >= weekAgo && d.Mood == 1 {
				bad++
			}
		}
		out.Heavy = bad >= heavyDays
	}
	return out
}

// compareHabits ngebandingin rata-rata mood di hari dengan dan tanpa satu kebiasaan
func compareHabits(days []domain.Day) (out []moodHabit) {
	for _, habit := range slices.Concat(dayHabits, dayWorship) {
		var sum, count [2]int
		for _, d := range days {
			if d.Mood == 0 {
				continue
			}
			i := 0
			if d.Has(habit.Key) {
				i = 1
			}
			sum[i] += d.Mood
			count[i]++
		}
		if min(count[0], count[1]) >= habitMinDays {
			average := func(i int) string { return fmt.Sprintf("%.1f", float64(sum[i])/float64(count[i])) }
			out = append(out, moodHabit{Name: habit.Name, With: average(1), Without: average(0)})
		}
	}
	return out
}
