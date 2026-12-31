package main

import (
	"log"
	"os"
	"valeth-clean-blogPlatform/config"

	// Alias buat http delivery biar gak konflik
	httpDelivery "valeth-clean-blogPlatform/internal/delivery/http"
	"valeth-clean-blogPlatform/internal/infrastructure"
	"valeth-clean-blogPlatform/internal/repository"
	"valeth-clean-blogPlatform/internal/usecase"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Setup Config & DB
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
	if err := utils.CheckSecret(); err != nil {
		log.Fatal(err)
	}
	if err := utils.CheckAdminConfig(); err != nil {
		log.Fatal(err)
	}
	db, err := config.NewDatabase()
	if err != nil {
		log.Fatal("Gagal konek database:", err)
	}

	// 2. Setup Engine HTML & Fiber
	engine := html.New("./web/templates", ".html")
	app := fiber.New(fiber.Config{Views: engine, BodyLimit: 10 * 1024 * 1024}) // foto HP sering lebih dari 4 MB
	app.Use(cors.New())
	// no-cache: browser nanya dulu filenya berubah apa nggak, biar ikon dan CSS baru langsung kepakai
	app.Static("/static", "./web/static", fiber.Static{ModifyResponse: func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-cache")
		return nil
	}})

	// 3. Setup Supabase Storage
	supabaseStorage := infrastructure.NewSupabaseStorage()
	// supabaseStorage.InitializeBucket() // (Opsional, boleh dinyalain buat ngecek koneksi)

	// 4. Setup Dependency Injection (Repo & Usecase)
	userRepo := repository.NewPostgresUserRepository(db)
	userUseCase := usecase.NewUserUseCase(userRepo)

	postRepo := repository.NewPostgresPostRepository(db)
	postUseCase := usecase.NewPostUseCase(postRepo)

	// 5. Setup Handler (Delivery)

	// Profil pemilik blog, harus sebelum handler lain karena dipakai semua halaman
	owner := httpDelivery.NewOwnerProfile(userUseCase)
	app.Use(owner.Middleware)
	httpDelivery.NewVoteHandler(app, repository.NewPostgresVoteRepository(db))

	days := repository.NewPostgresDayRepository(db)
	httpDelivery.NewDailyHandler(app, days)

	// Auth Handler
	httpDelivery.NewAuthHandler(app)

	// Post Handler
	commentUseCase := usecase.NewCommentUseCase(repository.NewPostgresCommentRepository(db))
	httpDelivery.NewPostHandler(app, postUseCase, userUseCase, commentUseCase, repository.NewPostgresReactionRepository(db), owner)

	// Admin Handler
	messageRepo := repository.NewPostgresMessageRepository(db)
	httpDelivery.NewAdminHandler(app, postUseCase, messageRepo, supabaseStorage, owner, days)
	httpDelivery.NewMessageHandler(app, messageRepo)

	httpDelivery.NewCommentHandler(app, commentUseCase, postUseCase)

	// 6. Jalanin Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	app.Listen(":" + port)
	log.Println("Server jalan di port:" + port)
}

//siap siap di deploy
