package http

import (
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

const (
	maxMessageLength = 2000
	maxNameLength    = 60
	maxMessages      = 10 // per messageWindow
	messageWindow    = 10 * time.Minute
)

// NewMessageHandler nerima pesan dari kartu "Just start writing"
func NewMessageHandler(app *fiber.App, messages domain.MessageRepository) {
	for _, lang := range i18n.Languages {
		reply := func(c *fiber.Ctx, status int, text string) error {
			return c.Status(status).Render("message", pageData(lang, lang.Text.MessageTitle, "/", fiber.Map{"Result": text}))
		}
		app.Post(lang.Prefix+"/message", limiter.New(limiter.Config{
			Max:        maxMessages,
			Expiration: messageWindow,
			LimitReached: func(c *fiber.Ctx) error {
				return reply(c, fiber.StatusTooManyRequests, lang.Text.MessageFailed)
			},
		}), func(c *fiber.Ctx) error {
			// Kolom ini nggak kelihatan manusia, jadi yang ngisi pasti bot
			if c.FormValue("website") != "" {
				return reply(c, fiber.StatusOK, lang.Text.MessageSent)
			}
			m := domain.Message{Name: strings.TrimSpace(c.FormValue("name")), Content: strings.TrimSpace(c.FormValue("content"))}
			valid := utf8.ValidString(m.Name+m.Content) && !strings.Contains(m.Name+m.Content, "\x00")
			if !valid || m.Content == "" || utf8.RuneCountInString(m.Content) > maxMessageLength || utf8.RuneCountInString(m.Name) > maxNameLength {
				return reply(c, fiber.StatusUnprocessableEntity, lang.Text.MessageFailed)
			}
			if err := messages.Create(&m); err != nil {
				log.Println("Gagal nyimpen pesan:", err)
				return reply(c, fiber.StatusInternalServerError, lang.Text.MessageFailed)
			}
			return reply(c, fiber.StatusOK, lang.Text.MessageSent)
		})
	}
}
