package http

import (
	"log"
	"regexp"
	"sync"
	"time"

	"valeth-clean-blogPlatform/internal/domain"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	fiberutils "github.com/gofiber/fiber/v2/utils"
)

const (
	voteCookie     = "profile_vote" // isinya "<id acak>.<pilihan>"
	voteCookieAge  = 365 * 24 * time.Hour
	voteCountsTime = time.Minute
)

var voteCookiePattern = regexp.MustCompile(`^([0-9a-f-]{36})\.(-1|0|1)$`)

type voteHandler struct {
	votes    domain.VoteRepository
	mu       sync.Mutex
	counts   domain.VoteCounts
	loadedAt time.Time
}

// NewVoteHandler harus dipasang sebelum halaman blog, karena jumlah suaranya tampil di sana
func NewVoteHandler(app *fiber.App, votes domain.VoteRepository) {
	h := &voteHandler{votes: votes}
	app.Post("/vote", limiter.New(limiter.Config{Max: 60, Expiration: 10 * time.Minute}), h.vote)
	app.Use(func(c *fiber.Ctx) error {
		_, mine := readVote(c)
		if err := c.Bind(fiber.Map{"Votes": h.current(false), "MyVote": mine}); err != nil {
			return err
		}
		return c.Next()
	})
}

func readVote(c *fiber.Ctx) (visitor, value string) {
	if m := voteCookiePattern.FindStringSubmatch(c.Cookies(voteCookie)); m != nil {
		return fiberutils.CopyString(m[1]), fiberutils.CopyString(m[2])
	}
	return "", "0"
}

func (h *voteHandler) current(fresh bool) domain.VoteCounts {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !fresh && time.Since(h.loadedAt) < voteCountsTime {
		return h.counts
	}
	counts, err := h.votes.Counts()
	if err != nil {
		log.Println("Gagal ngitung suara:", err)
		return h.counts
	}
	h.counts, h.loadedAt = counts, time.Now()
	return counts
}

func (h *voteHandler) vote(c *fiber.Ctx) error {
	value, ok := map[string]int{"1": 1, "0": 0, "-1": -1}[c.FormValue("value")]
	if !ok {
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}
	visitor, _ := readVote(c)
	if visitor == "" {
		visitor = fiberutils.UUIDv4()
	}
	if err := h.votes.Set(visitor, value); err != nil {
		log.Println("Gagal nyimpen suara:", err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	mine := map[int]string{1: "1", 0: "0", -1: "-1"}[value]
	c.Cookie(&fiber.Cookie{Name: voteCookie, Value: visitor + "." + mine, Path: "/", MaxAge: int(voteCookieAge.Seconds()), HTTPOnly: true, SameSite: "Lax"})
	counts := h.current(true)
	if c.Accepts(fiber.MIMETextHTML, fiber.MIMEApplicationJSON) == fiber.MIMETextHTML {
		return c.Redirect("/", fiber.StatusSeeOther) // JavaScript-nya mati
	}
	return c.JSON(fiber.Map{"up": counts.Up, "down": counts.Down, "mine": mine})
}
