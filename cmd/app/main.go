package main

import (
	"fmt"

	"linkedin-automation/internal/auth"

	"github.com/go-rod/rod"
)

func main() {
	fmt.Println("Starting browser...")

	browser := rod.New().MustConnect()
	page := browser.MustPage("https://www.linkedin.com/login")

	err := auth.Login(page)
	if err != nil {
		fmt.Println("Error:", err)
	}

	page.MustWaitLoad()
	browser.MustClose()
}
