package http

import (
	"cmp"
	"fmt"
	"html/template"
	"log"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/i18n"
	"valeth-clean-blogPlatform/internal/markdown"
	"valeth-clean-blogPlatform/internal/middleware"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// 1. Bikin struct pelayan
type PostHandler struct {
	postUseCase domain.PostUseCase
	userUseCase domain.UserUseCase
	comments    domain.CommentUseCase
	reactions   domain.ReactionRepository
	owner       *OwnerProfile
}

// 2. Masukin pelayan
func NewPostHandler(app *fiber.App, u domain.PostUseCase, userU domain.UserUseCase, comments domain.CommentUseCase, reactions domain.ReactionRepository, owner *OwnerProfile) {
	handler := &PostHandler{
		postUseCase: u,
		userUseCase: userU,
		comments:    comments,
		reactions:   reactions,
		owner:       owner,
	}

	// 3. Daftar Menu
	api := app.Group("/api")

	// --- RUTE PUBLIC ---
	api.Get("/posts", handler.Fetch)
	api.Get("/posts/:id", handler.GetByID)

	// Page View Public
	for _, lang := range i18n.Languages {
		app.Get(lang.Prefix+"/", handler.PageSection(lang, "/", siteName, false))
		app.Get(lang.Prefix+"/archive", handler.PageArchive(lang))
		app.Get(lang.Prefix+"/post", handler.PagePostDetail(lang))
		app.Get(lang.Prefix+"/tags", handler.PageTerms(lang, "/tags", lang.Text.Tags, tagsOf))
		app.Get(lang.Prefix+"/categories", handler.PageTerms(lang, "/categories", lang.Text.Categories, categoryOf))
		app.Get(lang.Prefix+"/about", handler.PageAbout(lang))
		app.Get(lang.Prefix+"/blogs", func(c *fiber.Ctx) error { return c.Redirect(lang.Prefix + "/") })
		app.Get(lang.Prefix+"/journal", handler.PageSection(lang, "/journal", lang.Text.Journal, true))
		app.Get(lang.Prefix+"/search", handler.PageSearch(lang))
		app.Get(lang.Prefix+"/library", handler.PageSaved(lang))
	}
	app.Post("/posts/:id/react", limiter.New(limiter.Config{Max: 120, Expiration: 10 * time.Minute}), handler.React)

	// --- RUTE PRIVATE (Dijaga Satpam) ---
	// Middleware dipasang per rute. Kalau pakai Group("/"), semua rute /api ikut ke-lock.
	api.Delete("/posts/:id", middleware.AuthProtected, middleware.AdminOnly, handler.Delete)

	// Page View Private
	app.Get("/create", func(c *fiber.Ctx) error { return c.Redirect("/admin/new") })
	app.Get("/profile", func(c *fiber.Ctx) error { return c.Redirect("/admin/profile") })
}

// ==========================================
// API JSON HANDLERS
// ==========================================

func (h *PostHandler) Fetch(c *fiber.Ctx) error {
	keyword := c.Query("search")
	posts, err := h.postUseCase.Fetch(keyword)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(200).JSON(posts)
}

func (h *PostHandler) GetByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "ID harus angka"})
	}

	post, err := h.postUseCase.GetByID(id)
	if err != nil || (post.Archived && !utils.IsAdmin(h.getMyUserID(c))) {
		return c.Status(404).JSON(fiber.Map{"message": "Post tidak ditemukan"})
	}

	return c.Status(200).JSON(post)
}

func (h *PostHandler) Delete(c *fiber.Ctx) error {
	postID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "ID invalid"})
	}

	requesterID := c.Locals("user_id")
	if requesterID == nil {
		return c.Status(401).JSON(fiber.Map{"message": "Login dulu"})
	}
	currentUserID := requesterID.(int)

	post, err := h.postUseCase.GetByID(postID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Post tidak ditemukan"})
	}

	if post.UserID != uint(currentUserID) {
		return c.Status(403).JSON(fiber.Map{"message": "Bukan tulisan lu!"})
	}

	if err := h.postUseCase.Delete(postID); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Gagal hapus: " + err.Error()})
	}

	return c.Status(200).JSON(fiber.Map{"message": "Post berhasil dihapus"})
}

// ==========================================
// PAGE HANDLERS (HTML)
// ==========================================

// yearGroup dipakai halaman arsip buat nampilin daftar tulisan per tahun
type yearGroup struct {
	Year  int
	Posts []domain.Post
}

// groupByYear ngandelin urutan dari repository (terbaru duluan)
func groupByYear(posts []domain.Post) []yearGroup {
	var groups []yearGroup
	for _, p := range posts {
		year := p.CreatedAt.Year()
		if len(groups) == 0 || groups[len(groups)-1].Year != year {
			groups = append(groups, yearGroup{Year: year})
		}
		last := &groups[len(groups)-1]
		last.Posts = append(last.Posts, p)
	}
	return groups
}

const (
	siteName       = "Cho Chang"
	homeLimit      = 10
	picksLimit     = 5
	wordsPerMinute = 200
	charsPerMinute = 400 // buat huruf Mandarin dan Jepang
)

// localizedPost adalah tulisan dalam bahasa yang lagi dibuka
type localizedPost struct {
	domain.Post
	Translated bool
	Words      string
	Minutes    string
	Excerpt    string
	Body       markdown.Document
	Author     domain.User
	By         string
	Lang       *i18n.Lang
	Stats      domain.PostStats
	IsOwner    bool
}

func localize(p domain.Post, lang *i18n.Lang) localizedPost {
	tr, ok := lang.Posts[p.ID]
	if ok {
		p.Title, p.Content = tr.Title, tr.Content
	}
	body, err := markdown.Render(p.Content)
	if err != nil {
		// Mending tampil polos daripada halamannya error
		body = markdown.Document{HTML: template.HTML(template.HTMLEscapeString(p.Content)), Plain: p.Content}
	}
	words, minutes := readingStats(body.Plain)
	return localizedPost{
		Post:       p,
		Translated: ok || lang.Posts == nil,
		Words:      fmt.Sprintf(lang.Text.Words, words),
		Minutes:    fmt.Sprintf(lang.Text.Minutes, minutes),
		Excerpt:    excerpt(body.Plain, lang.ExcerptLength),
		Body:       body,
		By:         lang.Text.By,
		Lang:       lang,
	}
}

// languageLink dipakai tombol bahasa, ngarah ke halaman yang sama di bahasa lain
type languageLink struct {
	Tag, Label, URL string
	Active          bool
}

func pageData(lang *i18n.Lang, title, path string, data fiber.Map) fiber.Map {
	links := make([]languageLink, 0, len(i18n.Languages))
	for _, l := range i18n.Languages {
		links = append(links, languageLink{Tag: l.Tag, Label: l.Label, URL: l.Prefix + path, Active: l == lang})
	}
	if title != siteName {
		title += " - " + siteName
	}
	data["Path"], _, _ = strings.Cut(path, "?")
	data["Lang"], data["T"], data["Title"], data["Languages"], data["Site"] = lang, lang.Text, title, links, siteName
	return data
}

func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

// excerpt motong teks di batas kata. Dihitung per rune biar huruf Jepang gak kepotong.
func excerpt(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	cut := string(runes[:limit])
	// Bahasa tanpa spasi antar kata boleh dipotong di huruf mana aja
	if i := strings.LastIndex(cut, " "); i > len(cut)/2 && !isCJK(runes[limit-1]) {
		cut = cut[:i]
	}
	return cut + "..."
}

// readingStats ngitung huruf Mandarin/Jepang satu-satu, sisanya per kata
func readingStats(text string) (count, minutes int) {
	chars := 0
	rest := strings.Map(func(r rune) rune {
		if isCJK(r) {
			chars++
			return ' '
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || (r < unicode.MaxASCII && !unicode.IsSpace(r)) || unicode.Is(unicode.Pd, r) || r == '’' {
			return r
		}
		return ' '
	}, text)
	words := len(strings.Fields(rest))
	seconds := words*60/wordsPerMinute + chars*60/charsPerMinute
	return words + chars, max(1, (seconds+59)/60)
}

func (h *PostHandler) entries(c *fiber.Ctx, posts []domain.Post, lang *i18n.Lang) []localizedPost {
	entries := make([]localizedPost, 0, len(posts))
	ids := make([]uint, 0, len(posts))
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	stats, isOwner := h.statsOf(c, ids...), utils.IsAdmin(h.getMyUserID(c))
	for _, p := range posts {
		entry := localize(p, lang)
		entry.Author = h.owner.AuthorOf(p)
		entry.Stats, entry.IsOwner = stats[p.ID], isOwner
		entries = append(entries, entry)
	}
	return entries
}

// statsOf balikin nol semua kalau gagal, biar tulisannya tetap bisa dibaca
func (h *PostHandler) statsOf(c *fiber.Ctx, ids ...uint) map[uint]domain.PostStats {
	stats, err := h.reactions.Stats(ids, visitorID(c))
	if err != nil {
		log.Println("Gagal ngitung like dan komentar:", err)
	}
	return stats
}

// PageSection nampilin isi satu tab: Random Blogs (sekaligus home) atau Journal
func (h *PostHandler) PageSection(lang *i18n.Lang, path, title string, journal bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		posts, err := h.postUseCase.Fetch("")
		if err != nil {
			return c.Status(500).SendString("Error database: " + err.Error())
		}
		var matched []domain.Post
		for _, p := range posts {
			if p.Journal == journal {
				matched = append(matched, p)
			}
		}
		hasMore := len(matched) > homeLimit
		if hasMore {
			matched = matched[:homeLimit]
		}
		return c.Render("index", pageData(lang, title, path, fiber.Map{
			"Kaizen": kaizenFor(c, lang, time.Now()), "Section": path, "HasMore": hasMore, "Entries": h.entries(c, matched, lang), "Picks": authorPicks(posts, lang, 0),
		}))
	}
}

// authorPicks ngambil tulisan pilihan penulis, kecuali yang lagi dibaca
func authorPicks(posts []domain.Post, lang *i18n.Lang, currentID uint) []domain.Post {
	var picks []domain.Post
	for _, p := range posts {
		if p.Featured && !p.Archived && p.ID != currentID && len(picks) < picksLimit {
			picks = append(picks, localize(p, lang).Post)
		}
	}
	return picks
}

func (h *PostHandler) PageArchive(lang *i18n.Lang) fiber.Handler {
	return func(c *fiber.Ctx) error {
		posts, err := h.postUseCase.Fetch("")
		if err != nil {
			return c.Status(500).SendString("Error database: " + err.Error())
		}

		return c.Render("archive", pageData(lang, lang.Text.Archive, "/archive", fiber.Map{
			"Heading": lang.Text.Archive,
			"Years":   groupByYear(localizeAll(posts, lang)),
		}))
	}
}

func localizeAll(posts []domain.Post, lang *i18n.Lang) []domain.Post {
	out := make([]domain.Post, 0, len(posts))
	for _, p := range posts {
		out = append(out, localize(p, lang).Post)
	}
	return out
}

func tagsOf(p domain.Post) []string { return p.Tags }

// categoryOf: tulisan tanpa kategori masuk ke nama kosong
func categoryOf(p domain.Post) []string { return []string{strings.TrimSpace(p.Category)} }

type term struct {
	Name, URL string
	Count     int
}

// PageTerms nampilin daftar tag/kategori, atau isi salah satunya kalau ada ?name=
func (h *PostHandler) PageTerms(lang *i18n.Lang, path, heading string, termsOf func(domain.Post) []string) fiber.Handler {
	label := func(name string) string {
		if name == "" {
			return lang.Text.Uncategorized
		}
		return name
	}

	return func(c *fiber.Ctx) error {
		posts, err := h.postUseCase.Fetch("")
		if err != nil {
			return c.Status(500).SendString("Error database: " + err.Error())
		}

		if c.Context().QueryArgs().Has("name") {
			name := c.Query("name")
			var matched []domain.Post
			for _, p := range posts {
				if slices.Contains(termsOf(p), name) {
					matched = append(matched, p)
				}
			}
			title := heading + ": " + label(name)
			return c.Render("archive", pageData(lang, title, path+"?name="+url.QueryEscape(name), fiber.Map{
				"Heading": title,
				"Years":   groupByYear(localizeAll(matched, lang)),
			}))
		}

		counts := map[string]int{}
		for _, p := range posts {
			for _, name := range termsOf(p) {
				counts[name]++
			}
		}
		terms := make([]term, 0, len(counts))
		for name, count := range counts {
			terms = append(terms, term{Name: label(name), Count: count, URL: lang.Prefix + path + "?name=" + url.QueryEscape(name)})
		}
		slices.SortFunc(terms, func(a, b term) int {
			return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
		})
		return c.Render("terms", pageData(lang, heading, path, fiber.Map{"Heading": heading, "Terms": terms}))
	}
}

func (h *PostHandler) PageAbout(lang *i18n.Lang) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Render("about", pageData(lang, lang.Text.About, "/about", fiber.Map{}))
	}
}

// PageSearch nyari di versi asli dan terjemahan, termasuk tag
func (h *PostHandler) PageSearch(lang *i18n.Lang) fiber.Handler {
	return func(c *fiber.Ctx) error {
		query := strings.TrimSpace(c.Query("q"))
		path := "/search"
		var matched []domain.Post
		if query != "" {
			path += "?q=" + url.QueryEscape(query)
			posts, err := h.postUseCase.Fetch("")
			if err != nil {
				return c.Status(500).SendString("Error database: " + err.Error())
			}
			needle := strings.ToLower(query)
			for _, p := range posts {
				local := localize(p, lang).Post
				haystack := strings.Join([]string{p.Title, p.Content, local.Title, local.Content, strings.Join(p.Tags, "\n")}, "\n")
				if strings.Contains(strings.ToLower(haystack), needle) {
					matched = append(matched, local)
				}
			}
		}

		return c.Render("search", pageData(lang, lang.Text.Search, path, fiber.Map{"Query": query, "Years": groupByYear(matched)}))
	}
}

func (h *PostHandler) PagePostDetail(lang *i18n.Lang) fiber.Handler {
	return func(c *fiber.Ctx) error {
		post, err := h.postUseCase.GetByID(c.QueryInt("id"))
		isAdmin := utils.IsAdmin(h.getMyUserID(c))
		if err != nil || (post.Archived && !isAdmin) {
			return c.Status(404).Render("404", nil)
		}

		local := localize(post, lang)
		local.Author = h.owner.AuthorOf(post)
		local.Stats, local.IsOwner = h.statsOf(c, post.ID)[post.ID], isAdmin
		posts, err := h.postUseCase.Fetch("")
		if err != nil {
			return c.Status(500).SendString("Error database: " + err.Error())
		}

		return c.Render("post", pageData(lang, local.Title, fmt.Sprintf("/post?id=%d", post.ID), fiber.Map{
			"Post":     local,
			"Picks":    authorPicks(posts, lang, post.ID),
			"IsAdmin":  isAdmin,
			"Comments": h.commentsOf(post.ID, lang),
		}))
	}
}

// ==========================================
// HELPER
// ==========================================

func (h *PostHandler) getMyUserID(c *fiber.Ctx) int {
	tokenString := c.Cookies("jwt_token")
	if tokenString == "" {
		return 0
	}
	userID, err := utils.ParseToken(tokenString)
	if err != nil {
		return 0
	}
	return int(userID)
}
