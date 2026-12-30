package http

import (
	"time"

	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

const (
	sessionCookie    = "jwt_token"
	sessionLength    = 24 * time.Hour
	maxLoginFailures = 10 // per menit
)

func NewAuthHandler(app *fiber.App) {
	app.Get("/login", pageLogin)
	app.Post("/login", limiter.New(limiter.Config{
		Max:                    maxLoginFailures,
		Expiration:             time.Minute,
		SkipSuccessfulRequests: true,
		LimitReached: func(c *fiber.Ctx) error {
			return loginProblem(c, fiber.StatusTooManyRequests, "Kebanyakan salah. Coba lagi semenit lagi.")
		},
	}), login)
	app.Get("/auth/logout", logout)
}

func loginProblem(c *fiber.Ctx, status int, problem string) error {
	return c.Status(status).Render("login", fiber.Map{"Problem": problem})
}

func pageLogin(c *fiber.Ctx) error {
	return c.Render("login", fiber.Map{})
}

func login(c *fiber.Ctx) error {
	if !utils.CheckAdminPassword(c.FormValue("password")) {
		return loginProblem(c, fiber.StatusUnauthorized, "Kata sandinya salah.")
	}
	token, err := utils.GenerateToken(uint(utils.AdminID()))
	if err != nil {
		return c.Status(500).SendString("Gagal bikin sesi login")
	}
	c.Cookie(&fiber.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Expires:  time.Now().Add(sessionLength),
		HTTPOnly: true,                        // Gak bisa dibaca JavaScript
		SameSite: fiber.CookieSameSiteLaxMode, // Situs lain gak bisa ngirim form pakai sesi ini
	})
	return c.Redirect("/admin", fiber.StatusSeeOther)
}

func logout(c *fiber.Ctx) error {
	for _, name := range []string{sessionCookie, "avatar", "user_id"} {
		c.Cookie(&fiber.Cookie{Name: name, Expires: time.Now().Add(-time.Hour)})
	}
	return c.Redirect("/")
}
