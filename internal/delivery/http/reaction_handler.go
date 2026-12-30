package http

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
	fiberutils "github.com/gofiber/fiber/v2/utils"
)

const (
	visitorCookie    = "visitor"
	visitorCookieAge = 365 * 24 * time.Hour
)

var visitorPattern = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// visitorID kosong kalau browsernya belum pernah like atau bookmark
func visitorID(c *fiber.Ctx) string {
	if id := c.Cookies(visitorCookie); visitorPattern.MatchString(id) {
		return fiberutils.CopyString(id)
	}
	return ""
}

func (h *PostHandler) React(c *fiber.Ctx) error {
	kind, off := strings.CutPrefix(c.FormValue("action"), "un")
	opposite, ok := map[string]string{
		domain.ReactionLike: domain.ReactionDislike, domain.ReactionDislike: domain.ReactionLike,
		domain.ReactionSave: "", domain.ReactionRepost: "",
	}[kind]
	if !ok {
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.SendStatus(fiber.StatusNotFound)
	}
	post, err := h.postUseCase.GetByID(id)
	if err != nil || (post.Archived && !utils.IsAdmin(h.getMyUserID(c))) {
		return c.SendStatus(fiber.StatusNotFound)
	}

	visitor := visitorID(c)
	if visitor == "" {
		visitor = fiberutils.UUIDv4()
	}
	err = h.reactions.Set(post.ID, visitor, fiberutils.CopyString(kind), !off)
	if err == nil && !off && opposite != "" {
		err = h.reactions.Set(post.ID, visitor, opposite, false) // like dan dislike nggak bisa barengan
	}
	if err != nil {
		log.Println("Gagal nyimpen pilihan pengunjung:", err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	c.Cookie(&fiber.Cookie{Name: visitorCookie, Value: visitor, Path: "/", MaxAge: int(visitorCookieAge.Seconds()), HTTPOnly: true, SameSite: "Lax"})
	if c.Accepts(fiber.MIMETextHTML, fiber.MIMEApplicationJSON) == fiber.MIMETextHTML {
		return c.Redirect(fmt.Sprintf("/post?id=%d", post.ID), fiber.StatusSeeOther) // JavaScript-nya mati
	}
	stats, err := h.reactions.Stats([]uint{post.ID}, visitor)
	if err != nil {
		log.Println("Gagal ngitung like:", err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	s := stats[post.ID]
	dislike := fiber.Map{"on": s.Disliked}
	if utils.IsAdmin(h.getMyUserID(c)) {
		dislike["count"] = s.Dislikes // jumlahnya cuma buat pemilik blog
	}
	return c.JSON(fiber.Map{
		"like": fiber.Map{"on": s.Liked, "count": s.Likes}, "repost": fiber.Map{"on": s.Reposted, "count": s.Reposts},
		"save": fiber.Map{"on": s.Saved}, "dislike": dislike,
	})
}

// PageSaved nampilin tulisan yang di-bookmark dari browser ini
func (h *PostHandler) PageSaved(lang *i18n.Lang) fiber.Handler {
	return func(c *fiber.Ctx) error {
		posts, err := h.postUseCase.Fetch("")
		if err != nil {
			return c.Status(500).SendString("Error database: " + err.Error())
		}
		var saved []domain.Post
		if visitor := visitorID(c); visitor != "" {
			ids, err := h.reactions.SavedPostIDs(visitor)
			if err != nil {
				return c.Status(500).SendString("Error database: " + err.Error())
			}
			byID := make(map[uint]domain.Post, len(posts))
			for _, p := range posts {
				byID[p.ID] = p
			}
			for _, id := range ids {
				if p, ok := byID[id]; ok {
					saved = append(saved, p)
				}
			}
		}
		c.Set(fiber.HeaderCacheControl, "private, no-store")
		return c.Render("index", pageData(lang, lang.Text.Saved, "/library", fiber.Map{
			"Section": "/library", "Entries": h.entries(c, saved, lang), "Picks": authorPicks(posts, lang, 0),
		}))
	}
}
