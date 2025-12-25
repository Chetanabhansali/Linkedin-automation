package auth

import (
	"fmt"
	"os"

	"github.com/go-rod/rod"
)

func Login(page *rod.Page) error {
	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		return fmt.Errorf("missing LINKEDIN_EMAIL or LINKEDIN_PASSWORD")
	}

	page.MustElement(`#session_key`).MustInput(email)
	page.MustElement(`#session_password`).MustInput(password)
	page.MustElement(`button[type="submit"]`).MustClick()

	page.MustWaitLoad()
	fmt.Println("Login attempt done")

	return nil
}

// package auth

// import (
// 	"log"
// 	"time"

// 	"github.com/go-rod/rod"

// 	"linkedin-automation/internal/config"
// 	"linkedin-automation/internal/storage"
// )

// func EnsureLogin(page *rod.Page, cfg config.Config) {
// 	storage.LoadCookies(page)

// 	page.MustWaitLoad()

// 	if isLoggedIn(page) {
// 		log.Println("Already logged in using cookies")
// 		return
// 	}

// 	log.Println("Logging in manually")

// 	page.MustNavigate("https://www.linkedin.com/login")
// 	page.MustWaitLoad()

// 	page.MustElement(`#username`).MustInput(cfg.Email)
// 	page.MustElement(`#password`).MustInput(cfg.Password)
// 	page.MustElement(`button[type=submit]`).MustClick()

// 	time.Sleep(5 * time.Second)

// 	storage.SaveCookies(page)
// }

// func isLoggedIn(page *rod.Page) bool {
// 	url := page.MustInfo().URL
// 	return len(url) > 0 && url != "https://www.linkedin.com/login"
// }
