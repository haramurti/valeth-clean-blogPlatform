package http

import (
	"time"

	"valeth-clean-blogPlatform/internal/i18n"

	"github.com/gofiber/fiber/v2"
)

const kaizenCookie = "kaizen_closed" // isinya tanggal terakhir bannernya ditutup

var wib = time.FixedZone("WIB", 7*60*60)

type kaizenBanner struct{ Day, Text string }

// kaizenFor ganti kalimat tiap hari. Kalau hari ini udah ditutup, hasilnya nil.
func kaizenFor(c *fiber.Ctx, lang *i18n.Lang, now time.Time) *kaizenBanner {
	now = now.In(wib)
	day := now.Format(time.DateOnly)
	if len(lang.Kaizen) == 0 || c.Cookies(kaizenCookie) == day {
		return nil
	}
	return &kaizenBanner{Day: day, Text: lang.Kaizen[now.YearDay()%len(lang.Kaizen)]}
}
