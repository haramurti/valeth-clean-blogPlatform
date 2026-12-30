package http

import (
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"
	"valeth-clean-blogPlatform/internal/middleware"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

type CommentHandler struct {
	comments domain.CommentUseCase
	posts    domain.PostUseCase
}

func NewCommentHandler(app *fiber.App, comments domain.CommentUseCase, posts domain.PostUseCase) {
	h := &CommentHandler{comments: comments, posts: posts}

	app.Get("/api/comments/:post_id", h.GetComments)
	for _, lang := range i18n.Languages {
		app.Post(lang.Prefix+"/comment", limiter.New(limiter.Config{
			Max:          maxMessages,
			Expiration:   messageWindow,
			LimitReached: func(c *fiber.Ctx) error { return commentFailed(c, lang, fiber.StatusTooManyRequests) },
		}), h.Store(lang))
	}
	app.Post("/admin/comments/delete/:id", middleware.AuthProtected, middleware.AdminOnly, h.Delete)
}

func commentFailed(c *fiber.Ctx, lang *i18n.Lang, status int) error {
	return c.Status(status).Render("message", pageData(lang, lang.Text.Comments, "/", fiber.Map{"Result": lang.Text.MessageFailed}))
}

// Store nerima komentar tanpa login. Kalau yang nulis pemilik blog, pakai profilnya.
func (h *CommentHandler) Store(lang *i18n.Lang) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var postID int
		if _, err := fmt.Sscan(c.FormValue("post_id"), &postID); err != nil {
			return commentFailed(c, lang, fiber.StatusUnprocessableEntity)
		}
		userID, err := utils.ParseToken(c.Cookies(sessionCookie))
		isOwner := err == nil && utils.IsAdmin(int(userID))
		post, err := h.posts.GetByID(postID)
		if err != nil || (post.Archived && !isOwner) {
			return commentFailed(c, lang, fiber.StatusNotFound)
		}
		back := fmt.Sprintf("%s/post?id=%d#comments", lang.Prefix, post.ID)
		// Kolom ini nggak kelihatan manusia, jadi yang ngisi pasti bot
		if c.FormValue("website") != "" {
			return c.Redirect(back, fiber.StatusSeeOther)
		}

		comment := domain.Comment{PostID: post.ID, Name: strings.TrimSpace(c.FormValue("name")), Content: strings.TrimSpace(strings.ReplaceAll(c.FormValue("content"), "\r\n", "\n"))}
		if isOwner {
			id := uint(userID)
			comment.UserID, comment.Name = &id, ""
		}
		valid := utf8.ValidString(comment.Name+comment.Content) && !strings.Contains(comment.Name+comment.Content, "\x00")
		if !valid || comment.Content == "" || utf8.RuneCountInString(comment.Content) > maxMessageLength || utf8.RuneCountInString(comment.Name) > maxNameLength {
			return commentFailed(c, lang, fiber.StatusUnprocessableEntity)
		}
		if err := h.comments.Create(&comment); err != nil {
			log.Println("Gagal nyimpen komentar:", err)
			return commentFailed(c, lang, fiber.StatusInternalServerError)
		}
		return c.Redirect(back, fiber.StatusSeeOther)
	}
}

func (h *CommentHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusNotFound).Render("404", nil)
	}
	if err := h.comments.Delete(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Gagal hapus: " + err.Error())
	}
	var postID int
	if _, err := fmt.Sscan(c.FormValue("post_id"), &postID); err != nil {
		return c.Redirect("/", fiber.StatusSeeOther)
	}
	return c.Redirect(fmt.Sprintf("/post?id=%d#comments", postID), fiber.StatusSeeOther)
}

func (h *CommentHandler) GetComments(c *fiber.Ctx) error {
	postID, err := c.ParamsInt("post_id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "ID harus angka"})
	}
	comments, err := h.comments.GetByPostID(postID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(comments)
}

// commentView adalah komentar yang siap ditampilin
type commentView struct {
	ID        uint
	Author    domain.User
	Content   string
	CreatedAt time.Time
}

// commentsOf balikin daftar kosong kalau gagal, biar tulisannya tetap bisa dibaca
func (h *PostHandler) commentsOf(postID uint, lang *i18n.Lang) []commentView {
	comments, err := h.comments.GetByPostID(int(postID))
	if err != nil {
		log.Println("Gagal ambil komentar:", err)
		return nil
	}
	views := make([]commentView, 0, len(comments))
	for _, comment := range comments {
		author := domain.User{Name: comment.Name}
		if comment.UserID != nil {
			author = h.owner.AuthorOf(domain.Post{UserID: *comment.UserID, User: comment.User})
		}
		if author.Name == "" {
			author.Name = lang.Text.Anonymous
		}
		views = append(views, commentView{ID: comment.ID, Author: author, Content: comment.Content, CreatedAt: comment.CreatedAt})
	}
	return views
}
