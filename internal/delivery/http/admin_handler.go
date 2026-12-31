package http

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"
	"valeth-clean-blogPlatform/internal/middleware"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
	fiberutils "github.com/gofiber/fiber/v2/utils"
)

// ImageStorage dipenuhi infrastructure.SupabaseStorage
type ImageStorage interface {
	UploadFile(fileBytes []byte, filename, contentType, bucketName string) (string, error)
}

type AdminHandler struct {
	postUseCase domain.PostUseCase
	messages    domain.MessageRepository
	storage     ImageStorage
	owner       *OwnerProfile
	days        domain.DayRepository
}

func NewAdminHandler(app *fiber.App, u domain.PostUseCase, m domain.MessageRepository, s ImageStorage, owner *OwnerProfile, days domain.DayRepository) {
	h := &AdminHandler{postUseCase: u, messages: m, storage: s, owner: owner, days: days}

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
	admin.Get("/profile", h.Profile)
	admin.Post("/profile", h.UpdateProfile)
	admin.Post("/grid/:key", h.UpdateGrid)
	admin.Get("/journal", h.Journal)
	admin.Get("/logo.png", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "private, no-cache")
		return c.SendFile(ownerLogo)
	})
	admin.Get("/day", h.Today)
	admin.Get("/day/:date", h.Day)
	admin.Post("/day/:date", h.SaveDay)
	admin.Post("/day/:date/delete", h.DeleteDay)
	admin.Get("/messages", h.Messages)
	admin.Post("/messages/delete/:id", h.DeleteMessage)
	admin.Post("/delete/:id", h.Delete)
}

// adminItem adalah satu baris di daftar sebelah kiri: tulisan atau jurnal harian
type adminItem struct {
	Href, Title, Excerpt string
	Label                string // penulis lain, atau tanda jurnal yang dibuka buat umum
	Text                 string // buat pencarian
	Time                 time.Time
	Current, Archived    bool
	Featured             bool
}

type adminGroup struct {
	Name  string
	Items []adminItem
}

var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func postItems(posts []domain.Post, journal bool, current uint) (items []adminItem) {
	for _, p := range posts {
		if p.Journal != journal {
			continue
		}
		item := adminItem{
			Href: fmt.Sprintf("/admin/edit/%d", p.ID), Title: p.Title, Excerpt: excerpt(p.Content, 80), Text: p.Content,
			Time: p.CreatedAt, Current: p.ID == current, Archived: p.Archived, Featured: p.Featured,
		}
		if !utils.IsOwner(int(p.UserID)) {
			item.Label = p.User.Name
		}
		items = append(items, item)
	}
	return items
}

// groupForAdmin ngelompokin per bulan, terus yang diarsipin ditaruh paling bawah
func groupForAdmin(items []adminItem) []adminGroup {
	var groups []adminGroup
	archived := adminGroup{Name: "Diarsipin"}
	for _, item := range items {
		if item.Archived {
			archived.Items = append(archived.Items, item)
			continue
		}
		name := fmt.Sprintf("%s %d", monthNames[item.Time.Month()-1], item.Time.Year())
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

// render nampilin daftar di kiri (tab Blog atau Journal) dan isi template di kanan
func (h *AdminHandler) render(c *fiber.Ctx, view, title string, posts []domain.Post, data fiber.Map) error {
	count, err := h.messages.Count()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	post, _ := data["Post"].(domain.Post)
	open, isDay := data["Day"].(domain.Day)
	journal := isDay || post.Journal
	items := postItems(posts, journal, post.ID)
	if journal {
		days, err := h.days.All()
		if err != nil {
			return c.Status(500).SendString("Error database: " + err.Error())
		}
		items = append(items, dayItems(days, open)...)
		slices.SortStableFunc(items, func(a, b adminItem) int { return b.Time.Compare(a.Time) })
		c.Set(fiber.HeaderCacheControl, "private, no-store")
	}
	data["InJournal"] = journal
	data["Title"], data["Site"] = title+" - "+siteName, siteName
	data["Groups"], data["MessageCount"], data["Notice"] = groupForAdmin(items), count, c.Query("notice")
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
		if !p.Archived && !p.Journal {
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
	return h.renderForm(c, domain.Post{Journal: c.Query("section") == "journal"}, "")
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
	post.Journal = c.FormValue("section") == "journal"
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

	imageURL, problem := h.uploadImage(c, "image", "posts", fmt.Sprintf("post-%d", post.UserID))
	if imageURL != "" {
		post.Image = imageURL
	}
	return problem
}

// uploadImage balikin URL kosong kalau nggak ada foto yang dikirim
func (h *AdminHandler) uploadImage(c *fiber.Ctx, field, bucket, prefix string) (imageURL, problem string) {
	header, err := c.FormFile(field)
	if err != nil || header.Size == 0 {
		return "", ""
	}
	file, err := header.Open()
	if err != nil {
		return "", "Fotonya nggak bisa dibaca."
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return "", "Fotonya nggak bisa dibaca."
	}

	// Jenis file dicek dari isinya, bukan dari nama yang dikirim browser
	contentType := http.DetectContentType(data)
	ext, ok := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}[contentType]
	if !ok {
		return "", "Foto harus JPG, PNG, WEBP, atau GIF."
	}
	imageURL, err = h.storage.UploadFile(data, fmt.Sprintf("%s-%d%s", prefix, time.Now().UnixNano(), ext), contentType, bucket)
	if err != nil {
		return "", "Gagal upload foto: " + err.Error()
	}
	return imageURL, ""
}

func (h *AdminHandler) renderProfile(c *fiber.Ctx, profile domain.User, problem string) error {
	posts, err := h.postUseCase.FetchAll()
	if err != nil {
		return c.Status(500).SendString("Error database: " + err.Error())
	}
	if problem != "" {
		c.Status(fiber.StatusUnprocessableEntity)
	}
	return h.render(c, "profile", "Profil", posts, fiber.Map{"Profile": profile, "Post": domain.Post{}, "Problem": problem})
}

func (h *AdminHandler) Profile(c *fiber.Ctx) error {
	return h.renderProfile(c, h.owner.Get(), "")
}

func (h *AdminHandler) UpdateProfile(c *fiber.Ctx) error {
	profile := h.owner.Get()
	profile.Name = strings.TrimSpace(c.FormValue("name"))
	profile.Bio = strings.TrimSpace(strings.ReplaceAll(c.FormValue("bio"), "\r\n", "\n"))
	if profile.Name == "" {
		return h.renderProfile(c, profile, "Namanya belum diisi.")
	}
	avatar, problem := h.uploadImage(c, "avatar", "avatars", fmt.Sprintf("avatar-%d", utils.AdminID()))
	if problem != "" {
		return h.renderProfile(c, profile, problem)
	}
	if avatar != "" {
		profile.Avatar = avatar
	}
	if err := h.owner.Update(func(u *domain.User) {
		u.Name, u.Bio, u.Avatar = profile.Name, profile.Bio, profile.Avatar
	}); err != nil {
		return h.renderProfile(c, profile, "Gagal nyimpen: "+err.Error())
	}
	return c.Redirect("/admin/profile?notice="+url.QueryEscape("Profil udah disimpen."), fiber.StatusSeeOther)
}

// UpdateGrid cuma ngubah bagian yang dikirim: foto, teks, atau dikosongin semua
func (h *AdminHandler) UpdateGrid(c *fiber.Ctx) error {
	fail := func(status int, message string) error {
		return c.Status(status).JSON(fiber.Map{"error": message})
	}
	key := fiberutils.CopyString(c.Params("key"))
	if !domain.IsGridKey(key) {
		return fail(fiber.StatusNotFound, "Kotaknya nggak ada.")
	}
	form, err := c.MultipartForm()
	if err != nil {
		return fail(fiber.StatusBadRequest, "Datanya nggak kebaca.")
	}
	text, hasText := form.Value["text"]
	if hasText && utf8.RuneCountInString(text[0]) > 40 {
		return fail(fiber.StatusUnprocessableEntity, "Teksnya maksimal 40 huruf.")
	}
	image, problem := h.uploadImage(c, "image", "avatars", "grid-"+key)
	if problem != "" {
		return fail(fiber.StatusUnprocessableEntity, problem)
	}

	var saved domain.GridCell
	err = h.owner.Update(func(u *domain.User) {
		// Map lama masih bisa dibaca halaman lain, jadi disalin dulu
		grid := map[string]domain.GridCell{}
		maps.Copy(grid, u.Grid)
		cell := grid[key]
		if c.FormValue("clear") != "" {
			cell = domain.GridCell{}
		}
		if hasText {
			cell.Text = strings.TrimSpace(text[0])
		}
		if image != "" {
			cell.Image = image
		}
		grid[key] = cell
		u.Grid = grid
		saved = cell
		if key == domain.GridCenter && saved.Image == "" {
			saved.Image = u.Avatar
		}
	})
	if err != nil {
		return fail(fiber.StatusInternalServerError, "Gagal nyimpen ke database.")
	}
	return c.JSON(fiber.Map{"image": saved.Image, "text": saved.Text})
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
