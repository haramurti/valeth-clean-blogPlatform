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

	"github.com/gofiber/fiber/v2"
)

// ImageStorage dipenuhi infrastructure.SupabaseStorage
type ImageStorage interface {
	UploadFile(fileBytes []byte, filename, contentType, bucketName string) (string, error)
}

type AdminHandler struct {
	postUseCase domain.PostUseCase
	storage     ImageStorage
}

func NewAdminHandler(app *fiber.App, u domain.PostUseCase, s ImageStorage) {
	h := &AdminHandler{postUseCase: u, storage: s}

	admin := app.Group("/admin", middleware.AuthProtected, middleware.AdminOnly)
	admin.Get("/", h.List)
	admin.Get("/new", h.New)
	admin.Post("/new", h.Create)
	admin.Get("/edit/:id", h.Edit)
	admin.Post("/edit/:id", h.Update)
	admin.Post("/delete/:id", h.Delete)
}

type adminRow struct {
	domain.Post
	Languages string // bahasa yang udah ada terjemahannya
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

func adminData(title string, data fiber.Map) fiber.Map {
	data["Heading"], data["Title"], data["Site"] = title, title+" - "+siteName, siteName
	return data
}

func (h *AdminHandler) List(c *fiber.Ctx) error {
	posts, err := h.postUseCase.Fetch("")
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	rows := make([]adminRow, 0, len(posts))
	for _, p := range posts {
		rows = append(rows, adminRow{Post: p, Languages: translatedInto(p.ID)})
	}
	return c.Render("admin", adminData("Tulisan", fiber.Map{"Posts": rows, "Notice": c.Query("notice")}))
}

func (h *AdminHandler) renderForm(c *fiber.Ctx, post domain.Post, problem string) error {
	title := "Tulis baru"
	if post.ID != 0 {
		title = "Edit tulisan"
	}
	if problem != "" {
		c.Status(fiber.StatusUnprocessableEntity)
	}
	return c.Render("editor", adminData(title, fiber.Map{
		"Post":         post,
		"Tags":         strings.Join(post.Tags, ", "),
		"Translations": translatedInto(post.ID),
		"Problem":      problem,
	}))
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
	return backToList(c, "Tulisan udah terbit.")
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
	return backToList(c, "Perubahan udah disimpen.")
}

func (h *AdminHandler) Delete(c *fiber.Ctx) error {
	post, ok := h.find(c)
	if !ok {
		return c.Status(404).Render("404", nil)
	}
	if err := h.postUseCase.Delete(int(post.ID)); err != nil {
		return backToList(c, "Gagal hapus: "+err.Error())
	}
	return backToList(c, "Tulisan udah dihapus.")
}

func backToList(c *fiber.Ctx, notice string) error {
	return c.Redirect("/admin?notice="+url.QueryEscape(notice), fiber.StatusSeeOther)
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
