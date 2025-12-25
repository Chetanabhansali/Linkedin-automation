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
