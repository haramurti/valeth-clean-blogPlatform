package http

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"
	"valeth-clean-blogPlatform/internal/middleware"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
)

// ImageStorage dipenuhi infrastructure.SupabaseStorage
type ImageStorage interface {
	UploadFile(fileBytes []byte, filename, contentType, bucketName string) (string, error)
}

type AdminHandler struct {
	postUseCase domain.PostUseCase
	messages    domain.MessageRepository
	storage     ImageStorage
}

func NewAdminHandler(app *fiber.App, u domain.PostUseCase, m domain.MessageRepository, s ImageStorage) {
	h := &AdminHandler{postUseCase: u, messages: m, storage: s}

	admin := app.Group("/admin", middleware.AuthProtected, middleware.AdminOnly)
	admin.Get("/", h.List)
	admin.Get("/new", h.New)
	admin.Post("/new", h.Create)
	admin.Get("/edit/:id", h.Edit)
	admin.Post("/edit/:id", h.Update)
	admin.Post("/archive/:id", h.toggle(func(p *domain.Post, on bool) { p.Archived = on },
		"Tulisan udah diarsipin dan nggak tampil lagi di blog.", "Tulisan udah tampil lagi di blog."))
	admin.Post("/feature/:id", h.toggle(func(p *domain.Post, on bool) { p.Featured = on },
		"Tulisan masuk rekomendasi di sisi kanan blog.", "Tulisan udah nggak direkomendasiin."))
	admin.Get("/messages", h.Messages)
	admin.Post("/messages/delete/:id", h.DeleteMessage)
	admin.Post("/delete/:id", h.Delete)
}

// adminItem adalah satu baris di daftar sebelah kiri
type adminItem struct {
	domain.Post
	Excerpt string
	Author  string // cuma diisi kalau bukan tulisan pemilik blog
}

type adminGroup struct {
	Name  string
	Items []adminItem
}

var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// groupForAdmin ngelompokin per bulan, terus yang diarsipin ditaruh paling bawah
func groupForAdmin(posts []domain.Post) []adminGroup {
	var groups []adminGroup
	archived := adminGroup{Name: "Diarsipin"}
	for _, p := range posts {
		item := adminItem{Post: p, Excerpt: excerpt(p.Content, 80)}
		if !utils.IsAdmin(int(p.UserID)) {
			item.Author = p.User.Name
		}
		if p.Archived {
			archived.Items = append(archived.Items, item)
			continue
		}
		name := fmt.Sprintf("%s %d", monthNames[p.CreatedAt.Month()-1], p.CreatedAt.Year())
		if len(groups) == 0 || groups[len(groups)-1].Name != name {
			groups = append(groups, adminGroup{Name: name})
		}
		last := &groups[len(groups)-1]
		last.Items = append(last.Items, item)
	}
	if len(archived.Items) > 0 {
		groups = append(groups, archived)
	}
	return groups
}

func translatedInto(id uint) string {
	var labels []string
	for _, lang := range i18n.Languages {
		if _, ok := lang.Posts[id]; ok {
			labels = append(labels, lang.Label)
		}
	}
	return strings.Join(labels, " ")
}

// render nampilin daftar tulisan di kiri dan isi template di kanan
func (h *AdminHandler) render(c *fiber.Ctx, view, title string, posts []domain.Post, data fiber.Map) error {
	count, err := h.messages.Count()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	data["Title"], data["Site"] = title+" - "+siteName, siteName
	data["Groups"], data["MessageCount"], data["Notice"] = groupForAdmin(posts), count, c.Query("notice")
	return c.Render(view, data)
}

func (h *AdminHandler) renderPost(c *fiber.Ctx, posts []domain.Post, post domain.Post, data fiber.Map) error {
	title := post.Title
	if post.ID == 0 {
		title = "Tulis baru"
	}
	data["Post"], data["Tags"], data["Translations"] = post, strings.Join(post.Tags, ", "), translatedInto(post.ID)
	return h.render(c, "admin", title, posts, data)
}

// List buka tulisan terbaru di kanan. Di HP yang tampil cuma daftarnya.
func (h *AdminHandler) List(c *fiber.Ctx) error {
	posts, err := h.postUseCase.FetchAll()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	var latest domain.Post
	for _, p := range posts {
		if !p.Archived {
			latest = p
			break
		}
	}
	return h.renderPost(c, posts, latest, fiber.Map{"ListFirst": true})
}

func (h *AdminHandler) renderForm(c *fiber.Ctx, post domain.Post, problem string) error {
	posts, err := h.postUseCase.FetchAll()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	if problem != "" {
		c.Status(fiber.StatusUnprocessableEntity)
	}
	return h.renderPost(c, posts, post, fiber.Map{"Problem": problem})
}

func (h *AdminHandler) New(c *fiber.Ctx) error {
	return h.renderForm(c, domain.Post{}, "")
}

func (h *AdminHandler) Create(c *fiber.Ctx) error {
	post := domain.Post{UserID: uint(c.Locals("user_id").(int))}
	if problem := h.fillFromForm(c, &post); problem != "" {
		return h.renderForm(c, post, problem)
	}
	if err := h.postUseCase.Store(&post); err != nil {
		return h.renderForm(c, post, "Gagal nyimpen: "+err.Error())
	}
	return backToPost(c, post, "Tulisan udah terbit.")
}

// find ngambil tulisan dari :id. Kalau nggak ada, balikin false setelah nampilin 404.
func (h *AdminHandler) find(c *fiber.Ctx) (domain.Post, bool) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return domain.Post{}, false
	}
	post, err := h.postUseCase.GetByID(id)
	return post, err == nil
}

func (h *AdminHandler) Edit(c *fiber.Ctx) error {
	post, ok := h.find(c)
	if !ok {
		return c.Status(404).Render("404", nil)
	}
	return h.renderForm(c, post, "")
}

func (h *AdminHandler) Update(c *fiber.Ctx) error {
	post, ok := h.find(c)
	if !ok {
		return c.Status(404).Render("404", nil)
	}
	if problem := h.fillFromForm(c, &post); problem != "" {
		return h.renderForm(c, post, problem)
	}
	if err := h.postUseCase.Update(int(post.ID), &post); err != nil {
		return h.renderForm(c, post, "Gagal nyimpen: "+err.Error())
	}
	return backToPost(c, post, "Perubahan udah disimpen.")
}

// toggle bikin handler buat tombol nyala/mati (on=1 atau on=0) di satu tulisan
func (h *AdminHandler) toggle(set func(p *domain.Post, on bool), onNotice, offNotice string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		post, ok := h.find(c)
		if !ok {
			return c.Status(404).Render("404", nil)
		}
		on, notice := c.FormValue("on") == "1", offNotice
		if on {
			notice = onNotice
		}
		set(&post, on)
		if err := h.postUseCase.Update(int(post.ID), &post); err != nil {
			notice = "Gagal nyimpen: " + err.Error()
		}
		return backToPost(c, post, notice)
	}
}

func (h *AdminHandler) Messages(c *fiber.Ctx) error {
	posts, err := h.postUseCase.FetchAll()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	messages, err := h.messages.FetchAll()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	return h.render(c, "messages", "Pesan", posts, fiber.Map{"Messages": messages, "Post": domain.Post{}})
}

func (h *AdminHandler) DeleteMessage(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(404).Render("404", nil)
	}
	notice := "Pesan udah dihapus."
	if err := h.messages.Delete(id); err != nil {
		notice = "Gagal hapus: " + err.Error()
	}
	return c.Redirect("/admin/messages?notice="+url.QueryEscape(notice), fiber.StatusSeeOther)
}

func (h *AdminHandler) Delete(c *fiber.Ctx) error {
	post, ok := h.find(c)
	if !ok {
		return c.Status(404).Render("404", nil)
	}
	if err := h.postUseCase.Delete(int(post.ID)); err != nil {
		return backToPost(c, post, "Gagal hapus: "+err.Error())
	}
	return c.Redirect("/admin?notice="+url.QueryEscape("Tulisan udah dihapus."), fiber.StatusSeeOther)
}

func backToPost(c *fiber.Ctx, post domain.Post, notice string) error {
	return c.Redirect(fmt.Sprintf("/admin/edit/%d?notice=%s", post.ID, url.QueryEscape(notice)), fiber.StatusSeeOther)
}

// fillFromForm ngisi post dari form dan balikin pesan kalau ada yang salah
func (h *AdminHandler) fillFromForm(c *fiber.Ctx, post *domain.Post) string {
	post.Title = strings.TrimSpace(c.FormValue("title"))
	post.Category = strings.TrimSpace(c.FormValue("category"))
	post.Tags = parseTags(c.FormValue("tags"))
	// Browser ngirim baris baru sebagai CRLF
	post.Content = strings.TrimSpace(strings.ReplaceAll(c.FormValue("content"), "\r\n", "\n"))

	if post.Title == "" {
		return "Judulnya belum diisi."
	}
	if post.Content == "" {
		return "Isinya masih kosong."
	}
	if c.FormValue("remove_image") != "" {
		post.Image = ""
	}

	header, err := c.FormFile("image")
	if err != nil || header.Size == 0 {
		return ""
	}
	file, err := header.Open()
	if err != nil {
		return "Fotonya nggak bisa dibaca."
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return "Fotonya nggak bisa dibaca."
	}

	// Jenis file dicek dari isinya, bukan dari nama yang dikirim browser
	contentType := http.DetectContentType(data)
	ext, ok := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}[contentType]
	if !ok {
		return "Foto harus JPG, PNG, WEBP, atau GIF."
	}
	name := fmt.Sprintf("post-%d-%d%s", post.UserID, time.Now().UnixNano(), ext)
	imageURL, err := h.storage.UploadFile(data, name, contentType, "posts")
	if err != nil {
		return "Gagal upload foto: " + err.Error()
	}
	post.Image = imageURL
	return ""
}

func parseTags(raw string) domain.StringArray {
	var tags domain.StringArray
	seen := map[string]bool{}
	for _, tag := range strings.Split(raw, ",") {
		// Karakter ini punya arti khusus di array Postgres
		tag = strings.TrimSpace(strings.NewReplacer("{", "", "}", "", `"`, "", `\`, "").Replace(tag))
		if tag != "" && !seen[tag] {
			seen[tag] = true
			tags = append(tags, tag)
		}
	}
	return tags
}
